# Tasks

- [x] Client: `CreateUserRole` takes the expiry and sends it in the POST body
- [x] API: `spec.driftPolicy` (enum, default `Revert`), `status.appliedGeneration`; CRDs and chart CRDs regenerated
- [x] Controller: apply once per generation under `Ignore`; one shared error path for create and expiry
- [x] Tests: client body test; envtest for the create body, `Revert` default, `Ignore` steady state and spec change
- [x] Docs: `docs/crds/warpgate-user-role.md`
- [x] Living spec `openspec/specs/access-bindings/spec.md`
