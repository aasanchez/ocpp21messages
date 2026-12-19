# ocpp21messages

[![CI](https://github.com/aasanchez/ocpp21messages/actions/workflows/ci.yml/badge.svg)](https://github.com/aasanchez/ocpp21messages/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/aasanchez/ocpp21messages.svg)](https://pkg.go.dev/github.com/aasanchez/ocpp21messages)
[![Go Report Card](https://goreportcard.com/badge/github.com/aasanchez/ocpp21messages)](https://goreportcard.com/report/github.com/aasanchez/ocpp21messages)
[![codecov](https://codecov.io/gh/aasanchez/ocpp21messages/branch/main/graph/badge.svg)](https://codecov.io/gh/aasanchez/ocpp21messages)
[![Go version](https://img.shields.io/github/go-mod/go-version/aasanchez/ocpp21messages?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Strictly validated Go types for the messages of the **Open Charge Point
Protocol (OCPP) 2.1** specification, Edition 2, Part 2, section 1
Messages, with the errata sheet 2026-09. Every field uses the types of
[`ocpp21types`](https://github.com/aasanchez/ocpp21types).

> **Status:** In development, with no release yet. 8 of the 91 messages are
> done. [Spec Coverage](#spec-coverage) lists the 91 messages, the pull
> request that adds each group and its status.

## Overview

`ocpp21messages` holds the 91 messages of OCPP 2.1 Part 2, section 1: one
package for each message, with its Request and its Response, and the rules
that section 1 states for their fields. It holds nothing else.

Each library of this project follows one part of the spec. A rule belongs
only to the library of the part that states it:

| Library | Part of the spec |
|---|---|
| [`ocpp21types`](https://github.com/aasanchez/ocpp21types) | OCPP 2.1 Part 2: datatypes, enumerations and primitive datatypes |
| [`ocpp21messages`](https://github.com/aasanchez/ocpp21messages) | OCPP 2.1 Part 2: messages and the rules of their fields |
| OCPP-J 2.1 library (not yet started) | OCPP 2.1 Part 4: JSON encoding, schemas and `CALLERROR` |
| [`ocpp201types`](https://github.com/aasanchez/ocpp201types) | OCPP 2.0.1 |
| [`ocpp16types`](https://github.com/aasanchez/ocpp16types), [`ocpp16messages`](https://github.com/aasanchez/ocpp16messages), [`ocpp16j`](https://github.com/aasanchez/ocpp16j) | OCPP 1.6 |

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
go get github.com/aasanchez/ocpp21messages
```

## Versioning

The exported API will follow [Semantic Versioning](https://semver.org/).
v1.0.0 will be the first stable release. The module path has no
major-version suffix: it stays `github.com/aasanchez/ocpp21messages`.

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
    "github.com/aasanchez/ocpp21messages/authorize"
    types "github.com/aasanchez/ocpp21types"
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
| AdjustPeriodicEventStream | 1.1 | `adjustperiodiceventstream` | DER, battery swap and streams | Planned |
| AFRRSignal | 1.2 | `afrrsignal` | DER, battery swap and streams | Planned |
| Authorize | 1.3 | `authorize` | Core | Done |
| BatterySwap | 1.4 | `batteryswap` | DER, battery swap and streams | Planned |
| BootNotification | 1.5 | `bootnotification` | Core | Done |
| CancelReservation | 1.6 | `cancelreservation` | Transactions | Planned |
| CertificateSigned | 1.7 | `certificatesigned` | Security | Planned |
| ChangeAvailability | 1.8 | `changeavailability` | Transactions | Planned |
| ChangeTransactionTariff | 1.9 | `changetransactiontariff` | Tariff and cost | Planned |
| ClearCache | 1.10 | `clearcache` | Core | Done |
| ClearChargingProfile | 1.11 | `clearchargingprofile` | Smart charging | Planned |
| ClearDERControl | 1.12 | `cleardercontrol` | DER, battery swap and streams | Planned |
| ClearDisplayMessage | 1.13 | `cleardisplaymessage` | Firmware and display | Planned |
| ClearedChargingLimit | 1.14 | `clearedcharginglimit` | Smart charging | Planned |
| ClearTariffs | 1.15 | `cleartariffs` | Tariff and cost | Planned |
| ClearVariableMonitoring | 1.16 | `clearvariablemonitoring` | Provisioning | Planned |
| ClosePeriodicEventStream | 1.17 | `closeperiodiceventstream` | DER, battery swap and streams | Planned |
| CostUpdated | 1.18 | `costupdated` | Tariff and cost | Planned |
| CustomerInformation | 1.19 | `customerinformation` | Provisioning | Planned |
| DataTransfer | 1.20 | `datatransfer` | Core | Done |
| DeleteCertificate | 1.21 | `deletecertificate` | Security | Planned |
| FirmwareStatusNotification | 1.22 | `firmwarestatusnotification` | Firmware and display | Planned |
| Get15118EVCertificate | 1.23 | `get15118evcertificate` | Security | Planned |
| GetBaseReport | 1.24 | `getbasereport` | Provisioning | Planned |
| GetCertificateChainStatus | 1.25 | `getcertificatechainstatus` | Security | Planned |
| GetCertificateStatus | 1.26 | `getcertificatestatus` | Security | Planned |
| GetChargingProfiles | 1.27 | `getchargingprofiles` | Smart charging | Planned |
| GetCompositeSchedule | 1.28 | `getcompositeschedule` | Smart charging | Planned |
| GetDERControl | 1.29 | `getdercontrol` | DER, battery swap and streams | Planned |
| GetDisplayMessages | 1.30 | `getdisplaymessages` | Firmware and display | Planned |
| GetInstalledCertificateIds | 1.31 | `getinstalledcertificateids` | Security | Planned |
| GetLocalListVersion | 1.32 | `getlocallistversion` | Core | Done |
| GetLog | 1.33 | `getlog` | Provisioning | Planned |
| GetMonitoringReport | 1.34 | `getmonitoringreport` | Provisioning | Planned |
| GetPeriodicEventStream | 1.35 | `getperiodiceventstream` | DER, battery swap and streams | Planned |
| GetReport | 1.36 | `getreport` | Provisioning | Planned |
| GetTariffs | 1.37 | `gettariffs` | Tariff and cost | Planned |
| GetTransactionStatus | 1.38 | `gettransactionstatus` | Transactions | Planned |
| GetVariables | 1.39 | `getvariables` | Provisioning | Planned |
| Heartbeat | 1.40 | `heartbeat` | Core | Done |
| InstallCertificate | 1.41 | `installcertificate` | Security | Planned |
| LogStatusNotification | 1.42 | `logstatusnotification` | Provisioning | Planned |
| MeterValues | 1.43 | `metervalues` | Transactions | Planned |
| NotifyAllowedEnergyTransfer | 1.44 | `notifyallowedenergytransfer` | Smart charging | Planned |
| NotifyChargingLimit | 1.45 | `notifycharginglimit` | Smart charging | Planned |
| NotifyCustomerInformation | 1.46 | `notifycustomerinformation` | Provisioning | Planned |
| NotifyDERAlarm | 1.47 | `notifyderalarm` | DER, battery swap and streams | Planned |
| NotifyDERStartStop | 1.48 | `notifyderstartstop` | DER, battery swap and streams | Planned |
| NotifyDisplayMessages | 1.49 | `notifydisplaymessages` | Firmware and display | Planned |
| NotifyEVChargingNeeds | 1.50 | `notifyevchargingneeds` | Smart charging | Planned |
| NotifyEVChargingSchedule | 1.51 | `notifyevchargingschedule` | Smart charging | Planned |
| NotifyEvent | 1.52 | `notifyevent` | Provisioning | Planned |
| NotifyMonitoringReport | 1.53 | `notifymonitoringreport` | Provisioning | Planned |
| NotifyPeriodicEventStream | 1.54 | `notifyperiodiceventstream` | DER, battery swap and streams | Planned |
| NotifyPriorityCharging | 1.55 | `notifyprioritycharging` | Smart charging | Planned |
| NotifyReport | 1.56 | `notifyreport` | Provisioning | Planned |
| NotifySettlement | 1.57 | `notifysettlement` | Tariff and cost | Planned |
| NotifyWebPaymentStarted | 1.58 | `notifywebpaymentstarted` | Tariff and cost | Planned |
| OpenPeriodicEventStream | 1.59 | `openperiodiceventstream` | DER, battery swap and streams | Planned |
| PublishFirmware | 1.60 | `publishfirmware` | Firmware and display | Planned |
| PublishFirmwareStatusNotification | 1.61 | `publishfirmwarestatusnotification` | Firmware and display | Planned |
| PullDynamicScheduleUpdate | 1.62 | `pulldynamicscheduleupdate` | Smart charging | Planned |
| ReportChargingProfiles | 1.63 | `reportchargingprofiles` | Smart charging | Planned |
| ReportDERControl | 1.64 | `reportdercontrol` | DER, battery swap and streams | Planned |
| RequestBatterySwap | 1.65 | `requestbatteryswap` | DER, battery swap and streams | Planned |
| RequestStartTransaction | 1.66 | `requeststarttransaction` | Transactions | Planned |
| RequestStopTransaction | 1.67 | `requeststoptransaction` | Transactions | Planned |
| ReservationStatusUpdate | 1.68 | `reservationstatusupdate` | Transactions | Planned |
| ReserveNow | 1.69 | `reservenow` | Transactions | Planned |
| Reset | 1.70 | `reset` | Provisioning | Planned |
| SecurityEventNotification | 1.71 | `securityeventnotification` | Security | Planned |
| SendLocalList | 1.72 | `sendlocallist` | Core | Done |
| SetChargingProfile | 1.73 | `setchargingprofile` | Smart charging | Planned |
| SetDefaultTariff | 1.74 | `setdefaulttariff` | Tariff and cost | Planned |
| SetDERControl | 1.75 | `setdercontrol` | DER, battery swap and streams | Planned |
| SetDisplayMessage | 1.76 | `setdisplaymessage` | Firmware and display | Planned |
| SetMonitoringBase | 1.77 | `setmonitoringbase` | Provisioning | Planned |
| SetMonitoringLevel | 1.78 | `setmonitoringlevel` | Provisioning | Planned |
| SetNetworkProfile | 1.79 | `setnetworkprofile` | Provisioning | Planned |
| SetVariableMonitoring | 1.80 | `setvariablemonitoring` | Provisioning | Planned |
| SetVariables | 1.81 | `setvariables` | Provisioning | Planned |
| SignCertificate | 1.82 | `signcertificate` | Security | Planned |
| StatusNotification | 1.83 | `statusnotification` | Core | Done |
| TransactionEvent | 1.84 | `transactionevent` | Transactions | Planned |
| TriggerMessage | 1.85 | `triggermessage` | Transactions | Planned |
| UnlockConnector | 1.86 | `unlockconnector` | Transactions | Planned |
| UnpublishFirmware | 1.87 | `unpublishfirmware` | Firmware and display | Planned |
| UpdateDynamicSchedule | 1.88 | `updatedynamicschedule` | Smart charging | Planned |
| UpdateFirmware | 1.89 | `updatefirmware` | Firmware and display | Planned |
| UsePriorityCharging | 1.90 | `useprioritycharging` | Smart charging | Planned |
| VatNumberValidation | 1.91 | `vatnumbervalidation` | Tariff and cost | Planned |

## Development

### Commands

The `Makefile` is the same in every library of this project.
[AGENTS.md](AGENTS.md) lists the tools that each target needs.

```bash
make test           # Unit tests with coverage, in reports/coverage.out
make test-coverage  # HTML coverage report, in reports/coverage.html
make test-example   # Example tests (the godoc examples)
make test-race      # All tests with the race detector
make test-fuzz      # Each fuzzer in ./tests_fuzz for FUZZTIME (default 5s)
make test-bench     # Benchmarks in ./tests_benchmark, in reports/bench.txt
make test-all       # lint, test, test-example, test-fuzz, test-bench, test-race
make lint           # golangci-lint and go vet, also with GOARCH=386
make lint-md        # markdownlint on every Markdown file
make format         # gci, gofumpt, golines and gofmt
make api-diff       # Exported API changes compared with origin/main
make release-check  # Exported API changes since the latest release
make pkgsite        # Local documentation server on port 8080
```

### Test suites

`go test ./...` runs the unit tests and the example tests. The opt-in
suites need a build tag, so a plain `go test ./...` leaves them out:

- Fuzz tests: `./tests_fuzz`, build tag `fuzz` (`make test-fuzz`).
- Benchmarks: `./tests_benchmark`, build tag `bench` (`make test-bench`).
- Race tests: `./tests_race`, build tag `race`. `make test-race` runs them
  and every other test with the race detector.

CI runs the race detector on every pull request and compiles the fuzz and
benchmark suites. The Weekly workflow runs all of them.

### CI

GitHub Actions runs these workflows. They are the same as in `ocpp21types`,
except for the module name and the race build tag.

| Workflow | When it runs |
|---|---|
| CI | Every pull request to `main` and every push to `main` |
| Dependency Review | Every pull request |
| Weekly Security (`govulncheck`, `go mod verify`) | Every pull request, every push to `main`, Sundays 06:00 UTC |
| Weekly (tests on Linux, macOS and Windows; race, fuzz and benchmarks) | Every push to `main`, Sundays 06:00 UTC, on demand |
| Go Report Card | Every tag |
| Release | Every pushed `v*` tag |

The CI workflow has these jobs:

1. Module hygiene: `go mod verify`, and `go mod tidy` must change nothing.
2. Test, with two Go versions: `oldstable` (the `go.mod` minimum) and
   `stable`. Unit and example tests with coverage; Codecov upload on
   `stable`.
3. Race detector (`make test-race`).
4. `golangci-lint` v2.15.0 with the build tags of the opt-in suites. It runs
   staticcheck.
5. `go vet` with the build tags of the opt-in suites, then again with
   `GOARCH=386`, so the code also compiles where `int` has 32 bits.
6. Docs smoke: the example tests and markdownlint.
7. API diff: compares the exported API with the base commit, using
   `apidiff`. An incompatible change fails the job unless a commit declares
   it breaking (`type!:` or a `BREAKING CHANGE:` footer).
8. Required checks: passes only when every job above passes.

### Project Structure

```text
ocpp21messages/
├── authorize/ … vatnumbervalidation/  # One package per message
│   ├── request.go                     # Request, RequestFields and NewRequest
│   ├── response.go                    # Response, ResponseFields and NewResponse
│   └── doc.go                         # Package documentation
├── internal/check/                    # Error helpers and class checks
├── internal/clone/                    # Copies of pointers and slices
├── tests_fuzz/                        # Fuzz tests (build tag: fuzz)
├── tests_race/                        # Race tests (build tag: race)
├── tests_benchmark/                   # Benchmarks (build tag: bench)
├── .github/workflows/                 # CI configuration
├── scripts/                           # CI and release scripts
├── Makefile                           # Build, test, lint, format targets
├── golangci.yml                       # Linter configuration
├── CHANGELOG.md                       # Changes in each release
├── CONTRIBUTING.md                    # Contribution guidelines
├── CLA.md                             # Contributor License Agreement
└── LICENSE                            # MIT
```

### Editor support (VS Code)

For local development, `.vscode/settings.json` configures `gopls` to include
`-tags=fuzz,race,bench`, so the editor indexes the `./tests_fuzz`,
`./tests_race` and `./tests_benchmark` test packages.

## Documentation

The godoc is the main documentation. Read it on
[pkg.go.dev](https://pkg.go.dev/github.com/aasanchez/ocpp21messages), or run
a local pkgsite server with `make pkgsite` and open
`http://localhost:8080/github.com/aasanchez/ocpp21messages`.

## Security

Report a vulnerability in private, with [GitHub private vulnerability
reporting](https://github.com/aasanchez/ocpp21messages/security). Do not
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

[MIT](LICENSE). Copyright (c) 2026 Alexis Sanchez.
