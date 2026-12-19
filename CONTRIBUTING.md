# Contributing

Thanks for your interest in improving `ocpp21messages`.

## Quick start

- Install the prerequisites listed in `AGENTS.md`.
- Run formatting and quality checks before opening a PR:
  - `make format`
  - `make lint`
  - `make lint-md` (when you change a Markdown file)
  - `make test`

### Lint configuration

`golangci.yml` is shared with the other libraries of this project: it
enables every linter (`default: all`) and every revive rule. Only the module
names in the `depguard` and `wrapcheck` settings, and the `exhaustruct` type
list, differ. Change a rule in every repository in the same way. Fix a
finding instead of excluding it; add a `//nolint:<linter> // <reason>`
comment only where the spec or the layout of the code needs it, and give the
reason.

## What to include in PRs

### OCPP compliance changes

When changing validation or message fields, include:

- The OCPP 2.1 message name, its section of Part 2, and whether the change
  affects the Request, the Response or both.
- The spec reference (section/page) or a short excerpt.
- A minimal failing test demonstrating the previous behavior.
- Updated tests proving the new behavior (and no regressions).

### Message packages

- One package per message, named after the message in lower case:
  `authorize`, `transactionevent`, `notifyevchargingneeds`.
- `request.go` holds `RequestFields`, `Request` and `NewRequest`;
  `response.go` holds `ResponseFields`, `Response` and `NewResponse`;
  `doc.go` holds the package overview. NotifyPeriodicEventStream is a SEND
  message, so its package has no Response.
- A `*Fields` struct holds the validated values of `ocpp21types`: a string
  type, `Integer`, `Decimal`, `DateTime`, an enumeration or a class. Do not
  add a constructor that takes raw strings or numbers: parsing wire data
  belongs to the OCPP-J library.
- Field names and accessors copy the spec field name with the first letter
  in upper case: `idToken` becomes `IdToken`, `evseId` becomes `EvseId`.
  Do not change `Id` to `ID`. A spec name with an underscore loses it.
- Every message has the optional `CustomData` field of type
  `types.CustomDataType`. Part 2 leaves it out of the field tables, but the
  JSON schemas allow it on every message (Part 2, DataTransfer, section 1).
- A message is immutable: its fields are unexported, an optional field is a
  pointer (nil means absent), and the constructor and the accessors copy
  pointers and slices (`internal/clone`). Nil and empty lists stay
  different.
- A constructor returns an error only when section 1 states a rule for the
  message (a range such as `integer, 0 <= val`, a list size such as 0..4, a
  required list 1..*, a required enumeration) or when a class field holds a
  value that its `ocpp21types` constructor did not build, such as
  `types.StatusInfoType{}`. Otherwise it returns no error.
- A message without fields has a constructor without arguments, such as
  `heartbeat.NewRequest()`.
- Do not check a rule that the description text only implies, such as "Not
  needed if certificate is provided". Do not check a rule of a datatype
  again: `ocpp21types` checks it.

### Errors

Every validation failure is a `*types.ValidationError` of `ocpp21types`.
Do not return an ad-hoc `fmt.Errorf` or `errors.New` error.

- Check every field and report every rule that fails, joined with
  `errors.Join`.
- Set `Field` to the path of the field in the message, in the spec
  spelling, with `internal/check`: `idTokenInfo.status`,
  `meterValue[0].sampledValue[1].value`.
- Test the error with `types.ValidationErrors`, not by matching the message
  text.

### Godoc: cite the spec

- Quote the spec text in double quotes, exactly, with its spelling. Keep the
  marker "(2.1)" that Part 2 writes on a field that OCPP 2.1 added.
- Start the godoc of every `*Fields` field with "`GoName` is `specName`,
  type, cardinality.", for example "EvseId is evseId, integer, 0 <= val,
  0..1.".
- The message type ends with `// Spec: OCPP 2.1 Edition 2, Part 2, Messages,
  section 1.N NameRequest.`
- An accessor starts with `X returns x (section 1.N)`. One that returns a
  pointer or a slice says `a copy of`.
- Every package has a runnable example for `NewRequest` and `NewResponse`.
  An example imports `ocpp21types` as `types` and builds every value inline.

### Concurrency / immutability

If your change touches pointers or slices:

- Ensure constructors do not store caller-owned references.
- Verify defensive copies in accessors for pointer and slice fields.
- Keep `internal/testutil/sample` in step with the fields of the message:
  `./tests_race` changes every pointer and slice of each sample and checks
  that the message does not change.

## Opt-in suites

This repo has opt-in suites. CI runs the race detector on every pull request
and compiles the fuzz and benchmark suites; the Weekly workflow runs all of
them. Run them locally with:

- Fuzz: `make test-fuzz` (`./tests_fuzz`, build tag `fuzz`)
- Race: `make test-race` (`./tests_race`, build tag `race`, and every
  other test with the race detector)
- Bench: `make test-bench` (`./tests_benchmark`, build tag `bench`)

## API changes

The "API diff" job of CI compares the exported API of every pull request with
its base commit. An incompatible change fails the job, unless a commit of the
pull request declares it breaking, in the Conventional Commits form
(`type!:` in the subject or a `BREAKING CHANGE:` footer). The module path has
no major-version suffix: it stays `github.com/aasanchez/ocpp21messages`, also
after a breaking change. Run it locally before you open a pull request:

- `make api-diff` compares your working tree with `origin/main`
  (set `API_BASE` to compare with another git ref).
- `make release-check` compares a clean tree with the latest release tag and
  suggests the next version. Run it before you tag a release and copy the
  incompatible changes into the release notes.

Name every incompatible change in the pull request description.

## Contributor License Agreement

By opening a pull request you accept the
[Contributor License Agreement](CLA.md). It assigns the copyright of your
contribution to Alexis Sánchez, the copyright holder, so that the project can
stay under one license holder and be relicensed in the future.

## Pull requests

- Keep PRs focused and small where possible.
- Ensure Markdown changes pass `make lint-md`.
- Prefer atomic tests (one behavior per test function).
- Add a line to the `Unreleased` section of `CHANGELOG.md` for every change
  to the public API or to a validation rule, under the heading that fits:
  `⚠ BREAKING CHANGES`, `Features`, `Bug Fixes`, `Documentation` or
  `Build System and CI` (the Conventional Changelog groups). Name the message or
  function, say what changed, cite the spec section and link the pull
  request. Say when the change breaks code written for an earlier version.

## Releasing

Releases follow the same steps as in the other libraries of this project.
Only the maintainer releases, from a machine with GPG set up, because every
tag is signed and annotated.

1. Move the `Unreleased` lines of `CHANGELOG.md` to a new section for the
   version, in a pull request, and merge it.
2. Run `make release-check` on `main` and check the suggested version.
3. Run `scripts/release.sh vX.Y.Z` on an up-to-date `main`. The script checks
   the tree, finds the `CHANGELOG.md` section of the version, runs
   `make test-all`, creates the signed tag, pushes it and publishes the
   GitHub release with that section as notes.

The Release workflow checks that a pushed `v*` tag is annotated and that
`git tag -v` accepts its signature, using the GPG keys of the repository owner
on GitHub (`https://github.com/aasanchez.gpg`). It then creates the GitHub
release from `CHANGELOG.md` if the script did not.

## Code of Conduct

This project follows [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).
