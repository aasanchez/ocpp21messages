# Changelog

This file lists the changes in each release of `ocpp21messages`. The
version numbers follow [Semantic Versioning](https://semver.org/). v1.0.0
is the first release. The module path has no major-version suffix: it
stays `github.com/evcorehq/ocpp21messages`.

Each release groups its changes the [Conventional
Changelog](https://github.com/conventional-changelog/conventional-changelog)
way: breaking changes first, then features, bug fixes, documentation, and
build and CI. Each line links the pull request that made the change.

Every pull request that changes the public API or a validation rule adds a
line to the `Unreleased` section, under the heading that fits. A line names
the message or function, says what changed, cites the OCPP 2.1 Edition 2
section and links the pull request.

## [Unreleased]

### Build System

- Add bats tests of the release scripts (`scripts/*.bats`, from the shared
  template), the `make test-scripts` target and the CI job "Script tests",
  which the required checks now include.
- The Release workflow checks the tag signature against the GPG keys of
  `aasanchez`, not of the repository owner. The `evcorehq` organization has
  no GPG keys, so the v1.1.0 release run failed
  ([#19](https://github.com/evcorehq/ocpp21messages/pull/19)).
- Adopt the testing policy in [docs/testing.md](docs/testing.md). The fuzz,
  race and benchmark suites move from `tests_fuzz/`, `tests_race/` and
  `tests_benchmark/` into the package they test (`fuzz_test.go`,
  `race_test.go`, `bench_test.go`), without build tags, so plain
  `go test ./...` runs every fuzz seed and race test. The race test and the
  benchmark that spanned every package are split into one per message
  (`TestRace_<Message>`, `BenchmarkNew`). The schema conformance tests are
  now functional tests (`schema_conformance_functional_test.go`). CI runs
  every level under `-race`, holds each package to 90% coverage and checks
  the level of each test file. New `make` targets: `check`, `test-unit`,
  `test-functional`, `test-integration`, `test-coverage-html`,
  `lint-levels`. `make test-all` is gone; `make check test` replaces it.
  No API change.
  ([#18](https://github.com/evcorehq/ocpp21messages/pull/18))
- `scripts/annotate-go-diagnostics.sh` also works with bash 3.2, the version of
  macOS. Its tests failed there, so `scripts/release.sh` stopped before the tag.
  ([#21](https://github.com/evcorehq/ocpp21messages/pull/21))

## [1.1.0] - 2026-12-20

This release moves the module to the `evcorehq` GitHub organization. It needs
`ocpp21types` v1.1.0, the first release at its new path. The names and the
behavior of the API do not change, but the API now uses the `ocpp21types` types
from their new path.

### Build System

- The module path is now `github.com/evcorehq/ocpp21messages`. It was
  `github.com/aasanchez/ocpp21messages`. The module now requires
  `github.com/evcorehq/ocpp21types` v1.1.0. To upgrade, replace the old paths
  with the new ones in your imports and run `go get
  github.com/evcorehq/ocpp21messages@v1.1.0`. Versions up to v1.0.0 stay
  available at the old path.
  ([#17](https://github.com/evcorehq/ocpp21messages/pull/17))

## [1.0.0] - 2026-12-19

The first stable release. It holds all 91 messages of OCPP 2.1 Edition 2,
Part 2, section 1, with the errata sheet 2026-09, and the rules that
section 1 states for their fields. Every field uses the types of
`ocpp21types` v1.0.0. Tests check every message against the official JSON
schemas of Part 3, and fuzz, race and benchmark suites cover every
constructor.

### Features

- Messages Authorize, BootNotification, ClearCache, DataTransfer,
  GetLocalListVersion, Heartbeat, SendLocalList and StatusNotification
  (Part 2, Messages, sections 1.3, 1.5, 1.10, 1.20, 1.32, 1.40, 1.72 and
  1.83): one package each, with `NewRequest` and `NewResponse`, and the
  rules of their fields
  ([#3](https://github.com/evcorehq/ocpp21messages/pull/3)).
- Messages ClearVariableMonitoring, CustomerInformation, GetBaseReport,
  GetLog, GetMonitoringReport, GetReport, GetVariables,
  LogStatusNotification, NotifyCustomerInformation, NotifyEvent,
  NotifyMonitoringReport, NotifyReport, Reset, SetMonitoringBase,
  SetMonitoringLevel, SetNetworkProfile, SetVariableMonitoring and
  SetVariables (Part 2, Messages): the provisioning, device model,
  monitoring, log and customer information messages
  ([#4](https://github.com/evcorehq/ocpp21messages/pull/4)).
- Messages CertificateSigned, DeleteCertificate, Get15118EVCertificate,
  GetCertificateChainStatus, GetCertificateStatus,
  GetInstalledCertificateIds, InstallCertificate, SecurityEventNotification
  and SignCertificate (Part 2, Messages, sections 1.7, 1.21, 1.23, 1.25,
  1.26, 1.31, 1.41, 1.71 and 1.82): the certificate and security event
  messages ([#5](https://github.com/evcorehq/ocpp21messages/pull/5)).
- Messages CancelReservation, ChangeAvailability, GetTransactionStatus,
  MeterValues, RequestStartTransaction, RequestStopTransaction,
  ReservationStatusUpdate, ReserveNow, TransactionEvent, TriggerMessage and
  UnlockConnector (Part 2, Messages, sections 1.6, 1.8, 1.38, 1.43, 1.66,
  1.67, 1.68, 1.69, 1.84, 1.85 and 1.86): the transaction, metering, remote
  control, availability and reservation messages
  ([#6](https://github.com/evcorehq/ocpp21messages/pull/6)).
- Messages ChangeTransactionTariff, ClearTariffs, CostUpdated, GetTariffs,
  NotifySettlement, NotifyWebPaymentStarted, SetDefaultTariff and
  VatNumberValidation (Part 2, Messages, sections 1.9, 1.15, 1.18, 1.37,
  1.57, 1.58, 1.74 and 1.91): the tariff, cost, settlement and payment
  messages ([#7](https://github.com/evcorehq/ocpp21messages/pull/7)).
- Messages ClearChargingProfile, ClearedChargingLimit,
  GetChargingProfiles, GetCompositeSchedule, NotifyAllowedEnergyTransfer,
  NotifyChargingLimit, NotifyEVChargingNeeds, NotifyEVChargingSchedule,
  NotifyPriorityCharging, PullDynamicScheduleUpdate, ReportChargingProfiles,
  SetChargingProfile, UpdateDynamicSchedule and UsePriorityCharging (Part 2,
  Messages, sections 1.11, 1.14, 1.27, 1.28, 1.44, 1.45, 1.50, 1.51, 1.55,
  1.62, 1.63, 1.73, 1.88 and 1.90): the smart charging, charging limit, EV
  charging needs and dynamic schedule messages
  ([#8](https://github.com/evcorehq/ocpp21messages/pull/8)).
- Messages ClearDisplayMessage, FirmwareStatusNotification,
  GetDisplayMessages, NotifyDisplayMessages, PublishFirmware,
  PublishFirmwareStatusNotification, SetDisplayMessage, UnpublishFirmware
  and UpdateFirmware (Part 2, Messages, sections 1.13, 1.22, 1.30, 1.49,
  1.60, 1.61, 1.76, 1.87 and 1.89): the firmware update, firmware
  publication and display message messages
  ([#9](https://github.com/evcorehq/ocpp21messages/pull/9)).
- Messages AdjustPeriodicEventStream, AFRRSignal, BatterySwap,
  ClearDERControl, ClosePeriodicEventStream, GetDERControl,
  GetPeriodicEventStream, NotifyDERAlarm, NotifyDERStartStop,
  NotifyPeriodicEventStream, OpenPeriodicEventStream, ReportDERControl,
  RequestBatterySwap and SetDERControl (Part 2, Messages, sections 1.1, 1.2,
  1.4, 1.12, 1.17, 1.29, 1.35, 1.47, 1.48, 1.54, 1.59, 1.64, 1.65 and 1.75):
  the DER control, aFRR, battery swap and periodic event stream messages
  ([#10](https://github.com/evcorehq/ocpp21messages/pull/10)).

### Tests

- Schema conformance tests check every message against the 181 official
  JSON schemas of Part 3 (2025-01-23), copied into `testdata/schemas/`: the
  messages, the field names, the Go type of each field, optional fields as
  pointers, and the cardinality and bounds that each field godoc states.
  They found no difference
  ([#11](https://github.com/evcorehq/ocpp21messages/pull/11)).
- Fuzz, race and benchmark suites for every message: 129 fuzzers of the
  integer ranges, list sizes and enumeration fields, a race test and a
  benchmark of each Request and Response, built from the samples of
  `internal/testutil/sample`
  ([#12](https://github.com/evcorehq/ocpp21messages/pull/12)).

[Unreleased]: https://github.com/evcorehq/ocpp21messages/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/evcorehq/ocpp21messages/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/evcorehq/ocpp21messages/releases/tag/v1.0.0
