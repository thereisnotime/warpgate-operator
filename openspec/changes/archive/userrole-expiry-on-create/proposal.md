# UserRole: expiry on create, and a drift policy

## Summary

Send `expiresAt` with the add-role call, and add `spec.driftPolicy` so a time-bound binding can be revoked in the
Warpgate admin UI without the operator granting it back.

## Motivation

`WarpgateUserRole` is a good fit for just-in-time access: something writes a CR with a short `expiresAt`, and
Warpgate enforces the expiry itself. Two things get in the way:

- The binding is created without an expiry and the expiry is set by a second call. If the operator stops between
  the two, the user keeps a permanent role.
- Every reconcile calls add-role and then sets the expiry. Warpgate's add-role reactivates a revoked assignment
  (`idempotent_grant`), so an admin who revokes a grant in the UI sees it come back on the next pass.

## What Changes

- `CreateUserRole` sends `{"expires_at": ...}` in the POST body. Warpgate has accepted that body since the
  role-expiry API was added, and keeps the stored expiry when the assignment is already active, so the controller
  still sets the expiry with a PUT afterwards.
- New optional `spec.driftPolicy`, `Revert` (default, today's behaviour) or `Ignore`. With `Ignore` the controller
  applies the binding when the generation, the resolved user ID or the resolved role ID differs from what it last
  applied, and leaves the binding alone otherwise.
- New `status.appliedGeneration`.
- Docs and the living spec.

## Out of scope

`WarpgateTargetRole` has no expiry and no revoke path of its own, so it keeps re-asserting.
