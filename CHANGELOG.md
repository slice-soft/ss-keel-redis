# Changelog

## [1.6.1](https://github.com/slice-soft/ss-keel-redis/compare/v1.6.0...v1.6.1) (2026-12-05)


### Bug Fixes

* **deps:** require ss-keel-core v0.17.0 ([#30](https://github.com/slice-soft/ss-keel-redis/issues/30)) ([a86d169](https://github.com/slice-soft/ss-keel-redis/commit/a86d169f066d4e2c615cd9b6923a545c63ae12df))

## [1.6.0](https://github.com/slice-soft/ss-keel-redis/compare/v1.5.0...v1.6.0) (2026-11-30)


### Features

* require Go 1.26 ([#28](https://github.com/slice-soft/ss-keel-redis/issues/28)) ([dd0eae1](https://github.com/slice-soft/ss-keel-redis/commit/dd0eae176c51f2559f8418a69fb2789896d4eed8))

## [1.5.0](https://github.com/slice-soft/ss-keel-redis/compare/v1.4.1...v1.5.0) (2026-11-30)


### Features

* mask the password in the connection log, pool from properties ([#26](https://github.com/slice-soft/ss-keel-redis/issues/26)) ([3f7a597](https://github.com/slice-soft/ss-keel-redis/commit/3f7a59702ddfedad10ced0edd504d7bc2446c4b7))


### Bug Fixes

* mask the password in the connection log, pool from properties ([3f7a597](https://github.com/slice-soft/ss-keel-redis/commit/3f7a59702ddfedad10ced0edd504d7bc2446c4b7))

## [1.4.1](https://github.com/slice-soft/ss-keel-redis/compare/v1.4.0...v1.4.1) (2026-11-29)


### Bug Fixes

* **deps:** require Go 1.25.0 ([#24](https://github.com/slice-soft/ss-keel-redis/issues/24)) ([762e4f7](https://github.com/slice-soft/ss-keel-redis/commit/762e4f73bc76c922644551f4691170657669f735))

## [1.4.0](https://github.com/slice-soft/ss-keel-redis/compare/v1.3.3...v1.4.0) (2026-11-28)


### Features

* OpenTelemetry span per command ([#22](https://github.com/slice-soft/ss-keel-redis/issues/22)) ([4caba99](https://github.com/slice-soft/ss-keel-redis/commit/4caba997ac6748339155e8783a6bd60009410cca))

## [1.3.3](https://github.com/slice-soft/ss-keel-redis/compare/v1.3.2...v1.3.3) (2026-05-08)


### Bug Fixes

* update logger type in setupRedis function for proper logging support ([#19](https://github.com/slice-soft/ss-keel-redis/issues/19)) ([c0d5be3](https://github.com/slice-soft/ss-keel-redis/commit/c0d5be3174131cd2174d9036e159dd002b8559b5))

## [1.3.2](https://github.com/slice-soft/ss-keel-redis/compare/v1.3.1...v1.3.2) (2026-04-22)


### Bug Fixes

* update Go version to 1.25.7 in go.mod ([#16](https://github.com/slice-soft/ss-keel-redis/issues/16)) ([9fe60c7](https://github.com/slice-soft/ss-keel-redis/commit/9fe60c711b6db51f7998d3c70386f34718621706))

## [1.3.1](https://github.com/slice-soft/ss-keel-redis/compare/v1.3.0...v1.3.1) (2026-04-22)


### Bug Fixes

* update keel-addon.json structure and ensure proper formatting for Redis configuration ([#14](https://github.com/slice-soft/ss-keel-redis/issues/14)) ([ab86f3e](https://github.com/slice-soft/ss-keel-redis/commit/ab86f3efe85fe28072c0ab70c3224ef280d32e4f))

## [1.3.0](https://github.com/slice-soft/ss-keel-redis/compare/v1.2.1...v1.3.0) (2026-03-25)


### Features

* update Redis client configuration to include optional redis.url property ([#12](https://github.com/slice-soft/ss-keel-redis/issues/12)) ([7ae5746](https://github.com/slice-soft/ss-keel-redis/commit/7ae5746d346150388b184e668b619cbfef89c475))

## [1.2.1](https://github.com/slice-soft/ss-keel-redis/compare/v1.2.0...v1.2.1) (2026-03-25)


### Bug Fixes

* Update ss-keel-core dependency to v0.10.0 in go.mod and go.sum ([#10](https://github.com/slice-soft/ss-keel-redis/issues/10)) ([d869b45](https://github.com/slice-soft/ss-keel-redis/commit/d869b45f69059fbc8372bfe5069f028aca082aa1))

## [1.2.0](https://github.com/slice-soft/ss-keel-redis/compare/v1.1.2...v1.2.0) (2026-03-25)


### Features

* implement Redis client as a debuggable addon with event tracking ([#8](https://github.com/slice-soft/ss-keel-redis/issues/8)) ([63465fe](https://github.com/slice-soft/ss-keel-redis/commit/63465fe1e7366cb76609a227dc489e81f875877b))

## [1.1.2](https://github.com/slice-soft/ss-keel-redis/compare/v1.1.1...v1.1.2) (2026-03-21)


### Bug Fixes

* update project description in README to clarify ss-keel-redis functionality ([#6](https://github.com/slice-soft/ss-keel-redis/issues/6)) ([3ab0f66](https://github.com/slice-soft/ss-keel-redis/commit/3ab0f66def949b9ac4202585339f811efaa92323))

## [1.1.1](https://github.com/slice-soft/ss-keel-redis/compare/v1.1.0...v1.1.1) (2026-03-20)


### Bug Fixes

* update GitHub link in README to point to ss-keel-redis repository ([#4](https://github.com/slice-soft/ss-keel-redis/issues/4)) ([64be970](https://github.com/slice-soft/ss-keel-redis/commit/64be97055f081c0aa60eaea03f1f899e79c6e2cf))

## [1.1.0](https://github.com/slice-soft/ss-keel-redis/compare/v1.0.0...v1.1.0) (2026-03-20)


### Features

* Implement Redis addon for ss-keel-redis with caching and health check support ([#1](https://github.com/slice-soft/ss-keel-redis/issues/1)) ([476eecb](https://github.com/slice-soft/ss-keel-redis/commit/476eecb85e1c25ba0159102476a967cba74bd7cc))

## 1.0.0 (2026-03-20)


### Features

* Implement Redis addon for ss-keel-redis with caching and health check support ([#1](https://github.com/slice-soft/ss-keel-redis/issues/1)) ([476eecb](https://github.com/slice-soft/ss-keel-redis/commit/476eecb85e1c25ba0159102476a967cba74bd7cc))
