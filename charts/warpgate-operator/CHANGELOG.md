# Changelog

## [0.5.10](https://github.com/thereisnotime/warpgate-operator/compare/warpgate-operator-v0.5.9...warpgate-operator-v0.5.10) (2026-12-29)


### Features

* **instance:** configure session recordings and S3 storage ([63f8fb5](https://github.com/thereisnotime/warpgate-operator/commit/63f8fb5ebe6c21daa688a750a2f01b776521d01a)), refs [#208](https://github.com/thereisnotime/warpgate-operator/issues/208)
* **instance:** default to Warpgate 0.32.0 ([09f11d1](https://github.com/thereisnotime/warpgate-operator/commit/09f11d11c61be5f4371deef1f2b7fd89e8c23a61))


### Dependencies

* **deps:** bump Go to 1.27.5, Go modules, CI actions and tooling ([c798847](https://github.com/thereisnotime/warpgate-operator/commit/c798847022ea13108e92bc684ace62e7314c92a5))

## [0.5.9](https://github.com/thereisnotime/warpgate-operator/compare/warpgate-operator-v0.5.8...warpgate-operator-v0.5.9) (2026-12-18)


### Features

* **instance:** add proxyProtocol to the protocol listeners ([#199](https://github.com/thereisnotime/warpgate-operator/issues/199)) ([257c13d](https://github.com/thereisnotime/warpgate-operator/commit/257c13d6c336954228f8156572a7e3927e2eae30))

## [0.5.8](https://github.com/thereisnotime/warpgate-operator/compare/warpgate-operator-v0.5.7...warpgate-operator-v0.5.8) (2026-12-07)


### Features

* **instance:** default to Warpgate 0.31.1 ([#187](https://github.com/thereisnotime/warpgate-operator/issues/187)) ([08e581f](https://github.com/thereisnotime/warpgate-operator/commit/08e581ff6c7d7e75209443f6fdac16e535d1ba2a))
* **userrole:** send the expiry with the create call and add driftPolicy ([#180](https://github.com/thereisnotime/warpgate-operator/issues/180)) ([fd7fb02](https://github.com/thereisnotime/warpgate-operator/commit/fd7fb02b68be5c39c4387858df4bebf48aefc2e2))


### Bug Fixes

* **target:** send impersonation for Kubernetes targets on Warpgate 0.31 ([#186](https://github.com/thereisnotime/warpgate-operator/issues/186)) ([a7af69c](https://github.com/thereisnotime/warpgate-operator/commit/a7af69ccb8928068110a1079fc29e06d1a35824c))

## [0.5.7](https://github.com/thereisnotime/warpgate-operator/compare/warpgate-operator-v0.5.6...warpgate-operator-v0.5.7) (2026-11-26)


### Features

* **target:** short-lived ServiceAccount tokens for Kubernetes targets ([#174](https://github.com/thereisnotime/warpgate-operator/issues/174)) ([d3c5646](https://github.com/thereisnotime/warpgate-operator/commit/d3c5646cb26d5698ef68593a7fa6b6d0e5dd48c1))

## [0.5.6](https://github.com/thereisnotime/warpgate-operator/compare/warpgate-operator-v0.5.5...warpgate-operator-v0.5.6) (2026-11-26)


### Features

* **instance:** publish k8s/mysql/pg Services and k8s externalHost/externalPort ([#172](https://github.com/thereisnotime/warpgate-operator/issues/172)) ([d1f26c9](https://github.com/thereisnotime/warpgate-operator/commit/d1f26c99274909e4b40b9e220c7dfe50d89dea79))

## [0.5.5](https://github.com/thereisnotime/warpgate-operator/compare/warpgate-operator-v0.5.4...warpgate-operator-v0.5.5) (2026-11-26)


### Features

* **instance:** support distroless Warpgate images and default to 0.30.6 ([#168](https://github.com/thereisnotime/warpgate-operator/issues/168)) ([c165c39](https://github.com/thereisnotime/warpgate-operator/commit/c165c3996b717fe7672432248069c2b372704c98))

## [0.5.4](https://github.com/thereisnotime/warpgate-operator/compare/warpgate-operator-v0.5.3...warpgate-operator-v0.5.4) (2026-11-26)


### Features

* **instance:** http.externalPort for SSO redirect + fold open PRs + latest-green deps ([#166](https://github.com/thereisnotime/warpgate-operator/issues/166)) ([acecd2a](https://github.com/thereisnotime/warpgate-operator/commit/acecd2a55edc7b45b0f0142859a452a14b2a2302))

## [0.5.3](https://github.com/thereisnotime/warpgate-operator/compare/warpgate-operator-v0.5.2...warpgate-operator-v0.5.3) (2026-11-26)


### Bug Fixes

* **instance:** send Host=external_host on the operator's Warpgate API client ([#164](https://github.com/thereisnotime/warpgate-operator/issues/164)) ([9ebaa7f](https://github.com/thereisnotime/warpgate-operator/commit/9ebaa7fde5466659dc849bab60f04b28ea96ff76))

## [0.5.2](https://github.com/thereisnotime/warpgate-operator/compare/warpgate-operator-v0.5.1...warpgate-operator-v0.5.2) (2026-11-26)


### Bug Fixes

* **instance:** harden deployment (arg order, image tag, gateway RBAC, fsGroup) ([#162](https://github.com/thereisnotime/warpgate-operator/issues/162)) ([98beb80](https://github.com/thereisnotime/warpgate-operator/commit/98beb807e259e666326203283f6840e31c0a5c05))

## [0.5.1](https://github.com/thereisnotime/warpgate-operator/compare/warpgate-operator-v0.5.0...warpgate-operator-v0.5.1) (2026-11-26)


### Features

* **instance:** first-class OpenID Connect SSO on WarpgateInstance ([#160](https://github.com/thereisnotime/warpgate-operator/issues/160)) ([08cf144](https://github.com/thereisnotime/warpgate-operator/commit/08cf1441419e99b74ef9cb9e8d330158c0d9ea6c))

## [0.5.0](https://github.com/thereisnotime/warpgate-operator/compare/warpgate-operator-v0.4.11...warpgate-operator-v0.5.0) (2026-10-22)


### ⚠ BREAKING CHANGES

* WarpgateTarget tls blocks without a verify field now verify the target certificate. Targets with self-signed or otherwise untrusted certificates that relied on the old implicit false need an explicit verify: false.

### Features

* v0.30.0 release — namespace scoping, graphics_pipeline RDP, Vault backends, dep bump ([#139](https://github.com/thereisnotime/warpgate-operator/issues/139)) ([ffcb80f](https://github.com/thereisnotime/warpgate-operator/commit/ffcb80f94c37685add94e179e1b968563c4fa3e8))


### Bug Fixes

* harden database URL handling, TLS verification and password rotation ([#128](https://github.com/thereisnotime/warpgate-operator/issues/128)) ([72c9c0f](https://github.com/thereisnotime/warpgate-operator/commit/72c9c0f5040d398ca06d6313b745b910e0516385))

## [0.4.11](https://github.com/thereisnotime/warpgate-operator/compare/warpgate-operator-v0.4.10...warpgate-operator-v0.4.11) (2026-09-16)


### Features

* add configurable reconcile interval ([62017e0](https://github.com/thereisnotime/warpgate-operator/commit/62017e02307f9b1ea073f662f7a49cd7adc80308))
* add Warpgate v0.29 target types and role defaults ([#111](https://github.com/thereisnotime/warpgate-operator/issues/111)) ([2b4b835](https://github.com/thereisnotime/warpgate-operator/commit/2b4b835c12b9a718001da3edfd79813a79904154))
* configurable reconcile interval ([d7877e6](https://github.com/thereisnotime/warpgate-operator/commit/d7877e633489f9be9e4247417a18256ae78031ee))
* **helm:** add optional NetworkPolicy for the operator pod ([6503a60](https://github.com/thereisnotime/warpgate-operator/commit/6503a60870c92e4a28b168fa2d78364d179c0120))
* **helm:** add optional NetworkPolicy for the operator pod ([25e659b](https://github.com/thereisnotime/warpgate-operator/commit/25e659b7ebaea34aa84bf6691bc134e741751fd1))
* **helm:** add ServiceMonitor template for Prometheus Operator ([de43551](https://github.com/thereisnotime/warpgate-operator/commit/de435519a2165e72f44d97cad590c581aab6c490))
* **helm:** add ServiceMonitor template for Prometheus Operator ([006d9cb](https://github.com/thereisnotime/warpgate-operator/commit/006d9cb0cee415d0990912aa09a8f6bb35f6d9f8))


### Bug Fixes

* **ci:** add missing operator.reconcileInterval in values.yaml, gofmt ticket test ([09b8074](https://github.com/thereisnotime/warpgate-operator/commit/09b8074281c762e2a87d90d86f3003904b902d4f))
* **helm:** make reconcile-interval arg conditional, skip in CI install test ([d85a004](https://github.com/thereisnotime/warpgate-operator/commit/d85a00404a1e733174d588e52528639256e85a0a))

## [0.4.10](https://github.com/thereisnotime/warpgate-operator/compare/warpgate-operator-v0.4.9...warpgate-operator-v0.4.10) (2026-09-01)


### Features

* add CRD TargetGroup ([#82](https://github.com/thereisnotime/warpgate-operator/issues/82)) ([7b34e53](https://github.com/thereisnotime/warpgate-operator/commit/7b34e53b00b287500817e036be1756f3f0926400))

## [0.4.9](https://github.com/thereisnotime/warpgate-operator/compare/warpgate-operator-v0.4.8...warpgate-operator-v0.4.9) (2026-06-11)


### Features

* **target:** add postgres protocol version ([2a898be](https://github.com/thereisnotime/warpgate-operator/commit/2a898be2d7172f77d418946eff92004577189e24))
* **target:** add postgres protocol version ([aab4ea3](https://github.com/thereisnotime/warpgate-operator/commit/aab4ea35c20a9df9f779494513dd7c754374f16c))

## [0.4.8](https://github.com/thereisnotime/warpgate-operator/compare/warpgate-operator-v0.4.7...warpgate-operator-v0.4.8) (2026-06-11)


### Features

* add rate limit and ticket configuration fields to targets ([1752f1f](https://github.com/thereisnotime/warpgate-operator/commit/1752f1f707b6c2995ae4b3be600059a36f8c9ad5))
* add rate limit and ticket configuration fields to targets ([ef3abc7](https://github.com/thereisnotime/warpgate-operator/commit/ef3abc702d89eb358366a8d1fdf1d0eee0f6f5b4))
* add SSH jump host support ([0714c51](https://github.com/thereisnotime/warpgate-operator/commit/0714c51e0592cfcfc3b6defd89427a2f95c599dc))
* add SSH jump host support ([b7ebd52](https://github.com/thereisnotime/warpgate-operator/commit/b7ebd52327c09fd500cc9de91a097780fa8eef1b))

## [0.4.7](https://github.com/thereisnotime/warpgate-operator/compare/warpgate-operator-v0.4.6...warpgate-operator-v0.4.7) (2026-04-13)


### Bug Fixes

* **chart:** remove double blank line from CHANGELOG, use latest image tag in ArtifactHub annotation ([a51635e](https://github.com/thereisnotime/warpgate-operator/commit/a51635e339282f473e4990eb058d404a0460796d))

## [0.4.6](https://github.com/thereisnotime/warpgate-operator/compare/warpgate-operator-v0.4.5...warpgate-operator-v0.4.6) (2026-04-13)

### Bug Fixes

* **chart:** add README and artifacthub images annotation ([aefbb00](https://github.com/thereisnotime/warpgate-operator/commit/aefbb00b900464d62cf3aa5342a4df39db1dee75))
* markdown lint errors in CONTRIBUTORS.md and chart CHANGELOG ([aaff9e3](https://github.com/thereisnotime/warpgate-operator/commit/aaff9e345543c49f547347ebcb065131475faf8a))

## [0.4.5](https://github.com/thereisnotime/warpgate-operator/compare/warpgate-operator-v0.4.4...warpgate-operator-v0.4.5) (2026-04-13)

### Features

* add Helm chart for operator deployment ([d3724ee](https://github.com/thereisnotime/warpgate-operator/commit/d3724ee4a7f815a6199be66896d425b20ef94b72))
* add validation and defaulting webhooks for all 9 CRDs ([8bffed2](https://github.com/thereisnotime/warpgate-operator/commit/8bffed2fb6058764613424fd9f915164fe6a78b0))
* add WarpgateInstance CRD to deploy and manage Warpgate servers ([e9a8266](https://github.com/thereisnotime/warpgate-operator/commit/e9a8266061fec37b949414fd1a0721eba1c81cd3))
* align WarpgateInstance with official Warpgate Helm chart ([a3a01ba](https://github.com/thereisnotime/warpgate-operator/commit/a3a01ba4ed8beef51e15396ee45aebf1e3e01a34))
* complete webhook validation with cert-manager, tests, and docs ([6ae468a](https://github.com/thereisnotime/warpgate-operator/commit/6ae468aac36efd1ae8033fc4613f7475ff2419cc))
* **release:** independent versioning for operator and helm chart ([4359f22](https://github.com/thereisnotime/warpgate-operator/commit/4359f22760efbd9d714f7e8ce352f1f09a17ab0f))
* support bearer token auth for OTP-enabled Warpgate instances ([915e1c6](https://github.com/thereisnotime/warpgate-operator/commit/915e1c6897c59a2ea85e29c0c6674de04555c62c))

### Bug Fixes

* add missing RBAC for WarpgateInstance, Deployments, ConfigMaps, PVCs, cert-manager ([8adca00](https://github.com/thereisnotime/warpgate-operator/commit/8adca00ffd01f587c8de336b60a9c5f4fdb2386d))
* auto-sync generated CRDs to Helm chart templates ([80baffa](https://github.com/thereisnotime/warpgate-operator/commit/80baffa0de7874b599e1ceae3a096cfa21f36838))
* **release:** properly bump Chart.yaml on release, add Artifact Hub metadata ([738dfc4](https://github.com/thereisnotime/warpgate-operator/commit/738dfc4094fc2f63d466ae91c98c3c731ff1ea12))
* **release:** push container image with version tag (no v prefix), add ct-values ([442b053](https://github.com/thereisnotime/warpgate-operator/commit/442b0536cc2b83f8269c000d9e541228f920dd6d))
* **release:** use x-release-please-version annotations in Chart.yaml ([ec065ce](https://github.com/thereisnotime/warpgate-operator/commit/ec065ce0457b2bee0f7e8919b2e8a22ebce6b7bc))
* remove all stale token references from docs, charts, and CRD descriptions ([d3a20d0](https://github.com/thereisnotime/warpgate-operator/commit/d3a20d0538888cdd6a0c5917f02314de23159fea))
* use X-Warpgate-Token header instead of Authorization Bearer ([40bcd7f](https://github.com/thereisnotime/warpgate-operator/commit/40bcd7f926f56c97d451a7c6b45b53aa81e7c059))

## [0.4.4](https://github.com/thereisnotime/warpgate-operator/compare/charts/warpgate-operator-v0.4.3...charts/warpgate-operator-v0.4.4) (2026-04-13)

### Bug Fixes

* migrate to independent chart versioning via release-please multi-package config
