# ocpp21messages

[![CI](https://github.com/evcorehq/ocpp21messages/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpp21messages/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpp21messages.svg)](https://pkg.go.dev/github.com/evcorehq/ocpp21messages)
[![Go Report Card](https://goreportcard.com/badge/github.com/evcorehq/ocpp21messages)](https://goreportcard.com/report/github.com/evcorehq/ocpp21messages)
[![codecov](https://codecov.io/gh/evcorehq/ocpp21messages/branch/main/graph/badge.svg)](https://codecov.io/gh/evcorehq/ocpp21messages)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpp21messages?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Strictly validated Go types for the messages of the **Open Charge Point
Protocol (OCPP) 2.1** specification, Edition 2, Part 2, section 1
Messages, with the errata sheet 2026-09. Every field uses the types of
[`ocpp21types`](https://github.com/evcorehq/ocpp21types).

> **Status:** Stable - v1.0.0. The module has all 91 messages of Part 2,
> section 1, checked against the official JSON schemas of Part 3.
> [Spec Coverage](#spec-coverage) lists the 91 messages and the pull request
> that adds each group. [CHANGELOG.md](CHANGELOG.md) lists each change.

## Overview

`ocpp21messages` holds the 91 messages of OCPP 2.1 Part 2, section 1: one
package for each message, with its Request and its Response, and the rules
that section 1 states for their fields. It holds nothing else.

Each library of this project follows one part of the spec. A rule belongs
only to the library of the part that states it:

| Library | Part of the spec |
|---|---|
| [`ocpp21types`](https://github.com/evcorehq/ocpp21types) | OCPP 2.1 Part 2: datatypes, enumerations and primitive datatypes |
| [`ocpp21messages`](https://github.com/evcorehq/ocpp21messages) | OCPP 2.1 Part 2: messages and the rules of their fields |
| OCPP-J 2.1 library (not yet started) | OCPP 2.1 Part 4: JSON encoding, schemas and `CALLERROR` |
| [`ocpp201types`](https://github.com/evcorehq/ocpp201types) | OCPP 2.0.1 |
| [`ocpp16types`](https://github.com/evcorehq/ocpp16types), [`ocpp16messages`](https://github.com/evcorehq/ocpp16messages), [`ocpp16j`](https://github.com/evcorehq/ocpp16j) | OCPP 1.6 |

The use cases of Part 2, such as B01.FR.01, describe how a Charging Station
and a CSMS behave. They are not rules of a message field, so this library
does not check them.

The spec source is the repository
[`aasanchez/ocpp.md`](https://github.com/aasanchez/ocpp.md): `OCPP21.md`
and the PDFs and JSON schemas in `spec.d/2.1/`. Where this library and the
spec disagree, the spec wins: open an issue.

The package uses only the Go standard library and `ocpp21types`.

## Requirements

- Go **1.26** or later (the minimum in `go.mod`; CI also tests the latest
  Go release).

## Installation

```bash
go get github.com/evcorehq/ocpp21messages
```

Up to v1.0.0, the module path was `github.com/aasanchez/ocpp21messages`. From
v1.1.0 it is `github.com/evcorehq/ocpp21messages`; the API is the same.

## Versioning

The exported API follows [Semantic Versioning](https://semver.org/).
v1.0.0 is the first stable release. The module path has no
major-version suffix: it stays `github.com/evcorehq/ocpp21messages`.

## Usage

Each message is an immutable value. Build its Request with `NewRequest` and
a `RequestFields` struct, and its Response with `NewResponse` and a
`ResponseFields` struct. The fields hold the validated values of
`ocpp21types`. An optional field is a pointer; nil means that the message
does not have the field. Read each field with its accessor, named as in the
spec.

For example, AuthorizeRequest (section 1.3.1):

```go
import (
    "github.com/evcorehq/ocpp21messages/authorize"
    types "github.com/evcorehq/ocpp21types"
)

idToken, err := types.NewIdentifierString255("04A1B2C3")
if err != nil {
    // The value breaks the rules of identifierString[0..255].
}

tokenType, err := types.NewString20(types.IdTokenEnumStringTypeISO14443)
if err != nil {
    // The value is longer than 20 characters.
}

token, err := types.NewIdTokenType(types.IdTokenTypeFields{
    IdToken: idToken,
    Type:    tokenType,
})
if err != nil {
    // The IdTokenType breaks a rule of section 2.61.
}

request, err := authorize.NewRequest(authorize.RequestFields{
    IdToken: token,
})
if err != nil {
    // A field breaks a rule of section 1.3.
}
fmt.Println(request.IdToken().IdToken())
```

A constructor returns an error only when section 1 gives the message a rule
to check, such as a range (`integer, 0 <= val`) or a list size (0..4), or
when a class field holds a value that its `ocpp21types` constructor did not
build, such as the zero value `types.StatusInfoType{}`. The error is a
`*types.ValidationError` whose `Field` is the path of the field in the
message, such as `idTokenInfo.status`.

## Design Principles

1. **Spec first.** Each rule cites its section of Part 2. Rules that the
   description text only implies are not checked.
2. **Spec names.** Packages, messages, fields and accessors use the spec
   names: `authorize.Request`, `IdToken()`.
3. **One constructor per message.** `NewRequest(RequestFields)` and
   `NewResponse(ResponseFields)`, with typed values only. Raw JSON belongs
   to the OCPP-J library.
4. **Immutability.** Unexported fields, one accessor per field, and copies
   of pointers and slices, so a message is safe to share between
   goroutines.
5. **Report, do not decide.** A constructor reports every broken rule as an
   error. The package never panics, logs or exits.
6. **Custom data.** Every message has the optional `customData` field of
   the JSON schemas, of type `types.CustomDataType`.

## Spec Coverage

The 91 messages of Part 2, section 1. NotifyPeriodicEventStream is a SEND
message: it has no Response. The group names the pull request that adds the
message.

| Message | Section | Package | Group | Status |
|---|---|---|---|---|
| AdjustPeriodicEventStream | 1.1 | `adjustperiodiceventstream` | DER, battery swap and streams | Done |
| AFRRSignal | 1.2 | `afrrsignal` | DER, battery swap and streams | Done |
| Authorize | 1.3 | `authorize` | Core | Done |
| BatterySwap | 1.4 | `batteryswap` | DER, battery swap and streams | Done |
| BootNotification | 1.5 | `bootnotification` | Core | Done |
| CancelReservation | 1.6 | `cancelreservation` | Transactions | Done |
| CertificateSigned | 1.7 | `certificatesigned` | Security | Done |
| ChangeAvailability | 1.8 | `changeavailability` | Transactions | Done |
| ChangeTransactionTariff | 1.9 | `changetransactiontariff` | Tariff and cost | Done |
| ClearCache | 1.10 | `clearcache` | Core | Done |
| ClearChargingProfile | 1.11 | `clearchargingprofile` | Smart charging | Done |
| ClearDERControl | 1.12 | `cleardercontrol` | DER, battery swap and streams | Done |
| ClearDisplayMessage | 1.13 | `cleardisplaymessage` | Firmware and display | Done |
| ClearedChargingLimit | 1.14 | `clearedcharginglimit` | Smart charging | Done |
| ClearTariffs | 1.15 | `cleartariffs` | Tariff and cost | Done |
| ClearVariableMonitoring | 1.16 | `clearvariablemonitoring` | Provisioning | Done |
| ClosePeriodicEventStream | 1.17 | `closeperiodiceventstream` | DER, battery swap and streams | Done |
| CostUpdated | 1.18 | `costupdated` | Tariff and cost | Done |
| CustomerInformation | 1.19 | `customerinformation` | Provisioning | Done |
| DataTransfer | 1.20 | `datatransfer` | Core | Done |
| DeleteCertificate | 1.21 | `deletecertificate` | Security | Done |
| FirmwareStatusNotification | 1.22 | `firmwarestatusnotification` | Firmware and display | Done |
| Get15118EVCertificate | 1.23 | `get15118evcertificate` | Security | Done |
| GetBaseReport | 1.24 | `getbasereport` | Provisioning | Done |
| GetCertificateChainStatus | 1.25 | `getcertificatechainstatus` | Security | Done |
| GetCertificateStatus | 1.26 | `getcertificatestatus` | Security | Done |
| GetChargingProfiles | 1.27 | `getchargingprofiles` | Smart charging | Done |
| GetCompositeSchedule | 1.28 | `getcompositeschedule` | Smart charging | Done |
| GetDERControl | 1.29 | `getdercontrol` | DER, battery swap and streams | Done |
| GetDisplayMessages | 1.30 | `getdisplaymessages` | Firmware and display | Done |
| GetInstalledCertificateIds | 1.31 | `getinstalledcertificateids` | Security | Done |
| GetLocalListVersion | 1.32 | `getlocallistversion` | Core | Done |
| GetLog | 1.33 | `getlog` | Provisioning | Done |
| GetMonitoringReport | 1.34 | `getmonitoringreport` | Provisioning | Done |
| GetPeriodicEventStream | 1.35 | `getperiodiceventstream` | DER, battery swap and streams | Done |
| GetReport | 1.36 | `getreport` | Provisioning | Done |
| GetTariffs | 1.37 | `gettariffs` | Tariff and cost | Done |
| GetTransactionStatus | 1.38 | `gettransactionstatus` | Transactions | Done |
| GetVariables | 1.39 | `getvariables` | Provisioning | Done |
| Heartbeat | 1.40 | `heartbeat` | Core | Done |
| InstallCertificate | 1.41 | `installcertificate` | Security | Done |
| LogStatusNotification | 1.42 | `logstatusnotification` | Provisioning | Done |
| MeterValues | 1.43 | `metervalues` | Transactions | Done |
| NotifyAllowedEnergyTransfer | 1.44 | `notifyallowedenergytransfer` | Smart charging | Done |
| NotifyChargingLimit | 1.45 | `notifycharginglimit` | Smart charging | Done |
| NotifyCustomerInformation | 1.46 | `notifycustomerinformation` | Provisioning | Done |
| NotifyDERAlarm | 1.47 | `notifyderalarm` | DER, battery swap and streams | Done |
| NotifyDERStartStop | 1.48 | `notifyderstartstop` | DER, battery swap and streams | Done |
| NotifyDisplayMessages | 1.49 | `notifydisplaymessages` | Firmware and display | Done |
| NotifyEVChargingNeeds | 1.50 | `notifyevchargingneeds` | Smart charging | Done |
| NotifyEVChargingSchedule | 1.51 | `notifyevchargingschedule` | Smart charging | Done |
| NotifyEvent | 1.52 | `notifyevent` | Provisioning | Done |
| NotifyMonitoringReport | 1.53 | `notifymonitoringreport` | Provisioning | Done |
| NotifyPeriodicEventStream | 1.54 | `notifyperiodiceventstream` | DER, battery swap and streams | Done |
| NotifyPriorityCharging | 1.55 | `notifyprioritycharging` | Smart charging | Done |
| NotifyReport | 1.56 | `notifyreport` | Provisioning | Done |
| NotifySettlement | 1.57 | `notifysettlement` | Tariff and cost | Done |
| NotifyWebPaymentStarted | 1.58 | `notifywebpaymentstarted` | Tariff and cost | Done |
| OpenPeriodicEventStream | 1.59 | `openperiodiceventstream` | DER, battery swap and streams | Done |
| PublishFirmware | 1.60 | `publishfirmware` | Firmware and display | Done |
| PublishFirmwareStatusNotification | 1.61 | `publishfirmwarestatusnotification` | Firmware and display | Done |
| PullDynamicScheduleUpdate | 1.62 | `pulldynamicscheduleupdate` | Smart charging | Done |
| ReportChargingProfiles | 1.63 | `reportchargingprofiles` | Smart charging | Done |
| ReportDERControl | 1.64 | `reportdercontrol` | DER, battery swap and streams | Done |
| RequestBatterySwap | 1.65 | `requestbatteryswap` | DER, battery swap and streams | Done |
| RequestStartTransaction | 1.66 | `requeststarttransaction` | Transactions | Done |
| RequestStopTransaction | 1.67 | `requeststoptransaction` | Transactions | Done |
| ReservationStatusUpdate | 1.68 | `reservationstatusupdate` | Transactions | Done |
| ReserveNow | 1.69 | `reservenow` | Transactions | Done |
| Reset | 1.70 | `reset` | Provisioning | Done |
| SecurityEventNotification | 1.71 | `securityeventnotification` | Security | Done |
| SendLocalList | 1.72 | `sendlocallist` | Core | Done |
| SetChargingProfile | 1.73 | `setchargingprofile` | Smart charging | Done |
| SetDefaultTariff | 1.74 | `setdefaulttariff` | Tariff and cost | Done |
| SetDERControl | 1.75 | `setdercontrol` | DER, battery swap and streams | Done |
| SetDisplayMessage | 1.76 | `setdisplaymessage` | Firmware and display | Done |
| SetMonitoringBase | 1.77 | `setmonitoringbase` | Provisioning | Done |
| SetMonitoringLevel | 1.78 | `setmonitoringlevel` | Provisioning | Done |
| SetNetworkProfile | 1.79 | `setnetworkprofile` | Provisioning | Done |
| SetVariableMonitoring | 1.80 | `setvariablemonitoring` | Provisioning | Done |
| SetVariables | 1.81 | `setvariables` | Provisioning | Done |
| SignCertificate | 1.82 | `signcertificate` | Security | Done |
| StatusNotification | 1.83 | `statusnotification` | Core | Done |
| TransactionEvent | 1.84 | `transactionevent` | Transactions | Done |
| TriggerMessage | 1.85 | `triggermessage` | Transactions | Done |
| UnlockConnector | 1.86 | `unlockconnector` | Transactions | Done |
| UnpublishFirmware | 1.87 | `unpublishfirmware` | Firmware and display | Done |
| UpdateDynamicSchedule | 1.88 | `updatedynamicschedule` | Smart charging | Done |
| UpdateFirmware | 1.89 | `updatefirmware` | Firmware and display | Done |
| UsePriorityCharging | 1.90 | `useprioritycharging` | Smart charging | Done |
| VatNumberValidation | 1.91 | `vatnumbervalidation` | Tariff and cost | Done |

## Development

### Commands

The `Makefile` is the same in every library of this project.
[AGENTS.md](AGENTS.md) lists the tools that each target needs.

```bash
make test               # Coverage run of every level, then the fuzzers
make check              # Lint, unit and functional tests, build: what CI checks
make test-unit          # Unit tests only (*_test.go)
make test-functional    # Functional tests only (*_functional_test.go)
make test-race          # Every level with the race detector
make test-coverage      # Every level under -race, each package held to its floor
make test-coverage-html # HTML coverage report, in reports/coverage.html
make test-example       # Example tests (the godoc examples)
make test-fuzz          # Each fuzz target for FUZZ_TIME (default 5s)
make test-bench         # Benchmarks, in reports/bench.txt
make lint               # golangci-lint, go vet (also GOARCH=386), test levels
make lint-md            # markdownlint on every Markdown file
make format             # gci, gofumpt, golines and gofmt
make api-diff           # Exported API changes compared with origin/main
make release-check      # Exported API changes since the latest release
make pkgsite            # Local documentation server on port 8080
```

### Tests

[docs/testing.md](docs/testing.md) is the testing policy: the test levels,
what a change owes, and how to run each level. The test level of a file
comes from its name and its build constraint:

- Unit tests: `*_test.go`, with `//go:build !functional && !integration`.
  Runnable examples, fuzz targets and benchmarks are unit tests.
- Functional tests: `*_functional_test.go`, with
  `//go:build !unit && !integration`. Here they read source or `testdata`
  files from disk.

Fuzz targets and benchmarks sit beside the code they test. Plain
`go test ./...` runs every level, and each fuzz target over its seeds and
over the crashers saved in `testdata/fuzz/`. `make test-fuzz` fuzzes each
target for `FUZZ_TIME`; `make test-bench` runs the benchmarks.

CI runs every level once under the race detector, holds each package to
90% statement coverage, and checks the level of each test file. The
Weekly workflow fuzzes and benchmarks.

The fuzz targets, the race tests and the benchmarks of a message sit in
its package. They start from `internal/testutil/sample`, which builds a
valid Request and Response of each message with every field set:

- Fuzz targets (`<pkg>/fuzz_test.go`): one for each message part with a
  rule of its own (129), named `Fuzz<Message>Request` or
  `Fuzz<Message>Response`. It fuzzes the integer rules, the number of items
  of each list and the enumeration fields, and checks that the constructor
  fails for exactly the fields that break a rule.
- Race tests (`<pkg>/race_test.go`): `TestRace_<Message>` changes the
  fields of each message part while other goroutines read the message.
- Benchmarks (`<pkg>/bench_test.go`): `BenchmarkNew` measures the
  constructor of each message part, with every field set.

To fuzz one target:

```sh
go test -run='^$' -fuzz='^FuzzAuthorizeRequest$' -fuzztime=10s ./authorize
```

The functional tests are the schema conformance tests
(`schema_conformance_functional_test.go`). They read the 181 official JSON
schemas of OCPP 2.1 from `testdata/schemas` (the 2025-01-23 files, copied
unchanged, the same as in `ocpp21types`) and check that:

- the schemas and the packages hold the same 91 messages: a request and a
  response for 90 of them, and only a request for the SEND message
  NotifyPeriodicEventStream;
- each `RequestFields` and `ResponseFields` struct has one field for each
  property of its schema, with the same name, Go type, cardinality, string
  length and bounds;
- no schema allows properties beyond the ones it lists.

The schemas name Edition 1. The module follows the text of Edition 2. The
tests found no difference between the two for the messages.

### CI

GitHub Actions runs these workflows. They are the same as in `ocpp21types`,
except for the module name.

| Workflow | When it runs |
|---|---|
| CI | Every pull request to `main` and every push to `main` |
| Dependency Review | Every pull request |
| Weekly Security (`govulncheck`, `go mod verify`) | Every pull request, every push to `main`, Sundays 06:00 UTC |
| Weekly (tests on Linux, macOS and Windows; fuzz and benchmarks) | Every push to `main`, Sundays 06:00 UTC, on demand |
| Go Report Card | Every tag |
| Release | Every pushed `v*` tag |

The CI workflow has these jobs:

1. Module hygiene: `go mod verify`, and `go mod tidy` must change nothing.
2. Test, with two Go versions: `oldstable` (the `go.mod` minimum) and `stable`.
   Every test level once under the race detector, each package held to its
   coverage floor (`make test-coverage`); Codecov upload on `stable`.
3. `golangci-lint` v2.15.0. It runs staticcheck.
4. `go vet`, then again with `GOARCH=386`, so the code also compiles where `int`
   has 32 bits. Then the test-levels check (`make lint-levels`).
5. Docs smoke: the example tests and markdownlint.
6. API diff: compares the exported API with the base commit, using `apidiff`. An
   incompatible change fails the job unless a commit declares it breaking
   (`type!:` or a `BREAKING CHANGE:` footer).
7. Required checks: passes only when every job above passes.

### Project Structure

```text
ocpp21messages/
├── authorize/ … vatnumbervalidation/  # One package per message
│   ├── request.go                     # Request, RequestFields and NewRequest
│   ├── response.go                    # Response, ResponseFields and NewResponse
│   └── doc.go                         # Package documentation
├── internal/check/                    # Error helpers and class checks
├── internal/clone/                    # Copies of pointers and slices
├── internal/testutil/                 # Test values; sample/ builds every message
├── testdata/schemas/                  # The 181 official JSON schemas
├── .github/workflows/                 # CI configuration
├── scripts/                           # CI and release scripts
├── Makefile                           # Build, test, lint, format targets
├── golangci.yml                       # Linter configuration
├── CHANGELOG.md                       # Changes in each release
├── CONTRIBUTING.md                    # Contribution guidelines
├── CLA.md                             # Contributor License Agreement
└── LICENSE                            # MIT
```

## Documentation

The godoc is the main documentation. Read it on
[pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages), or run
a local pkgsite server with `make pkgsite` and open
`http://localhost:8080/github.com/evcorehq/ocpp21messages`.

## Security

Report a vulnerability in private, with [GitHub private vulnerability
reporting](https://github.com/evcorehq/ocpp21messages/security). Do not
open a public issue for it.

The package checks every message when it is built, and its messages are
immutable. It never panics, logs or exits: a constructor reports each rule
that the input breaks as an error, and your application decides what to do.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) before you open a pull request.
[AGENTS.md](AGENTS.md) lists the tools, the commands and the rules of the
project, for people and coding agents.

## Changelog

[CHANGELOG.md](CHANGELOG.md) lists the changes in each release, with the
breaking changes and how to upgrade.

## License

[MIT](LICENSE). Copyright (c) 2026 Alexis Sánchez.

Contributions are accepted under the
[Contributor License Agreement](CLA.md).
