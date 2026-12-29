# Instance Management

## Overview

The `WarpgateInstance` CRD deploys and manages Warpgate bastion host instances directly on Kubernetes. The controller provisions a StatefulSet, Services, ConfigMap, and optional TLS resources, then keeps them converged with the CR spec. When `createConnection` is enabled, it also auto-creates a `WarpgateConnection` CR so other CRDs can reference the deployed instance without manual setup.

## Requirements

### REQ-INST-001: Instance CRD Definition

**Status:** ADDED

The operator provides a `WarpgateInstance` custom resource with the following spec fields:

- `version` (optional, default `0.32.0`) -- Warpgate image tag to deploy. When both `version` and `image` are omitted the operator deploys its current default.
- `image` (optional) -- full image reference override, defaults to `ghcr.io/warp-tech/warpgate:<version>`.
- `seedImage` (optional) -- utility image for the config-seed init container on distroless (Warpgate >= 0.27) deployments; must provide `sh`, `cp`, `sed` and `awk`. Defaults to a pinned `busybox`. Ignored for shell-bearing images (<= 0.26).
- `replicas` (optional, default `1`) -- number of pods, minimum 1.
- `adminPasswordSecretRef` (required) -- reference to a Secret containing the initial admin password. Sub-fields: `name` and `key`.
- `http` (optional) -- HTTP listener configuration: `enabled` (default `true`), `port` (default `8888`), `serviceType` (default `ClusterIP`).
- `ssh` (optional) -- SSH listener configuration: `enabled`, `port` (default `2222`), `serviceType` (default `ClusterIP`).
- `mysql` (optional) -- MySQL proxy listener: `enabled`, `port`.
- `postgresql` (optional) -- PostgreSQL proxy listener: `enabled`, `port`.
- `storage` (optional) -- PVC configuration: `size` (default `1Gi`), `storageClassName`.
- `tls` (optional) -- TLS configuration: `certManager` (default `true`), `issuerRef` with `name` and `kind`, `secretName`, and `verifyConnection`.
- `resources` (optional) -- CPU/memory requests and limits.
- `nodeSelector` (optional) -- node scheduling constraints.
- `tolerations` (optional) -- scheduling tolerations.
- `createConnection` (optional, default `true`) -- auto-create a `WarpgateConnection` CR.
- `externalHost` (optional) -- external hostname for cookie domain and URL generation.
- `databaseURLSecretRef` (optional) -- Secret key (`name`, `key` defaulting to `url`) holding an external database URL. Takes precedence over `databaseURL`.
- `databaseURL` (optional, deprecated) -- inline external database URL, stored in plain text.
- `recordSessions` (optional, default `false`) -- turn session recording on at initial setup only.
- `recordings` (optional) -- reconciled session recording settings: `enabled` and `storage` (see REQ-INST-010).

Status fields:

- `readyReplicas` -- number of ready pods.
- `version` -- currently deployed version.
- `connectionRef` -- name of the auto-created `WarpgateConnection` CR.
- `endpoint` -- internal service URL.
- `recordingsCredentialsVersion` -- revision of the S3 credentials Secret last applied to Warpgate.
- `conditions` -- standard Kubernetes conditions list (map by type).

Print columns: `Version`, `Replicas`, `Ready`, `Endpoint`, `Age`.

Scale subresource: `spec.replicas` maps to `status.readyReplicas`.

**Scenarios:**

- **Given** a valid `WarpgateInstance` CR is created **When** the controller reconciles **Then** it creates a StatefulSet, HTTP Service, ConfigMap, and (if TLS is enabled) a Certificate, and sets the `Ready` condition to `True` once the StatefulSet is available.
- **Given** a `WarpgateInstance` with `ssh.enabled: true` **When** the controller reconciles **Then** it also creates an SSH Service with the configured port and service type.
- **Given** a `WarpgateInstance` referencing a non-existent admin password Secret **When** the controller reconciles **Then** it sets the `Ready` condition to `False` with a descriptive reason.

