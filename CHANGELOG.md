# Changelog

## [2.48.0](https://github.com/conplementAG/cops-hq/compare/v2.47.0...v2.48.0) (2026-12-30)


### Features

* **helm:** add opt-in rollback-on-failure, history-max and description settings ([83a4859](https://github.com/conplementAG/cops-hq/commit/83a485977102e07c694511560c749cce268342ce))
* **terraform:** add opt-in plan JSON skip and plan storage in the backend storage account ([68b3f81](https://github.com/conplementAG/cops-hq/commit/68b3f8140d18b6dc6421475d34ca95f5981ee9ed))


### Bug Fixes

* **docker:** install apt-transport-https non-interactively ([1b73438](https://github.com/conplementAG/cops-hq/commit/1b73438a1b7c60ea9ad5d41e80f3e6e372b85c56))
* **helm:** keep the release description one argument ([bc8181d](https://github.com/conplementAG/cops-hq/commit/bc8181daad52cb30d8ff7ab599158e55ecf63ac2))
* **helm:** support an unlimited release history with HistoryMax ([ccdd1f6](https://github.com/conplementAG/cops-hq/commit/ccdd1f61fe92ce46d044cb66edff6fa999ab6ad9))
* **helm:** use --atomic for RollbackOnFailure with helm 3 ([9852576](https://github.com/conplementAG/cops-hq/commit/9852576d2c33193bc5145a9e810a3ffcba55ce3d))
* **terraform:** keep other lifecycle rules, key the plan blob by state and only warn on a failed plan delete ([c50d622](https://github.com/conplementAG/cops-hq/commit/c50d622a61f26189501100194d8e57a693b5333e))
* **terraform:** keep the applied plan for reruns and only treat a missing management policy as empty ([aad05b3](https://github.com/conplementAG/cops-hq/commit/aad05b3f701f90d351c108a646032ecfd459da83))
* **terraform:** reject plan run ids that are not a safe blob folder name ([5d835d1](https://github.com/conplementAG/cops-hq/commit/5d835d1a17d59a1c5236c49d70de52d562d1ab03))

## [2.47.0](https://github.com/conplementAG/cops-hq/compare/v2.46.0...v2.47.0) (2026-10-12)


### Features

* quaterly 10/2026 ([bf4a61a](https://github.com/conplementAG/cops-hq/commit/bf4a61a69c56328fa52497b79ff45c799f6c58e3))

## [2.46.0](https://github.com/conplementAG/cops-hq/compare/v2.45.0...v2.46.0) (2026-07-23)


### Features

* **deps:** quarterly updates ([0a6f30e](https://github.com/conplementAG/cops-hq/commit/0a6f30ee00836be24a8a5b73995c154f9789a544))

## [2.45.0](https://github.com/conplementAG/cops-hq/compare/v2.44.1...v2.45.0) (2026-07-09)


### Features

* **naming:** add signalr to naming convention ([2c12482](https://github.com/conplementAG/cops-hq/commit/2c12482ca5a7a5b1226c6f5381b62ca14c64b460))

## [2.44.1](https://github.com/conplementAG/cops-hq/compare/v2.44.0...v2.44.1) (2026-07-09)


### Bug Fixes

* **helm:** add  "--server-side true" in helm when --force-conflicts is used ([8533814](https://github.com/conplementAG/cops-hq/commit/8533814dff63b6f2364aabb975a3a3bb34568f01))

## [2.44.0](https://github.com/conplementAG/cops-hq/compare/v2.43.0...v2.44.0) (2026-07-06)


### Features

* **helm:** add flag to allow force getting ownership ([f241044](https://github.com/conplementAG/cops-hq/commit/f241044060fe67b33464fb89cb2477b79e15eeed))

## [2.43.0](https://github.com/conplementAG/cops-hq/compare/v2.42.0...v2.43.0) (2026-07-02)


### Features

* **tf:** add new parameter "blobPublicAccess" and "crossTenantReplication" ([8a0202b](https://github.com/conplementAG/cops-hq/commit/8a0202b28f536b8e047d2f7ee988e9a4e4f03bca))

## [2.42.0](https://github.com/conplementAG/cops-hq/compare/v2.41.0...v2.42.0) (2026-04-07)


### Features

* quarterly 2026 ([5a8004c](https://github.com/conplementAG/cops-hq/commit/5a8004cdffc9cddd1c8dfaf03a2fc0a80e5be99c))

## [2.41.0](https://github.com/conplementAG/cops-hq/compare/v2.40.1...v2.41.0) (2026-02-13)


### Features

* allow to override path for helm values.yaml and override files ([1e90d9e](https://github.com/conplementAG/cops-hq/commit/1e90d9e9ebf61cfb058a4cae225885245bc879c8))

## [2.40.1](https://github.com/conplementAG/cops-hq/compare/v2.40.0...v2.40.1) (2026-01-23)


### Bug Fixes

* **dependencies:** downgrade minimum azure cli version check ([c689a79](https://github.com/conplementAG/cops-hq/commit/c689a79b208963192a78b556a2199254a827f3e9))

## [2.40.0](https://github.com/conplementAG/cops-hq/compare/v2.39.0...v2.40.0) (2026-01-08)


### Features

* quarterly 01/2026 ([d999b8f](https://github.com/conplementAG/cops-hq/commit/d999b8fe0f2146e23d8f970405881a35fd77723a))

## [2.39.0](https://github.com/conplementAG/cops-hq/compare/v2.38.1...v2.39.0) (2025-11-04)


### Features

* add Azure Managed Redis resource type ([bc8d18d](https://github.com/conplementAG/cops-hq/commit/bc8d18dbe49d70168b64e9108378098f6d1bcaa8))

## [2.38.1](https://github.com/conplementAG/cops-hq/compare/v2.38.0...v2.38.1) (2025-10-30)


### Bug Fixes

* add naming convention for AzureCacheForRedis resource type ([b3587e9](https://github.com/conplementAG/cops-hq/commit/b3587e93b705f4df75b5555d5168e5cbe5211229))

## [2.38.0](https://github.com/conplementAG/cops-hq/compare/v2.37.0...v2.38.0) (2025-10-23)


### Features

* **tf:** configure storage account default portal access ([e348252](https://github.com/conplementAG/cops-hq/commit/e3482527b54fbd2ad58a94d698ab8ff7e07d3287))

## [2.37.0](https://github.com/conplementAG/cops-hq/compare/v2.36.0...v2.37.0) (2025-10-07)


### Features

* quaterly 10/2025 ([8788d9d](https://github.com/conplementAG/cops-hq/commit/8788d9d140d513bb977a5e49b11db38187685a9d))

## [2.36.0](https://github.com/conplementAG/cops-hq/compare/v2.35.0...v2.36.0) (2025-09-18)


### Features

* **tf:** configure smb file share for tf storage ([c1b5ede](https://github.com/conplementAG/cops-hq/commit/c1b5ede5875c183a6b394aafa4a44765d55ada14))

## [2.35.0](https://github.com/conplementAG/cops-hq/compare/v2.34.0...v2.35.0) (2025-07-15)


### Features

* quarterly upgrades ([36bb103](https://github.com/conplementAG/cops-hq/commit/36bb1032bd41dc8d027f53fced7da231f3b71324))

## [2.34.0](https://github.com/conplementAG/cops-hq/compare/v2.33.0...v2.34.0) (2025-06-30)


### Features

* **naming:** extend conventions, add germany west ([f4e2d27](https://github.com/conplementAG/cops-hq/commit/f4e2d27a5ee7bb1c5e86c82babecc0c5d5b40324))

## [2.33.0](https://github.com/conplementAG/cops-hq/compare/v2.32.0...v2.33.0) (2025-05-16)


### Features

* **naming:** added app reg / claims mapping ([585f470](https://github.com/conplementAG/cops-hq/commit/585f47035a8180f53b56d9435a2b6d04500a0d9d))

## [2.32.0](https://github.com/conplementAG/cops-hq/compare/v2.31.0...v2.32.0) (2025-04-17)


### Features

* **terraform-recipe:** extent terraform recipe to retrieve all tf output values as json ([d5c4d8a](https://github.com/conplementAG/cops-hq/commit/d5c4d8a0f1426fe5fac443e728e6f983383471a1))

## [2.31.0](https://github.com/conplementAG/cops-hq/compare/v2.30.0...v2.31.0) (2025-04-11)


### Features

* **housekeeping:** quaterly upgrades ([3b8c804](https://github.com/conplementAG/cops-hq/commit/3b8c804b8c2b6faccada672be390f2fe7c929342))

## [2.30.0](https://github.com/conplementAG/cops-hq/compare/v2.29.0...v2.30.0) (2025-03-04)


### Features

* **login:** add separate flag for managed identity tenant id ([8a24454](https://github.com/conplementAG/cops-hq/commit/8a244541760435be3afb905a4a247a1358b41c02))

## [2.29.0](https://github.com/conplementAG/cops-hq/compare/v2.28.0...v2.29.0) (2025-03-03)


### Features

* **login:** add support for user- and system assigned managed identity for azure login ([49c4522](https://github.com/conplementAG/cops-hq/commit/49c4522bf2db7cf1aa86ce536717984bbe42b12b))
* **login:** adds managed identity login to readme ([5fc4dd8](https://github.com/conplementAG/cops-hq/commit/5fc4dd856ee39e92b54986ab707c361383422fb0))
* **login:** adds managed identity logins to Login function documentation ([085adfc](https://github.com/conplementAG/cops-hq/commit/085adfcb04c9923b7bea9dc25fd7d8c3cff19cda))

## [2.28.0](https://github.com/conplementAG/cops-hq/compare/v2.27.0...v2.28.0) (2024-12-16)


### Features

* update all go dependencies ([cd35203](https://github.com/conplementAG/cops-hq/commit/cd352032149c370d20ab7fe709e527aac3831dc2))

## [2.27.0](https://github.com/conplementAG/cops-hq/compare/v2.26.0...v2.27.0) (2024-09-30)


### Features

* **check-dependencies:** update min requirements ([69ff24e](https://github.com/conplementAG/cops-hq/commit/69ff24ea3934820d72922d73973c8c9c138dd32d))
* **Dockerfile:** enforce usage of linux base image for consistent builds ([5b26bdd](https://github.com/conplementAG/cops-hq/commit/5b26bdddd757be5141b68167738c96414a8461dd))

## [2.26.0](https://github.com/conplementAG/cops-hq/compare/v2.25.1...v2.26.0) (2024-09-30)


### Features

* quaterly upgrade ([aa46b43](https://github.com/conplementAG/cops-hq/commit/aa46b438b884ce5cd41b41cfa9cc2a0f037199d5))

## [2.25.1](https://github.com/conplementAG/cops-hq/compare/v2.25.0...v2.25.1) (2024-09-26)


### Bug Fixes

* **login:** use "-p=secret" format for service-principal login ([126297a](https://github.com/conplementAG/cops-hq/commit/126297a965e4db34def37b311b178cc691d0a133))

## [2.25.0](https://github.com/conplementAG/cops-hq/compare/v2.24.0...v2.25.0) (2024-06-13)


### Features

* **naming:** add azure service bus resource type and conventions ([aefffc0](https://github.com/conplementAG/cops-hq/commit/aefffc0f90240af7c9f299cdb511e5e4febe09fb))

## [2.24.0](https://github.com/conplementAG/cops-hq/compare/v2.23.1...v2.24.0) (2024-06-12)


### Features

* **naming:** add elastic search resource type and conventions ([cce6f39](https://github.com/conplementAG/cops-hq/commit/cce6f39677c9db4fd2eb7bc888fc96a42371919c))

## [2.23.1](https://github.com/conplementAG/cops-hq/compare/v2.23.0...v2.23.1) (2024-05-17)


### Bug Fixes

* **tf:** disable global fatal setting temporary in terraform plan ([c4dfc21](https://github.com/conplementAG/cops-hq/commit/c4dfc21605a0ff56e2e06ce03d1864e24abb4647))

## [2.23.0](https://github.com/conplementAG/cops-hq/compare/v2.22.0...v2.23.0) (2024-05-03)


### Features

* **plan analyzer:** bring back plan analyzer ([88d3e0a](https://github.com/conplementAG/cops-hq/commit/88d3e0a1c7013d561f9c8dbd7aa58a658979c93c))

## [2.22.0](https://github.com/conplementAG/cops-hq/compare/v2.21.0...v2.22.0) (2024-04-23)


### Features

* **terraform:** explicit error for unknown exit code in terraform plan ([eba0de4](https://github.com/conplementAG/cops-hq/commit/eba0de453a846e19a45913b16b85efe8e0fa3153))
* **terraform:** use terraform for plan analyzing ([1b2838c](https://github.com/conplementAG/cops-hq/commit/1b2838cdee4b28347cc284c16328f49c15ac3920))

## [2.21.0](https://github.com/conplementAG/cops-hq/compare/v2.20.0...v2.21.0) (2024-04-18)


### Features

* **naming:** extend naming service for azure data factory ([1a0fb7c](https://github.com/conplementAG/cops-hq/commit/1a0fb7c2f8892883613f3592b64bcafa3d788d7d))

## [2.20.0](https://github.com/conplementAG/cops-hq/compare/v2.19.0...v2.20.0) (2024-04-18)


### Features

* **terraform:** plan analysis on output variable change only ([9295565](https://github.com/conplementAG/cops-hq/commit/929556535737a3976d39242a2dea992edfaf207c))

## [2.19.0](https://github.com/conplementAG/cops-hq/compare/v2.18.0...v2.19.0) (2024-04-17)


### Features

* **housekeeping:** upgrade go dependencies ([c5c596f](https://github.com/conplementAG/cops-hq/commit/c5c596ff7afbea2c905336c106bb1fabaf5e82ba))

## [2.18.0](https://github.com/conplementAG/cops-hq/compare/v2.17.0...v2.18.0) (2024-04-15)


### Features

* **executor:** include stdout in case of errors ([7fd110f](https://github.com/conplementAG/cops-hq/commit/7fd110f813e000fd84f1edf7776fa2acd2628c24))

## [2.17.0](https://github.com/conplementAG/cops-hq/compare/v2.16.0...v2.17.0) (2024-03-25)


### Features

* **dependencies:** update ([d6adafd](https://github.com/conplementAG/cops-hq/commit/d6adafd047e647d18c8923311002ae7113a7034d))

## [2.16.0](https://github.com/conplementAG/cops-hq/compare/v2.15.0...v2.16.0) (2024-02-13)


### Features

* **azure-resource-type:** add eventgrid namespace and topicspace resources ([869c6eb](https://github.com/conplementAG/cops-hq/commit/869c6eb7ddfd1362fccdfc3385235bc0352dd44b))

## [2.15.0](https://github.com/conplementAG/cops-hq/compare/v2.14.2...v2.15.0) (2024-02-13)


### Features

* **helm-receipe:** make deployment more configurable ([c3fe4e7](https://github.com/conplementAG/cops-hq/commit/c3fe4e79817c57b01c2cc622e27713f6cfa41c44))

## [2.14.2](https://github.com/conplementAG/cops-hq/compare/v2.14.1...v2.14.2) (2024-02-06)


### Bug Fixes

* **terraform-recipe:** use retry logic with execute function ([cec9fa7](https://github.com/conplementAG/cops-hq/commit/cec9fa7aee7d656be4d8bd8ff8c77242963dbc59))
* **util:** adapt error handling in case of retry functions ([b9b26a2](https://github.com/conplementAG/cops-hq/commit/b9b26a2872db40044aa059fe4e76e59cfc6d0322))

## [2.14.1](https://github.com/conplementAG/cops-hq/compare/v2.14.0...v2.14.1) (2024-02-05)


### Bug Fixes

* **terraform:** add prefix to plan analyzer error ([02be651](https://github.com/conplementAG/cops-hq/commit/02be6510086da099af2d358bef76d0eba3ecb44a))
* **terraform:** use storageSettings retry count for network rules ([e84061a](https://github.com/conplementAG/cops-hq/commit/e84061a6eb5341fb94e003314fe7509f7905f9bf))

## [2.14.0](https://github.com/conplementAG/cops-hq/compare/v2.13.1...v2.14.0) (2024-01-29)


### Features

* **info:** add new info properties in cluster and environment info ([2a0276e](https://github.com/conplementAG/cops-hq/commit/2a0276e8485a4c2360ca46634313ed0fb9c3149d))
* **naming:** extend naming service with new resource types ([81b4c49](https://github.com/conplementAG/cops-hq/commit/81b4c4922894a0e48883bb2146d1d7f594f125fb))
* **tf:** extent terraform recipe to allow output tf output variables ([4cc0164](https://github.com/conplementAG/cops-hq/commit/4cc01648d038413542ff7c70f72e82e2f7ccd7e6))

## [2.13.1](https://github.com/conplementAG/cops-hq/compare/v2.13.0...v2.13.1) (2023-10-09)


### Bug Fixes

* **docu:** adapt name of plan analyze file in terraform recipe ([d500267](https://github.com/conplementAG/cops-hq/commit/d5002677ac3a2d17c9609cdf9f95f7563198a268))
* **tfrecipe:** do not analyze plan in destory flow ([2c42e94](https://github.com/conplementAG/cops-hq/commit/2c42e94700038397372b20ad0a02b6cd54cd4007))

## [2.13.0](https://github.com/conplementAG/cops-hq/compare/v2.12.0...v2.13.0) (2023-10-06)


### Features

* go 1.21, dependencies updates ([f794183](https://github.com/conplementAG/cops-hq/commit/f7941839b81ac351d6ad41fcabb9cffe3ea00d64))
* **terraform:** persist file to indicate plan changes ([f4a55e3](https://github.com/conplementAG/cops-hq/commit/f4a55e3f1c4f7abbbfe764521c3ee4942d3c748b))


### Bug Fixes

* **terraform:** plan cleanup for relative file paths ([7f57b57](https://github.com/conplementAG/cops-hq/commit/7f57b57b0b1418b89d10bd7a9edbde116ca9b103))

## [2.12.0](https://github.com/conplementAG/cops-hq/compare/v2.11.0...v2.12.0) (2023-09-25)


### Features

* **terraform-recipe:** add configurable container create retry count ([701c2ba](https://github.com/conplementAG/cops-hq/commit/701c2baf352f208f8881590dfb71eb9e5f914de8))

## [2.11.0](https://github.com/conplementAG/cops-hq/compare/v2.10.1...v2.11.0) (2023-09-14)


### Features

* **dependency-check:** add vim as optional dependency ([0252c24](https://github.com/conplementAG/cops-hq/commit/0252c249027ac74c365d8ad04a37d55b3e25b309))
* **sops-recipe:** regenerate MAC functionality ([1876113](https://github.com/conplementAG/cops-hq/commit/1876113e0fecb9b77f0c6ab21101339ef70526a8))

## [2.10.1](https://github.com/conplementAG/cops-hq/compare/v2.10.0...v2.10.1) (2023-09-05)


### Bug Fixes

* **dependencies-check:** adapt logic for sops version ([25b41dc](https://github.com/conplementAG/cops-hq/commit/25b41dc4369fc2663ac3c52d1490fb35e8b53a87))

## [2.10.0](https://github.com/conplementAG/cops-hq/compare/v2.9.0...v2.10.0) (2023-06-07)


### Features

* **clusterinfo:** remove oidc issuer from cluster-info  ([06b53ee](https://github.com/conplementAG/cops-hq/commit/06b53eeb8ac5b710b891ef6ba2c55f3103c638ff))
* **info:** Cluster and Environment config ([268203e](https://github.com/conplementAG/cops-hq/commit/268203eb6ae34ef365926f74ceddb216a05e628e))

## [2.9.0](https://github.com/conplementAG/cops-hq/compare/v2.8.0...v2.9.0) (2023-05-31)


### Features

* **naming:** better error messages ([4b64f78](https://github.com/conplementAG/cops-hq/commit/4b64f78e15e860e469d77ac9f132f73d1857e44c))

## [2.8.0](https://github.com/conplementAG/cops-hq/compare/v2.7.0...v2.8.0) (2023-05-25)


### Features

* **terraform:** apply retry for storage container creation ([636e0d1](https://github.com/conplementAG/cops-hq/commit/636e0d15d80d18c3c9edd2d18ee29df8d2053f66))

## [2.7.0](https://github.com/conplementAG/cops-hq/compare/v2.6.0...v2.7.0) (2023-05-24)


### Features

* **clusterinfo:** extend clusterinfo for oidc issure profile url ([2dbee1b](https://github.com/conplementAG/cops-hq/commit/2dbee1bb432b223da603e16b0ac7d2e72cffbab7))

## [2.6.0](https://github.com/conplementAG/cops-hq/compare/v2.5.0...v2.6.0) (2023-05-09)


### Features

* loud executor for azure interactive login ([383832c](https://github.com/conplementAG/cops-hq/commit/383832c03e720b91b2cf6050ed53c834ada9e58c))

## [2.5.0](https://github.com/conplementAG/cops-hq/compare/v2.4.0...v2.5.0) (2023-04-19)


### Features

* **docker:** updated dependencies ([54f4d5b](https://github.com/conplementAG/cops-hq/commit/54f4d5b6cc59016412a314ef6d179cd2e3ac7b3a))
* **naming-service:** add a KeyVaultWithoutHyphens resource to allow all parts to be used with key vaults ([3761a37](https://github.com/conplementAG/cops-hq/commit/3761a37c5ebc5f721c43cf74a5b1abc173f89b18))
* **naming-service:** added color part ([9af33ee](https://github.com/conplementAG/cops-hq/commit/9af33ee1d54f39adf5aa6aac9ac34dd6a0c0f271))
* **naming-service:** keyvault naming without hyphens due to max char limitations ([e490bf4](https://github.com/conplementAG/cops-hq/commit/e490bf43e5506f6dd5ae02d9ecc6dfae5acc88ff))
* **naming-service:** mongo atlas resource ([808cc10](https://github.com/conplementAG/cops-hq/commit/808cc10365814fed04786265b8265a38fd3354ab))


### Bug Fixes

* **naming-service:** color should be optional ([ee3bacc](https://github.com/conplementAG/cops-hq/commit/ee3bacc9d73a3ee98417ccc600703393c1ffae78))

## [2.4.0](https://github.com/conplementAG/cops-hq/compare/v2.3.0...v2.4.0) (2023-04-04)


### Features

* **dependencies-check:** add kubelogin ([ff71e9a](https://github.com/conplementAG/cops-hq/commit/ff71e9ada3580b657c3a40ea85a5487be9858af0))

## [2.3.0](https://github.com/conplementAG/cops-hq/compare/v2.2.0...v2.3.0) (2023-01-12)


### Features

* **command:** make command factory public ([c022ecf](https://github.com/conplementAG/cops-hq/commit/c022ecfde4670e9bb97f3e79f2c17c81b361e655))

## [2.2.0](https://github.com/conplementAG/cops-hq/compare/v2.1.1...v2.2.0) (2022-12-12)


### Features

* **terraform recipe:** allow ip as cidr and  optimization ([f8a98ff](https://github.com/conplementAG/cops-hq/commit/f8a98fff605c32eacbb3b568ad4649e0ec91b152))

## [2.1.1](https://github.com/conplementAG/cops-hq/compare/v2.1.0...v2.1.1) (2022-11-28)


### Bug Fixes

* **terraform-recipe:** use ExecuteCmd for az cmds with tags argument ([8af9c56](https://github.com/conplementAG/cops-hq/commit/8af9c5637d392fc2aa4b6fe809906615d8376b8e))

## [2.1.0](https://github.com/conplementAG/cops-hq/compare/v2.0.2...v2.1.0) (2022-11-22)


### Features

* **executor:** direct os/exec command support for complex cases ([95013a1](https://github.com/conplementAG/cops-hq/commit/95013a1923bcf5f27599710169dc78da074f697f))

## [2.0.2](https://github.com/conplementAG/cops-hq/compare/v2.0.1...v2.0.2) (2022-11-17)


### Bug Fixes

* **executor:** prevent escaping for quotations which are parts of the arguments ([80be3ed](https://github.com/conplementAG/cops-hq/commit/80be3eda20f6c622559f628d6d74beea6410545c))
* **terraform-recipe:** remove quotations which were anyways always removed before ([dc49955](https://github.com/conplementAG/cops-hq/commit/dc49955337a5ecd994dd69afa8d60006cfdb028b))

## [2.0.1](https://github.com/conplementAG/cops-hq/compare/v2.0.0...v2.0.1) (2022-10-25)


### Bug Fixes

* correct v2 package versioning ([e355a7c](https://github.com/conplementAG/cops-hq/commit/e355a7c4be56c85704182928c6218c839425f9d2))

## [2.0.0](https://github.com/conplementAG/cops-hq/compare/v1.0.0...v2.0.0) (2022-10-24)


### ⚠ BREAKING CHANGES

* terraform - auto approve parameter in deploy and destroy flows

### Features

* configurable RequireInfrastructureEncryption setting for terraform state storage ([35e7759](https://github.com/conplementAG/cops-hq/commit/35e7759ef9102c2154d37128abe62eda1f044c03))
* terraform - auto approve parameter in deploy and destroy flows ([d745cbe](https://github.com/conplementAG/cops-hq/commit/d745cbe0ad3d189be640d50dd90a1fabdc4a2e29))

## [1.0.0](https://github.com/conplementAG/cops-hq/compare/v0.12.0...v1.0.0) (2022-09-20)


### ⚠ BREAKING CHANGES

* **cli:** drop shorthand flag "s" from global cli flags

### Features

* **cli:** drop shorthand flag "s" from global cli flags ([6fbf977](https://github.com/conplementAG/cops-hq/commit/6fbf977281ff2c071638fb290b279974288ba4cd))

## [0.12.0](https://github.com/conplementAG/cops-hq/compare/v0.11.1...v0.12.0) (2022-09-12)


### Features

* **configuration:** make decrypted config available ([173af36](https://github.com/conplementAG/cops-hq/commit/173af363f80dcb2a3a8761807e189be91a87cd11))

## [0.11.1](https://github.com/conplementAG/cops-hq/compare/v0.11.0...v0.11.1) (2022-09-02)


### Bug Fixes

* **check-dependencies:** downgrade min. kubectl version to v1.23.9 ([4844daf](https://github.com/conplementAG/cops-hq/commit/4844daf556bee022535e6699e8150d453db883a5))
* undo delete .idea\misc.xml file ([15cdabb](https://github.com/conplementAG/cops-hq/commit/15cdabb9069db9896d2785b54e8e2ad3bfe44347))

## [0.11.0](https://github.com/conplementAG/cops-hq/compare/v0.10.0...v0.11.0) (2022-09-01)


### Features

* Dockerfile update with copsctl 0.8.2 ([b1a5596](https://github.com/conplementAG/cops-hq/commit/b1a55967c712ed22ad2a49e48f72c245a9d6b4b5))
* tooling upgrade ([fae3351](https://github.com/conplementAG/cops-hq/commit/fae3351a10d61db26d1563038df582280997ab18))


### Bug Fixes

* **terraform-recipe:** adapt IP firewall rule handling backend storage ([efeaef5](https://github.com/conplementAG/cops-hq/commit/efeaef5f7e3d4a7d5668612dd4091800db897256))

## [0.10.0](https://github.com/conplementAG/cops-hq/compare/v0.9.1...v0.10.0) (2022-08-19)


### Features

* **terraform-recipe:** add support to define IP firewall rules for backend storage ([0102fb8](https://github.com/conplementAG/cops-hq/commit/0102fb87914c4da8195fab7265b5492044d30963))

## [0.9.1](https://github.com/conplementAG/cops-hq/compare/v0.9.0...v0.9.1) (2022-08-08)


### Bug Fixes

* **terraform-recipe:** renaming optional tags ([7e11d6d](https://github.com/conplementAG/cops-hq/commit/7e11d6d20d05403a35fc4ff6ef291dd6ddd73820))

## [0.9.0](https://github.com/conplementAG/cops-hq/compare/v0.8.0...v0.9.0) (2022-07-18)


### Features

* **terraform-recipe:** resource group tagging ([16e1a0d](https://github.com/conplementAG/cops-hq/commit/16e1a0dc85cec683cfc02a1129eb0fdf68796db6))

## [0.8.0](https://github.com/conplementAG/cops-hq/compare/v0.7.0...v0.8.0) (2022-07-13)


### Features

* cluster info extensions for navigating config sub-objects ([a98e307](https://github.com/conplementAG/cops-hq/commit/a98e30755488f53f70d1a27a2ac0b08f3f347111))

## [0.7.0](https://github.com/conplementAG/cops-hq/compare/v0.6.0...v0.7.0) (2022-07-12)


### Features

* **cli:** default command and global init functionality ([ae9b4d9](https://github.com/conplementAG/cops-hq/commit/ae9b4d972bf5679118ebc6da93ee0ebed3776477))
* **hq:** new with custom options, possibility to disable logging to file ([dd0d31c](https://github.com/conplementAG/cops-hq/commit/dd0d31cd6990e0084473aa5152372344f761d12b))
* private endpoint resource type ([90987cd](https://github.com/conplementAG/cops-hq/commit/90987cd5b6ee62075a88cc96217aeba47d02caa2))

## [0.6.0](https://github.com/conplementAG/cops-hq/compare/v0.5.0...v0.6.0) (2022-06-30)


### Features

* helm recipe ([f837994](https://github.com/conplementAG/cops-hq/commit/f837994ab6cfd6f8e6117439e607a0e2f9e01dba))


### Bug Fixes

* adapt terraform/helm recipe docu with variable autopopulate example ([ecca07c](https://github.com/conplementAG/cops-hq/commit/ecca07c43ae3fe538f2482a6565e41e6baf699b4))
* add helm recipe docu ([d9b241b](https://github.com/conplementAG/cops-hq/commit/d9b241b2839c924e0c2a737333429bd6fe91f4d6))
* terraform recipe unit test ([0975779](https://github.com/conplementAG/cops-hq/commit/0975779a78053f1c173b3812c8212607c47e3e51))

## [0.5.0](https://github.com/conplementAG/cops-hq/compare/v0.4.0...v0.5.0) (2022-06-14)


### Features

* plan analyzer ([230c3bb](https://github.com/conplementAG/cops-hq/commit/230c3bbdc61da55d369cf41052e7b08d938bc5e9))


### Bug Fixes

* **copsctl:** query to prompt connect with less noise and no chance to fail ([6a74d5a](https://github.com/conplementAG/cops-hq/commit/6a74d5a92f2f168237b9e7d84901dd735c2f6824))

## [0.4.0](https://github.com/conplementAG/cops-hq/compare/v0.3.0...v0.4.0) (2022-06-13)


### Features

* copsctl recipe ([4864b1e](https://github.com/conplementAG/cops-hq/commit/4864b1ee765a8747b925f09f3c7b5b353a3bacc0))

## [0.3.0](https://github.com/conplementAG/cops-hq/compare/v0.2.0...v0.3.0) (2022-06-01)


### Features

* terraform files now saved to separate directory ([de5b09e](https://github.com/conplementAG/cops-hq/commit/de5b09e2cdd637ec47cf33bba5869a4f5ada35f4))

## [0.2.0](https://github.com/conplementAG/cops-hq/compare/v0.1.0...v0.2.0) (2022-06-01)


### Features

* add github action cibuild ([ccdefd2](https://github.com/conplementAG/cops-hq/commit/ccdefd2b9a50d39d4bd5f50dd50af0dcca021858))
* LoadConfigFile override, AskUserToConfirmWithKeyword ([fe7864f](https://github.com/conplementAG/cops-hq/commit/fe7864f7522348ab1a11a37722e41d16f7a8b335))


### Bug Fixes

* add fileending for workflow cibuild.yml ([a01469c](https://github.com/conplementAG/cops-hq/commit/a01469c1c57460d323bd724d21c3b5b502bcd272))
* Dockerfile & unit tests ([582783a](https://github.com/conplementAG/cops-hq/commit/582783a44ee27fbfa6024519cee5f4c549aa8f48))
* remove linebreaks from azure cli output ([b71ea4d](https://github.com/conplementAG/cops-hq/commit/b71ea4d95638d168a9a3875db57bcc5f65ff471b))
* remove typo ([0b04ced](https://github.com/conplementAG/cops-hq/commit/0b04ced91cebe2d58e3d5195b243f1550c6d231a))
* support missing module in naming service ([9decd03](https://github.com/conplementAG/cops-hq/commit/9decd03c29db36b78c7594418128ca681f296691))

## [0.1.0](https://github.com/conplementAG/cops-hq/compare/v0.0.3...v0.1.0) (2022-05-27)


### Features

* adding major and minor tags during release ([88fbc7e](https://github.com/conplementAG/cops-hq/commit/88fbc7e98acddaf53779162b7a9467b5b3eea1e1))
* trigger releaser on every commit ([0cb84bc](https://github.com/conplementAG/cops-hq/commit/0cb84bce17ed06dac3d39dd0d9144426d213eac6))
