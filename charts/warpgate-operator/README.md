# warpgate-operator Helm Chart

Kubernetes operator for managing [Warpgate](https://github.com/warp-tech/warpgate) bastion host
resources via CRDs. Mirrors the full surface of the
[Warpgate Terraform provider](https://registry.terraform.io/providers/warp-tech/warpgate/latest/docs).

## Prerequisites

- Kubernetes 1.25+
- Helm 3.10+
- [cert-manager](https://cert-manager.io/) (required for admission webhooks)

## Install

```bash
helm install warpgate-operator oci://ghcr.io/thereisnotime/charts/warpgate-operator \
  --namespace warpgate-operator \
  --create-namespace
```

## CRDs

The chart installs 10 CRDs under the `warpgate.warpgate.warp.tech/v1alpha1` API group:

| CRD | Purpose |
|-----|---------|
| `WarpgateInstance` | Deploy and manage Warpgate servers on Kubernetes |
| `WarpgateConnection` | Connect to external or self-hosted Warpgate instances |
| `Role` | Warpgate role |
| `User` | Warpgate user |
| `Target` | SSH, HTTP, MySQL, PostgreSQL, Kubernetes, RDP, or VNC target |
| `UserRole` | Bind a user to a role |
| `TargetRole` | Bind a target to a role |
| `PasswordCredential` | Password credential for a user |
| `PublicKeyCredential` | SSH public key credential for a user |
| `Ticket` | Short-lived access ticket |

## Configuration

| Parameter | Description | Default |
|-----------|-------------|---------|
| `image.repository` | Operator image repository | `ghcr.io/thereisnotime/warpgate-operator` |
| `image.tag` | Image tag (defaults to chart appVersion) | `""` |
| `image.pullPolicy` | Image pull policy | `IfNotPresent` |
| `replicaCount` | Number of operator replicas | `1` |
| `crds.install` | Install CRDs as part of the release | `true` |
| `rbac.create` | Create the manager ClusterRole and its binding (a ClusterRoleBinding, or RoleBindings when the watched namespaces are limited) | `true` |
| `serviceAccount.create` | Create a ServiceAccount | `true` |
| `webhooks.enabled` | Enable admission webhooks | `true` |
| `webhooks.certManager.enabled` | Use cert-manager for webhook TLS | `true` |
| `webhooks.certManager.issuerRef.name` | Existing Issuer/ClusterIssuer name (empty = create self-signed) | `""` |
| `metrics.enabled` | Enable metrics endpoint | `true` |
| `metrics.secure` | Serve metrics over HTTPS | `true` |
| `leaderElection.enabled` | Enable leader election for HA | `true` |
| `operator.watchNamespaces` | Namespaces to watch (empty = all, unless `operator.watchNamespaceSelector` is set) | `[]` |
| `operator.watchNamespaceSelector` | Label selector of additional namespaces to watch | `""` |
| `operator.secretSelector` | Label selector limiting the Secrets the operator caches and reads (empty = all) | `""` |
| `serviceAccountTokens.allowed` | ServiceAccounts the operator may request tokens for (`namespace` + `serviceAccounts` per entry); renders a Role and RoleBinding each | `[]` |
| `resources.requests.cpu` | CPU request | `100m` |
| `resources.requests.memory` | Memory request | `128Mi` |
| `resources.limits.cpu` | CPU limit | `500m` |
| `resources.limits.memory` | Memory limit | `256Mi` |

## Limiting the Watched Namespaces

By default the operator watches all namespaces and its ClusterRole is bound cluster-wide. Set
`operator.watchNamespaces` and/or `operator.watchNamespaceSelector` to watch only some namespaces:
the operator then caches and reads objects, including Secrets, only there, and the chart binds the
manager ClusterRole with a RoleBinding in each listed namespace and the release namespace instead
of a ClusterRoleBinding.

```yaml
operator:
  watchNamespaces:
    - team-a
  watchNamespaceSelector: warpgate.warp.tech/watch=true
```

Namespaces selected only by label need a RoleBinding to the
manager ClusterRole (`<fullname>-manager`), created alongside the label. The operator
restarts itself when the set of matching namespaces changes.

## Limiting the Secrets the Operator Reads

Inside the watched namespaces the operator caches every Secret by default. Set
`operator.secretSelector` to cache and read only Secrets carrying a label:

```yaml
operator:
  secretSelector: warpgate.warp.tech/managed=true
```

- Every Secret referenced by a Warpgate resource (connection auth and CA Secrets, target and
  password credential Secrets, the instance admin password, TLS and recording storage Secrets) must
  carry the label.
  A referenced Secret that exists without it puts the resource in `Ready=False` with reason
  `SecretNotSelected` and a message naming the missing label.
- Secrets the operator creates (user passwords, ticket values, the instance admin auth Secret)
  get the label automatically. Ones created by an older version don't have it: label them
  before turning the selector on, or delete them and let the operator recreate them.
- Secrets that are only mounted into the Warpgate pod (`sshKeysSecretName`, `databaseURLSecretRef`,
  the Vault token) are read by the kubelet, not the operator, and don't need the label.
- The selector must require at least one label the operator can set, e.g. `key=value`,
  `key in (a,b)` or `key`.

Kubernetes RBAC can't grant access by label, so the enforced boundary is still the namespace
(`operator.watchNamespaces`). The selector keeps everything else out of the operator's memory
and out of what its controllers can read through the cache.

## ServiceAccount Tokens for Kubernetes Targets

Kubernetes targets can use a short-lived token the operator requests for a ServiceAccount
(`spec.kubernetes.serviceAccountToken`) instead of a token in a Secret. The manager ClusterRole has no
permission for that. List each ServiceAccount the operator may request tokens for:

```yaml
serviceAccountTokens:
  allowed:
    - namespace: warpgate-operator
      serviceAccounts:
        - warpgate-k8s-drinking
```

Each entry renders a Role and RoleBinding in its namespace with `create` on `serviceaccounts/token` and
`get` on `serviceaccounts`, both limited by `resourceNames` to the listed ServiceAccounts. List each
namespace once (a duplicate fails the render). Nothing renders when `rbac.create` is `false`. The
ServiceAccount must also opt in with the `warpgate.warp.tech/token-audiences` and
`warpgate.warp.tech/token-cluster-urls` annotations. See the
[guide](https://github.com/thereisnotime/warpgate-operator/blob/main/docs/guides/kubernetes-serviceaccount-tokens.md).

## Links

- [GitHub](https://github.com/thereisnotime/warpgate-operator)
- [Warpgate](https://github.com/warp-tech/warpgate)