### REQ-INST-002: StatefulSet Management

**Status:** ADDED

The controller creates and manages a StatefulSet for the Warpgate pods, using `volumeClaimTemplates` for persistent storage. The StatefulSet template includes a config hash annotation so that ConfigMap changes trigger rolling restarts.

**Scenarios:**

- **Given** a `WarpgateInstance` with `replicas: 2` **When** the controller reconciles **Then** the StatefulSet has 2 replicas and `status.readyReplicas` reflects the actual count.
- **Given** a `WarpgateInstance` whose spec changes (e.g. new version) **When** the controller reconciles **Then** the StatefulSet is updated and pods roll out with the new configuration.
- **Given** the user runs `kubectl scale warpgateinstance <name> --replicas=3` **When** the controller reconciles **Then** the StatefulSet scales to 3 replicas.

### REQ-INST-003: TLS via cert-manager

**Status:** ADDED

When `tls.certManager` is true, the controller creates a cert-manager `Certificate` resource whose Secret is `<name>-tls`. If `tls.issuerRef` is provided, it references that issuer. Otherwise, the controller creates a self-signed `Issuer` in the same namespace.

Unless `tls.secretName` is set, the pod mounts the `<name>-tls` Secret and the init container copies `tls.crt`/`tls.key` into `/data`, the same way as a user-provided TLS Secret, and no self-signed certificate is generated. The Deployment is not created or updated until that Secret exists with `tls.crt` and `tls.key`; until then the instance reports `Ready=False` with reason `CertificatePending` and requeues. A change to the served certificate (for example a renewal) changes a pod template annotation, so the pods restart and copy the new pair.

**Scenarios:**

- **Given** a `WarpgateInstance` with `tls.certManager: true` and no `issuerRef` **When** the controller reconciles **Then** it creates a self-signed Issuer and a Certificate referencing it.
- **Given** a `WarpgateInstance` with `tls.issuerRef` pointing to a ClusterIssuer **When** the controller reconciles **Then** the Certificate references the specified ClusterIssuer.
- **Given** cert-manager is not installed in the cluster **When** the controller creates a Certificate resource **Then** the resource fails to reconcile and the `WarpgateInstance` status reflects the issue.
- **Given** a `WarpgateInstance` with `tls.certManager: true` and no `tls.secretName` **When** the `<name>-tls` Secret has been issued **Then** the Deployment mounts it at `/tls-secret` and the init script copies it into `/data` without generating a self-signed certificate.
- **Given** a `WarpgateInstance` with `tls.certManager: true` **When** the `<name>-tls` Secret does not exist yet **Then** no Deployment is created, `Ready=False` with reason `CertificatePending`, and the controller requeues.
- **Given** a running instance using the cert-manager Secret **When** cert-manager renews the certificate **Then** the pod template's TLS hash changes and the Deployment rolls out.

### REQ-INST-004: Auto-Created WarpgateConnection

**Status:** ADDED

When `createConnection` is true, the controller creates a `WarpgateConnection` CR in the same namespace, pointing to the deployed instance's internal Service URL. The connection is owned by the `WarpgateInstance` (via `ownerReferences`) and its name is stored in `status.connectionRef`.

**Scenarios:**

- **Given** a `WarpgateInstance` with `createConnection: true` **When** the controller reconciles and the instance is ready **Then** it creates a `WarpgateConnection` CR with the internal endpoint URL and an auth Secret reference.
- **Given** a `WarpgateInstance` is deleted **When** Kubernetes processes the owner references **Then** the auto-created `WarpgateConnection` is garbage-collected.
- **Given** a `WarpgateInstance` with `createConnection: false` **When** the controller reconciles **Then** no `WarpgateConnection` CR is created.

### REQ-INST-005: Finalizer-Based Cleanup

**Status:** ADDED

