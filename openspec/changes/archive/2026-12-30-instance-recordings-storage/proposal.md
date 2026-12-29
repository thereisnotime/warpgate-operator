# Session Recording Storage on WarpgateInstance

## Summary

Add `spec.recordings` to `WarpgateInstance` so session recording and its S3 storage are configured declaratively ([#208](https://github.com/thereisnotime/warpgate-operator/issues/208)).

## Motivation

`spec.recordSessions` only takes effect at initial setup and only knows on or off. Storing recordings in S3 meant using the admin UI or a separate Job against the admin API.

## What Changes

- New optional `spec.recordings` with `enabled` and an S3 `storage` block, applied through the admin parameters API on new and existing instances.
- The credentials Secret is watched, so a rotation is applied without a restart.
- New `RecordingsConfigured` condition and `status.recordingsCredentialsVersion`.

## Breaking Changes

None. Without `spec.recordings` nothing changes.
