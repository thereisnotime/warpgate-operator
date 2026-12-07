# WarpgateUserRole

A `WarpgateUserRole` binds a Warpgate user to a Warpgate role. This is the mechanism for granting users access to targets that are associated with the same role (via `WarpgateTargetRole`).

## Spec Fields

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `connectionRef` | `string` | Yes | - | Name of the `WarpgateConnection` CR in the same namespace |
| `username` | `string` | Yes | - | Warpgate username to bind |
| `roleName` | `string` | Yes | - | Warpgate role name to bind |
| `expiresAt` | `string` | No | - | RFC 3339 time after which the binding is revoked; unset means permanent. Sent with the create call |
| `driftPolicy` | `string` | No | `Revert` | `Revert` re-applies the binding and its expiry on every reconcile. `Ignore` applies them only when the spec, the user or the role changes, so a revoke or expiry change made in the Warpgate admin UI stays |

## Status Fields

| Field | Type | Description |
|-------|------|-------------|
| `userID` | `string` | Resolved Warpgate user UUID |
| `roleID` | `string` | Resolved Warpgate role UUID |
| `appliedGeneration` | `int64` | `metadata.generation` last applied to Warpgate |
| `conditions` | `[]Condition` | Standard Kubernetes conditions |

## Print Columns

| Column | Source |
|--------|--------|
| Username | `.spec.username` |
| RoleName | `.spec.roleName` |
| Ready | `.status.conditions[?(@.type=="Ready")].status` |

## Example

```yaml
apiVersion: warpgate.warpgate.warp.tech/v1alpha1
kind: WarpgateUserRole
metadata:
  name: john-doe-developers
spec:
  connectionRef: my-warpgate
  username: john.doe
  roleName: developers
```

## Validation

The following rules are enforced by the admission webhook on create and update:

- `spec.connectionRef` must not be empty
- `spec.username` must not be empty
- `spec.roleName` must not be empty

## Notes

- The user and role referenced by `username` and `roleName` must already exist in Warpgate (either managed by corresponding CRs or created externally).
- The operator resolves names to UUIDs and stores them in `status.userID` and `status.roleID`.
- Deleting the CR removes the user-role binding from Warpgate via the finalizer.
- Warpgate's add-role call reactivates a revoked assignment, so with `driftPolicy: Revert` a revoke made in the
  admin UI lasts only until the next reconcile. Use `Ignore` for time-bound grants that an admin must be able to cut short.