The controller adds the `warpgate.warp.tech/finalizer` to every `WarpgateInstance`. On deletion, the finalizer handles cleanup of any resources not covered by owner-reference garbage collection, then removes the finalizer.

**Scenarios:**

- **Given** a newly created `WarpgateInstance` **When** the controller reconciles **Then** the finalizer is added.
- **Given** a `WarpgateInstance` marked for deletion **When** the controller reconciles **Then** it cleans up resources and removes the finalizer.

### REQ-INST-006: Drift Reconciliation

**Status:** ADDED

The controller requeues every 5 minutes. On each pass it compares the owned resources (StatefulSet, Services, ConfigMap, Certificate) against the desired state derived from the CR spec and converges any drift.

**Scenarios:**

- **Given** a deployed `WarpgateInstance` whose StatefulSet was manually edited **When** the controller reconciles **Then** it overwrites the StatefulSet back to the desired state.
- **Given** a deployed `WarpgateInstance` whose HTTP Service was deleted **When** the controller reconciles **Then** it recreates the Service.

### REQ-INST-007: No Spec Values in the Init Script

**Status:** ADDED

Config seeding copies the operator-generated ConfigMap to the writable `/data/warpgate.yaml` on every boot and adapts to the Warpgate image. Shell-bearing images (<= 0.26) run a single generated `sh -c` init script in the Warpgate image. Distroless images (>= 0.27, including 0.30.x) have no shell, so seeding splits into a shell-free `init-setup` container that runs the Warpgate binary directly (admin bootstrap, keys and self-signed cert, made idempotent by Warpgate's `--if-config-exists skip`) and an `init-config` container built from the `seedImage` utility image (pinned `busybox` by default) that performs the file operations. In every case user-controlled values (admin password, database URL) reach the containers only as environment variables, referenced as quoted shell expansions (`"${DATABASE_URL}"`) or Kubernetes `$(VAR)` arg expansion (`--admin-password $(ADMIN_PASSWORD)`), so neither the shell nor the manifest ever carries the raw value.

The init containers run as the pod's runtime uid/gid (1000, or `podSecurityContext.runAsUser`/`runAsGroup` when set), so every file they seed into `/data` is owned by, and readable by, the non-root Warpgate user under a non-root `securityContext`; files are left group-readable (0640) so the `fsGroup` can read them on any CSI driver. The seed removes an existing `/data/warpgate.yaml` (and copied TLS pair) before rewriting it, so a volume left with a wrong-owner file by an earlier operator version recovers automatically on the next reconcile rather than failing with "Permission denied".

**Scenarios:**

- **Given** a `WarpgateInstance` whose `databaseURL` contains shell metacharacters (`"`, `;`, `$(...)`, backticks) **When** the controller builds the Deployment **Then** the init script only references `${DATABASE_URL}` and the raw value appears solely in the init container's `DATABASE_URL` environment variable.
- **Given** a distroless `WarpgateInstance` **When** the controller builds the Deployment **Then** both init containers run as the runtime uid/gid (not root) so the seeded config is readable by the non-root Warpgate process.
- **Given** a `/data` left with a root-owned `/data/warpgate.yaml` by an earlier operator version **When** the seed runs **Then** it removes and rewrites the file as the runtime user, so the pod boots and loads the config without manual intervention.

### REQ-INST-008: Database Credentials Stay Out of the ConfigMap

**Status:** ADDED

When an external database is configured (`databaseURLSecretRef` or the deprecated `databaseURL`), the generated `warpgate.yaml` ConfigMap omits `database_url`. The init container gets the URL as `DATABASE_URL` (from the referenced Secret when set) and appends it to `/data/warpgate.yaml` as a single-quoted YAML scalar. Other interpolated values such as `externalHost` are emitted through a YAML marshaller. The validating webhook warns when `databaseURL` is used, and when it is ignored because `databaseURLSecretRef` is also set.

**Scenarios:**

- **Given** a `WarpgateInstance` with `databaseURLSecretRef` **When** the controller reconciles **Then** the ConfigMap contains no `database_url` and the init container's `DATABASE_URL` uses a `secretKeyRef`.
- **Given** a `WarpgateInstance` with only `databaseURL` **When** it is admitted **Then** the webhook returns a deprecation warning and the instance keeps working.
- **Given** an `externalHost` containing a newline and extra YAML keys **When** the config is generated **Then** it parses back to the exact `externalHost` string and no extra keys appear.
- **Given** the operator changes the generated init script **When** it reconciles an existing instance **Then** the pod template hash changes and the Deployment rolls out.

### REQ-INST-009: Verified Auto-Created Connection

**Status:** ADDED

The auto-created `WarpgateConnection` verifies the instance's TLS certificate whenever the operator knows it. With `tls.secretName`, or with `tls.certManager` (the `<name>-tls` Secret), the connection gets `caSecretRef` pointing at that Secret's `ca.crt` (or `tls.crt` if there is no `ca.crt`) and `insecureSkipVerify: false`. `tls.secretName` wins when both are set. Without either, the pod serves a self-signed certificate it generates at startup, so the connection skips verification. `tls.verifyConnection: true` makes the missing CA a reconcile error instead; `tls.verifyConnection: false` always skips verification.

**Scenarios:**

- **Given** a `WarpgateInstance` with `tls.secretName` whose Secret has `ca.crt` **When** the controller reconciles **Then** the connection has `caSecretRef: {name: <secretName>, key: ca.crt}` and verification on.
- **Given** a `WarpgateInstance` with `tls.certManager: true`, no `tls.secretName`, and an issued `<name>-tls` Secret with `ca.crt` **When** the controller reconciles **Then** the connection has `caSecretRef: {name: <name>-tls, key: ca.crt}` and verification on.
- **Given** a `WarpgateInstance` with `tls.certManager: false` and no `tls.secretName` **When** the controller reconciles **Then** the connection has `insecureSkipVerify: true`.
- **Given** `tls.verifyConnection: true`, `tls.certManager: false` and no `tls.secretName` **When** the controller reconciles **Then** no connection is created and `Ready=False` with reason `ConnectionFailed`.

### REQ-INST-010: Session Recording Settings

**Status:** ADDED

When `recordings` is set, the controller applies `recordings_enable` and, if `recordings.storage` is set, `recordings_storage` through the admin parameters API of the auto-created connection once a pod is ready. No other parameter is sent. It writes only when the parameters drift, the spec changes, or the credentials Secret changes, reads the result back, and, with recording enabled, has Warpgate test the storage. The outcome is reported on the `RecordingsConfigured` condition, separate from `Ready`, and never contains the credentials. When `recordings` is omitted the controller doesn't touch the parameters and the condition is absent. The CRD rejects `recordings` together with `createConnection: false`.

**Scenarios:**

- **Given** a ready `WarpgateInstance` with `recordings.storage` **When** the controller reconciles **Then** Warpgate has the S3 settings with the credentials from `credentialsSecretRef` and `RecordingsConfigured=True`.
- **Given** applied settings and no change **When** the controller reconciles **Then** it writes nothing to Warpgate.
- **Given** applied settings **When** they are changed in the admin UI **Then** the next reconcile reverts them.
- **Given** applied settings **When** the credentials Secret is updated **Then** the instance reconciles and the new credentials are applied.
- **Given** a missing Secret, an API error, or a failing storage test **When** the controller reconciles **Then** `RecordingsConfigured=False` with a specific reason, `Ready` is unaffected, and the controller retries.
- **Given** a Warpgate version that doesn't know a configured field **When** the controller reconciles **Then** `RecordingsConfigured=False` with reason `Unsupported` naming the field.
- **Given** a `WarpgateInstance` without `recordings` **When** the controller reconciles **Then** Warpgate's recording parameters are left alone.
