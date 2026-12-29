# Instance Management Delta

## ADDED Requirements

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
