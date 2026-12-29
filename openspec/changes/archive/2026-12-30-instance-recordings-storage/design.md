# Design

## Separate API payload

Warpgate's PUT changes every field that is present, and the existing `Parameters` struct always sends its booleans. Recordings use their own `RecordingsParameters` type with only the two recording fields, so nothing else is overwritten.

## When to write

GET never returns the secret key. The controller compares everything else and stores the Secret's UID and resourceVersion in `status.recordingsCredentialsVersion` to notice a rotation. No value derived from the secret is stored. If the condition is already `True` for the current generation and Secret revision and nothing drifted, it writes nothing. Writing on every pass would fill Warpgate's audit log.

## Version support

Recording parameters exist since Warpgate 0.27, `scratch_path` since 0.30 and `serve_through_warpgate` since 0.31. Older versions ignore unknown fields without an error. The controller reads the parameters back after a write and reports fields that didn't stick, which also works for custom images whose tag says nothing about the version.

## Failure reporting

Problems go to a separate `RecordingsConfigured` condition, since Warpgate itself is still up and other resources depend on `Ready`. The reconcile returns an error so retries back off. Credentials are stripped from messages because Warpgate and the storage service may echo them.

## Connection requirement

The settings go through the auto-created connection, so a CEL rule on the CRD rejects `recordings` with `createConnection: false`.

## Left out

- Azure and disk backends, and ambient AWS credentials. `backend` leaves room for them.
- Restoring the previous storage when `recordings` is removed. The operator doesn't know what it was.
