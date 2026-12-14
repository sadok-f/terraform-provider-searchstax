## [0.1.20](https://github.com/sadok-f/terraform-provider-searchstax/compare/v0.1.19...v0.1.20) (2026-12-14)


### Bug Fixes

* replace context.Background() with t.Context() in rolling restart tests for improved test context handling ([926393e](https://github.com/sadok-f/terraform-provider-searchstax/commit/926393ef72d69e9e1d845c706d5570feb143fc0f))

## [0.1.19](https://github.com/sadok-f/terraform-provider-searchstax/compare/v0.1.18...v0.1.19) (2026-12-14)


### Bug Fixes

* add wait_timeout parameter to deployment rolling restart for improved health recovery management ([c6ffaf7](https://github.com/sadok-f/terraform-provider-searchstax/commit/c6ffaf73663626a57688866865a44007ebd29bc0))

## [0.1.18](https://github.com/sadok-f/terraform-provider-searchstax/compare/v0.1.17...v0.1.18) (2026-10-12)


### Bug Fixes

* enhance import handling for custom jars and deployment users to avoid unnecessary restarts ([74c831e](https://github.com/sadok-f/terraform-provider-searchstax/commit/74c831eee4e7cbe5e246685a5c5a66c750e836f2))

## [0.1.17](https://github.com/sadok-f/terraform-provider-searchstax/compare/v0.1.16...v0.1.17) (2026-09-30)


### Bug Fixes

* refactor GetAllPlans to improve pagination handling and eliminate stale count issues ([32f5682](https://github.com/sadok-f/terraform-provider-searchstax/commit/32f56823342e34c6a74b6dc699875085c2897bec))

## [0.1.16](https://github.com/sadok-f/terraform-provider-searchstax/compare/v0.1.15...v0.1.16) (2026-09-29)


### Bug Fixes

* improve pagination logic in GetAllPlans to handle total count correctly ([0f676a0](https://github.com/sadok-f/terraform-provider-searchstax/commit/0f676a0bb56bdb3e6be59a79d2af1ca85fc54531))

## [0.1.15](https://github.com/sadok-f/terraform-provider-searchstax/compare/v0.1.14...v0.1.15) (2026-09-25)


### Bug Fixes

* add CIDR validation for cidr_ip attribute in IP filter resource ([1149df5](https://github.com/sadok-f/terraform-provider-searchstax/commit/1149df5cd6a3f204b80efbb6fda017a1e09fccf3))

## [0.1.14](https://github.com/sadok-f/terraform-provider-searchstax/compare/v0.1.13...v0.1.14) (2026-09-10)


### Bug Fixes

* implement retry mechanism for GetCustomJars to handle transient errors ([011a76e](https://github.com/sadok-f/terraform-provider-searchstax/commit/011a76e33298fa16cbf9d73ccca4c55a4eb9ccb0))

## [0.1.13](https://github.com/sadok-f/terraform-provider-searchstax/compare/v0.1.12...v0.1.13) (2026-09-09)


### Bug Fixes

* ensure proper locking mechanism in LockDeploymentMutation function ([8995525](https://github.com/sadok-f/terraform-provider-searchstax/commit/89955252b4cd3c567fa3c4e742bdfd51e8621cde))

## [0.1.12](https://github.com/sadok-f/terraform-provider-searchstax/compare/v0.1.11...v0.1.12) (2026-09-09)


### Bug Fixes

* enhance deployment mutation handling and increase retry attempts for API calls ([284291f](https://github.com/sadok-f/terraform-provider-searchstax/commit/284291f97ebe5e4f54ca5c2902ca662a4ecc5bda))

## [0.1.11](https://github.com/sadok-f/terraform-provider-searchstax/compare/v0.1.10...v0.1.11) (2026-09-08)


### Bug Fixes

* add private VPC resolution in Read method and update import state verification ([90ba5d0](https://github.com/sadok-f/terraform-provider-searchstax/commit/90ba5d0b60688bd193aa6d62300a2727bd4f1204))

## [0.1.10](https://github.com/sadok-f/terraform-provider-searchstax/compare/v0.1.9...v0.1.10) (2026-09-03)


### Bug Fixes

* improve retry logic for custom jar and deployment user deletions ([9c068de](https://github.com/sadok-f/terraform-provider-searchstax/commit/9c068de6e319fd2a5d5ed07322a26a29e318f287))

## [0.1.9](https://github.com/sadok-f/terraform-provider-searchstax/compare/v0.1.8...v0.1.9) (2026-09-02)


### Bug Fixes

* enhance error handling for custom jar uploads and update deployment ID format ([e8e439c](https://github.com/sadok-f/terraform-provider-searchstax/commit/e8e439ce0ae28b982f86d483dadfd33ed057cf7c))

## [0.1.8](https://github.com/sadok-f/terraform-provider-searchstax/compare/v0.1.7...v0.1.8) (2026-09-02)


### Bug Fixes

* update description for triggers in deployment_rolling_restart documentation ([1eb0a34](https://github.com/sadok-f/terraform-provider-searchstax/commit/1eb0a34e9e9f76e0e92f0cd86e7e55cbe98a8705))

## [0.1.7](https://github.com/sadok-f/terraform-provider-searchstax/compare/v0.1.6...v0.1.7) (2026-09-02)


### Bug Fixes

* Add documentation templates for various SearchStax data sources and resources ([63ca9df](https://github.com/sadok-f/terraform-provider-searchstax/commit/63ca9df6a9699f68016f1e6a852378617f25273c))

## [0.1.6](https://github.com/sadok-f/terraform-provider-searchstax/compare/v0.1.5...v0.1.6) (2026-09-02)


### Bug Fixes

* add import instructions for various resources in documentation ([820ff84](https://github.com/sadok-f/terraform-provider-searchstax/commit/820ff846c34718577963b111ec203477d94d8a51))

## [0.1.5](https://github.com/sadok-f/terraform-provider-searchstax/compare/v0.1.4...v0.1.5) (2026-07-31)


### Bug Fixes

* implement update method for custom jar resource and add corresponding test case ([582e3f6](https://github.com/sadok-f/terraform-provider-searchstax/commit/582e3f6f7da012aa57facfc1fdf85703c27aad43))

## [0.1.4](https://github.com/sadok-f/terraform-provider-searchstax/compare/v0.1.3...v0.1.4) (2026-07-24)


### Bug Fixes

* handle empty description in IP filter resource read method ([926fa73](https://github.com/sadok-f/terraform-provider-searchstax/commit/926fa732ec99739895d0564fec9a74073a8f7455))

## [0.1.3](https://github.com/sadok-f/terraform-provider-searchstax/compare/v0.1.2...v0.1.3) (2026-07-24)


### Bug Fixes

* add plan modifier to ID attribute in IP filter resource schema ([fef2324](https://github.com/sadok-f/terraform-provider-searchstax/commit/fef2324fa59806bd3fd4cd735b38e2ac2f0aa4da))

## [0.1.2](https://github.com/sadok-f/terraform-provider-searchstax/compare/v0.1.1...v0.1.2) (2026-07-23)


### Bug Fixes

* handle HTTP 400 for existing CIDR configurations in ipFilterAction ([d62cea9](https://github.com/sadok-f/terraform-provider-searchstax/commit/d62cea9973525a90335029e52b6d7ee6774cf0f8))

## [0.1.1](https://github.com/sadok-f/terraform-provider-searchstax/compare/v0.1.0...v0.1.1) (2026-07-23)


### Bug Fixes

* enhance isTransient function to retry on specific SearchStax 400 errors ([ea4651f](https://github.com/sadok-f/terraform-provider-searchstax/commit/ea4651f7bb12cb2bf70775527a3efdff6be42788))

# 1.0.0 (2026-07-03)


### Bug Fixes

* add semantic release configuration and update .gitignore for node_modules ([81ae034](https://github.com/sadok-f/terraform-provider-searchstax/commit/81ae034c8a9a2c594d37194524089d9cfe7e13c8))
* fixing bugs ([c40d996](https://github.com/sadok-f/terraform-provider-searchstax/commit/c40d996387b7771ee867b6bb168ee85806ee1846))
* refactor API client methods to simplify response handling and improve error management ([85b9510](https://github.com/sadok-f/terraform-provider-searchstax/commit/85b9510fdaf6ba591886034d76c9b6a6bbc45155))
* Simplify IsBasicAuthEnabled method for improved clarity ([b896d05](https://github.com/sadok-f/terraform-provider-searchstax/commit/b896d051e7587747c88531ef3f6d035922d52ee8))
* Standardize attribute formatting across multiple resource schemas ([1f04e4e](https://github.com/sadok-f/terraform-provider-searchstax/commit/1f04e4e69b4be2a9f7ea8f0016e66304e731dab5))
* Update CreateBackupSchedule to return BackupSchedule object and adjust resource handling ([ddb3ecc](https://github.com/sadok-f/terraform-provider-searchstax/commit/ddb3eccd724b888634ec28c375e95c8c3cc1af7b))
* Update README badge ([0f80f1c](https://github.com/sadok-f/terraform-provider-searchstax/commit/0f80f1cdc3c5dd5bd5b018d81cc30f27937129aa))
* update readme, fix linting ([5183bd2](https://github.com/sadok-f/terraform-provider-searchstax/commit/5183bd263ab1297eb645d3876de98ebeaef705c1))


### Features

* Add source_url attribute for custom jar resource and update upload logic ([2f66c05](https://github.com/sadok-f/terraform-provider-searchstax/commit/2f66c052499c7de9f0d0e3ba3bace3076be7a140))
* Enhance client functionality with improved error handling, deployment management, and custom jar uploads ([b3764aa](https://github.com/sadok-f/terraform-provider-searchstax/commit/b3764aa7115dd2c45925f3acdbaffd6a90d26b7b))
* Enhance documentation and API with new attributes and data sources ([10ed841](https://github.com/sadok-f/terraform-provider-searchstax/commit/10ed841688302ec98989fca5695aed9a1ceb1440))
* Revise examples and documentation for SearchStax provider ([ba96f41](https://github.com/sadok-f/terraform-provider-searchstax/commit/ba96f410d7d03b86e496fa76aa9cfd52d65564cd))

## 0.1.0 (Unreleased)

FEATURES:
