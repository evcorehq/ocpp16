# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### ⚠ BREAKING CHANGES

- `store.Transactions` has the method `Transactions`, which lists the
  transactions of a Charge Point. A store that serves the Data API has it
  already.
  ([#58](https://github.com/evcorehq/ocpp16/pull/58))
- `chargepoint.Instruction` has the new field `Done`, and a store must keep it.
  `Done` is a slice, so Go code can no longer compare two values of
  `Instruction` with `==`.
  ([#67](https://github.com/evcorehq/ocpp16/pull/67))

### Bug Fixes

- `outbound.NewCall` and `outbound.CheckCall` refuse a SignedUpdateFirmware.req
  whose signature is not base64 encoded (Security Whitepaper, section 6.9).
  ([#76](https://github.com/evcorehq/ocpp16/issues/76))
- `outbound.NewCall` and `outbound.CheckCall` refuse a location that does not
  begin with the scheme of a URI in GetDiagnostics.req, UpdateFirmware.req,
  GetLog.req and SignedUpdateFirmware.req (sections 6.25 and 6.55; Security
  Whitepaper, sections 6.9 and 6.14).
  ([#73](https://github.com/evcorehq/ocpp16/issues/73))
- `outbound.NewCall` and `outbound.CheckCall` refuse a certificate that is not
  PEM encoded in CertificateSigned.req, InstallCertificate.req and
  SignedUpdateFirmware.req (Security Whitepaper, A00.FR.507). It also refuses a
  PEM block that is no certificate, such as a private key, also when its lines
  are indented.
  ([#71](https://github.com/evcorehq/ocpp16/issues/71),
  [#74](https://github.com/evcorehq/ocpp16/issues/74))
- A Charge Point that sends its StartTransaction.req again, because it did not
  get the StartTransaction.conf, gets the same answer (section 3.7.1). Before,
  a second transaction started, and the first one stayed open.
  ([#58](https://github.com/evcorehq/ocpp16/pull/58))
- A StopTransaction.req with an idTag is recorded, and gets a conf without
  idTagInfo, when the `Decider` gives no answer (section 4.10). Before, it got
  InternalError, and the stop was lost when the Charge Point stopped trying
  (section 3.7.1).
  ([#68](https://github.com/evcorehq/ocpp16/issues/68))
- A Charge Point that sends its MeterValues.req again, because it did not get the
  MeterValues.conf, adds nothing to the transaction (section 3.7.1). Before, the
  transaction kept the values twice.
  ([#64](https://github.com/evcorehq/ocpp16/issues/64))
- `chargepoint.ChargePoint.RecordMeterValues` keeps the values of the last
  request that arrived, as `ReportStatus` does. Before, a Charge Point that set a
  fast clock back kept old values until the clock caught up.
  ([#65](https://github.com/evcorehq/ocpp16/issues/65))
- A trigger that the Charge Point completed before its status became Pending no
  longer lets it send the message again (OCPP-J 1.6, errata v1.0, item 3.8).
  ([#58](https://github.com/evcorehq/ocpp16/pull/58))
- `chargepoint.ChargePoint.ReportStatus` keeps the last report that arrived: a
  Charge Point sends them in the order of the events (section 4.9). Before, it
  dropped each report with an older timestamp, so a Charge Point that set a fast
  clock back kept an old status until the clock caught up.
  ([#60](https://github.com/evcorehq/ocpp16/pull/60))
- A trigger for every connector lets each of them send one message (section
  5.17), also when a Charge Point that was not accepted yet boots into Pending
  in between. Before, the second connector was refused after the boot, and a
  pending Charge Point could send the message of one connector without end.
  ([#67](https://github.com/evcorehq/ocpp16/pull/67))
- SignedUpdateFirmware.req does not go out without a signing certificate
  (Security Whitepaper, L01.FR.11) or without a signature (L01.FR.09).
  ([#67](https://github.com/evcorehq/ocpp16/pull/67))

### Documentation

- The package list of the module names `credentials`.
  ([#61](https://github.com/evcorehq/ocpp16/pull/61))
- The testing guide names PostgreSQL 16, the oldest version that EVCore supports,
  in place of 19.

## [v0.5.1] - 2027-01-01

### Bug Fixes

- `dispatch.Dispatcher.Answered` takes a trigger as accepted only when the
  answer is valid. An answer such as `{"STATUS":"Accepted"}`, or one with an
  unknown field, let a pending Charge Point send the message (section 4.2).
- `dispatch.Dispatcher.HandleCall` saves the end of a trigger before it handles
  the message. When the store cannot save it, the Charge Point gets
  InternalError and can send the message again. Before, it got the CALLRESULT,
  and could send the message of one trigger twice (section 4.2).
- The time of a leap second with a fraction, such as `23:59:60.9Z`, no longer
  comes after a later time.

## [v0.5.0] - 2026-12-31

### Features

- `outbound.CheckCall` checks a Call that another program built, for example the
  CSMS: its Action, its fields and the rules of `outbound.NewCall`.
- `chargepoint.ChargePoint` has `Trigger`, `Triggered` and `MaySend`. A store
  must keep `Triggered`: it restores it with `Trigger`, after `Boot`.

### Bug Fixes

- A Charge Point with the status Pending or Rejected gets the CallError
  SecurityError for each Call but a BootNotification.req and, in status Pending,
  a message that a TriggerMessage.req or an ExtendedTriggerMessage.req asked for
  (section 4.2; OCPP-J errata v1.0, item 3.8). Before, the Dispatcher answered
  it as one of an accepted Charge Point.
- **BREAKING:** In status Pending, a Charge Point may send the message of a
  TriggerMessage or an ExtendedTriggerMessage only after it accepted that CALL
  (section 5.17), and only once when the CALL asks for one message. Before, a
  trigger that the Charge Point refused, or that never went out, let it send the
  message without end. Call the new `Dispatcher.Answered` with each answer of
  the Charge Point. `ChargePoint.Triggered` returns the new type `Instruction`,
  and a store must keep all of its fields.
- **BREAKING:** `ChargePoint.MaySend` takes the new type `Message`. A trigger
  for one connector does not let the Charge Point send the message of another
  one.
- A message that was triggered stays allowed when the station boots again and
  gets the status Pending again. Before, the rest of a report got SecurityError.
- A message that a TriggerMessage asked for is taken in status
  Pending also when that CALL went out before the CSMS answered Pending
  (section 4.2). Before, it got SecurityError.
- The new `Dispatcher.Discard` ends the instruction of a CALL that never went
  out. Before, an answer with its message ID let the station send the message.
- `outbound.NewCall` and `outbound.CheckCall` refuse a `connectorId` under 0 in
  SetChargingProfile, GetCompositeSchedule and ClearChargingProfile (section
  3.8).
- The rules of `ocpp16j` v1.2.3 apply. A GetCompositeSchedule.conf with a
  `startSchedule` is refused (errata v4.0, item 3.57). A dateTime can have a leap
  second and more than 9 digits in the fraction of a second (section 3.15).

### Build System

- Each pull request runs the strictness suite of `ocpp-conformance`: rules of the
  OCPP spec against the real engine, built with the change. `AGENTS.md` says what
  to do when a rule fails.
- CI keeps the Go modules and the compiled code between runs, and skips its jobs
  on `main` when a pull request passed with the same files.
- `govulncheck` runs in the Test job of a pull request. The Security workflow
  runs every Sunday only.
- `scripts/release.sh` does not fuzz again: Full tests did it for the same files.
- By default, `make test-fuzz` runs each target for a number of inputs, not for
  a time. With a time, Go can fail when no input failed.

## [v0.4.0] - 2026-12-30

### Features

- `dispatch.ErrBootTriggered`: `Dispatcher.Sending` refuses a TriggerMessage for
  a BootNotification to a Charge Point that the Central System accepted (section
  5.17, errata v4.0, item 3.40).
- `dispatch.Config.ReceivedAt` says when the message arrived. The events carry
  that time, and the answers carry the current time.

### Bug Fixes

- A Decider that answers without a status gives no answer. The Charge Point gets
  the fallback of the spec, such as Rejected for SignCertificate, and
  `HandleCall` returns the reason. Before, the Charge Point got
  OccurenceConstraintViolation for a CALL without a fault.
- `outbound.NewCall` refuses a TxProfile on a negative connectorId (section
  3.13.1).
- `memstore.Store.Transactions` gives no transactions for a negative limit. It
  panicked.

### Documentation

- `CONTRIBUTING.md` says when the module path needs the major version, such as
  `/v2`.

### Build System

- CI shows the last diagnostic of a tool also when its output has no line break
  at the end.
- `scripts/release.sh` also stops for an untracked file, and removes the local
  tag when a hook or a rule declines it at every push address of origin, so the
  release can run again.
- `make api-diff`, the check for a breaking change in CI and the annotations of
  CI handle a base without a `go.mod`, a long list of commits and a file name
  with a comma.

## [v0.3.0] - 2026-12-29

### Features

- `Dispatcher.Sending` and `ErrNotAccepted` in package dispatch: a Rejected
  Charge Point gets no CALL, and a Pending one no RemoteStartTransaction.req and
  no RemoteStopTransaction.req (section 4.2).

### Bug Fixes

- A StatusNotification.req that is older than the stored one gives its
  `chargepoint.StatusReported` event. A fault that a Charge Point reported late
  got lost. The newer status is still the one that is kept.
- A DataTransfer.conf of the Decider with status UnknownVendorId and data counts
  as no answer: "the data element SHALL not be present" (section 4.3).
- `Dispatcher.HandleCall` returns the error of the Decider next to the fallback
  that the Charge Point gets. Before, the reason was lost.

### Build System

- `make test-fuzz` fails when a package does not compile. Before, it left out the
  fuzz targets of that package and passed.
- CI also shows the compile errors of `go vet` at their line in the pull request.

## [v0.2.1] - 2026-12-29

### Bug Fixes

- A StopTransaction.req with a transactionId that the Central System does not
  know, such as -1 (errata v4.0, item 3.18), gives a `transaction.Stopped`
  event. The Charge Point got its answer, and the meterStop was lost.

### Build System

- `scripts/release.sh` stops when the Full tests workflow did not pass for the
  files that it releases.
- CI and the Weekly workflow run the tests on the latest stable Go only. The
  other CI jobs still compile the module with the minimum version in `go.mod`.
- CI runs the short checks in one job. The Weekly workflow runs on Sundays and on
  `release/` branches, not on each merge to `main`. The Dependency Review
  workflow is removed; `govulncheck` still checks each pull request.
- The workflow Weekly is now Full tests, and Weekly Security is now Security.
- On macOS too, `make test-coverage` fails when a test fails, and
  `make test-bench` when a benchmark fails.

## [v0.2.0] - 2026-12-28

### ⚠ BREAKING CHANGES

- The package `session` is gone. Use `github.com/evcorehq/ocpp/session`. A
  version engine holds only what the spec defines for its version (ADR 0042 in
  evcorehq/ocpp).
- The packages under `grpc` are gone. Use `github.com/evcorehq/ocpp/grpc16`. The
  module no longer needs `ocppapi`, gRPC or protobuf.
- `outbound.NewCall` refuses a charging profile that the Central System must not
  send, with `outbound.ErrInvalidRequest`: the wrong connector for its purpose, a
  TxProfile without transactionId, or a RemoteStartTransaction.req with one
  (sections 3.13.1, 5.16 and 5.16.2). The Command API checked these rules before.
- `credentials.Sending` replaces `credentials.Caller`, `NewCaller` and `Sender`.
  It opens the change of a CALL and leaves the sending to the caller, as the
  package of the same name in ocpp201 and ocpp21 does.
- The function that `credentials.Answered` returns takes the Action and the
  message ID of the CALL, in place of an `ocppcore.PendingCall`.
- The example `examples/csms` moved to `github.com/evcorehq/ocpp/examples/csms16`,
  next to the session that it runs.

### Documentation

- Each package has a README with its overview, its examples if it has any, and an
  index. `make readmes` writes them from the Go doc comments, and CI checks
  them.
- New examples: the whole engine for one message on the module page, a Decider
  with a list of tokens, the store port and the outbox.

### Build System

- A release tag must have a signature of the maintainer again.
- `scripts/annotate-go-diagnostics.sh` also works with bash 3.2, the version of
  macOS. Its tests failed there, so `scripts/release.sh` stopped before the tag.
- Dependabot looks for new versions on the first day of every other month, at
  00:00 UTC, and no longer every Monday.

## [v0.1.0] - 2026-12-26

The first release. The API can change in any version before v1.0.0.

### ⚠ BREAKING CHANGES

- `session.Config` has a new field, `Answered`. Code that sets every field
  must add it; nil keeps the old behaviour.
- `store.ChargePoints.SaveChargePoint` and
  `store.Transactions.SaveTransaction` take `events.Record` values: each
  event with the time the Central System received its message.
  `memstore.Store.Events` returns them. The Events API needs that time.
- Remove `events.Publisher`: nothing used it. Events leave the engine
  through the outbox of the store, and `grpc/events` reads them there.
- The `decider.Decider` port has four new methods: `StartTransaction` and
  `StopTransaction` give the idTagInfo of a transaction message,
  `DataTransfer` answers a DataTransfer.req of the Charge Point, and
  `SignCertificate` answers a SignCertificate.req. A Decider must add them.
- `chargepoint.ChargePoint.Boot` takes the BootNotification.conf instead
  of the registration status, and `Booted.Response` replaces
  `Booted.Status`: the event carries the interval and currentTime too.
- `transaction.Transaction.Stop` takes the StopTransaction.conf, and
  `Stopped.Response` carries it, with the optional idTagInfo.
- `transaction.Start` takes the StartTransaction.conf instead of the
  transactionId: `Start(chargePoint, request, response)`. The
  transactionId comes from the response.
- `store.Transactions` has a new method, `NextTransactionId`. An adapter
  of the port must add it.
- `chargepoint.ChargePoint` is no longer comparable with `==`: it now
  holds the status and the meter values of each connector in maps.
  Compare the accessors instead.
- Remove the `postgres` package: its sqlc config, its first migration,
  `Migrations` and `Schema`. The core, `github.com/evcorehq/ocpp`, owns the
  one data model that every OCPP version shares and implements the store
  port on PostgreSQL (ADR 0027 in evcorehq/ocpp). This module keeps the
  store port and `memstore`.

### Features

- `examples/csms`: a whole Central System in one process, without a database.
  Start it with `go run github.com/evcorehq/ocpp16/examples/csms@latest`.
- `chargepoint.CallRefused`: the event of a Call that got a CallError because
  its Payload breaks a rule or its Action has no handler. It keeps the Payload,
  so the CSMS can find what a discarded StopTransaction.req reported. The
  Dispatcher saves it, and the Events API sends it as `CallRefused`. The
  Dispatcher now needs its store for these Calls too.
- Certificate renewal (OCPP 1.6 Security Whitepaper, use cases A02 and A03).
  Packages `outbound` and `grpc/command`: CertificateSigned and
  ExtendedTriggerMessage. Package `dispatch` answers SignCertificate with the
  status of the `Decider`, and Rejected without an answer (A02.FR.12). The
  engine signs nothing.
- Packages `outbound` and `grpc/command`: ClearChargingProfile,
  GetCompositeSchedule and SetChargingProfile. Every operation of chapter 5
  is there. The Command server refuses a charging profile that its purpose
  does not allow on the connector, a TxProfile without transactionId, and a
  RemoteStartTransaction whose profile has a transactionId (sections 3.13.1
  and 5.16).
- `grpc/data`: the server of the Data API: GetChargePoint, GetTransaction
  and ListTransactions, from the new `Reader` port. `memstore` implements
  it with the new method `Transactions`.
- The messages of the OCPP 1.6 Security Whitepaper for security profiles 1
  and 2. Packages `outbound` and `grpc/command`: DeleteCertificate,
  GetInstalledCertificateIds, GetLog, InstallCertificate and
  SignedUpdateFirmware. Package `dispatch` answers LogStatusNotification,
  SecurityEventNotification and SignedFirmwareStatusNotification, and saves
  each one as an event that `grpc/events` sends to the CSMS.
- Package `credentials`: follows the changes of AuthorizationKey and
  SecurityProfile that the Central System makes with ChangeConfiguration
  (use cases A01 and A05). It stores a change before it sends it, and ends
  it with the answer, so a lost answer does not lock a Charge Point out.
- `session.Config.Answered` sees each answer to a CALL of the Central System
  before the session is saved.
- `command.ErrInvalidCall`: a `Caller` refuses a value in a Call, and the
  Command server answers InvalidArgument.
- Package `session` answers a malformed CALL with CALLERROR
  FormationViolation when its UniqueId can be read (OCPP-J 1.6, section
  4.2.3).
- Packages `outbound` and `grpc/command`: CancelReservation,
  GetDiagnostics, GetLocalListVersion, ReserveNow, SendLocalList,
  TriggerMessage and UpdateFirmware.
- Package `dispatch` answers DiagnosticsStatusNotification and
  FirmwareStatusNotification (sections 4.4 and 4.5). It saves each one as
  an event, `chargepoint.DiagnosticsStatusReported` or
  `chargepoint.FirmwareStatusReported`, which `grpc/events` sends to the
  CSMS.
- Package `grpc/events`: `Server` serves the OCPP 1.6 EventsService
  (ocppapi). `Subscribe` sends every saved event after
  `after_event_id`, then each new one, from the `Log` port on the outbox of
  the store. A CSMS that comes back goes on where it stopped. `NewEvent`
  gives the proto form of a domain event.
- `chargepoint.Connected` and `chargepoint.Disconnected`: the events of the
  WebSocket connection of a Charge Point.
- `chargepoint.ChargePoint.Connectors` lists each connectorId that the
  Charge Point has reported a status or a meter value for, so a store
  adapter outside this module can save the whole aggregate.
- Package `session`: an answer that was saved but not sent, because the
  process stopped or the `Sender` failed, goes out when the CALL is
  delivered again. `Runner.Call` takes back a CALL that still waits in the
  outbox when its caller gives up, so the Charge Point never acts on it.
- Package `grpc/command`: `Server` serves the OCPP 1.6 CommandService
  (ocppapi): one RPC for each of the nine Core operations that the Central
  System initiates (chapter 5). It builds the Call with ocpp16messages,
  sends it through the `Caller` port of the core, and returns the Charge
  Point's answer as typed data. Errors: InvalidArgument for a request that
  breaks the spec, Unavailable for `ErrNotConnected`, DeadlineExceeded for
  `ErrNoAnswer` or when the context ends, Canceled when it is canceled,
  Aborted with a `CallError` detail when the Charge Point answers with a
  CALLERROR, Internal for an answer that breaks the spec.

- Package `grpc/decider`: `Client` implements the `decider` port by calling
  the OCPP 1.6 DeciderService of the CSMS (ocppapi) over gRPC:
  BootNotification, Authorize, StartTransaction, StopTransaction and
  DataTransfer. It checks each answer with ocpp16types and ocpp16messages
  and returns `ErrInvalidAnswer` for one that breaks the spec, so the engine
  sends the ADR 0017 fallback. `ErrNoIdTag`: StopTransaction without an
  idTag has nothing to decide. currentTime of BootNotification.conf comes
  from the engine's clock. New dependencies: `github.com/evcorehq/ocppapi`,
  `google.golang.org/grpc`, `google.golang.org/protobuf` (adapters only).

- Package `session`: `Runner` runs the OCPP-J session of each Charge Point
  connection on the `ocppcore` session store. `Frame` parses a frame with
  `ocpp16j.Parse`, drops a repeated CALL, passes a CALL to a `HandleFunc`
  and sends its answer, and matches a CALLRESULT or CALLERROR to the CALL
  of the Central System in flight. `Call` sends a CALL of the Central
  System and waits for its answer, one CALL in flight per Charge Point
  (OCPP-J 1.6 section 4.1.1). It fails at once with `ErrOffline` when the
  Charge Point has no open connection, and with `ErrNoAnswer` after the
  timeout. `Open` and `Closed` follow the connection. A frame that is not
  valid OCPP-J wraps `ErrMalformed` (Proposal: the CALLERROR answer to it
  needs an addition to ocpp16j).

- Package `outbound`: `NewCall` builds the Call of each of the nine Core
  operations that the Central System initiates (OCPP 1.6 chapter 5 and
  section 3.3) from its ocpp16messages request, with the Action of the
  request (OCPP-J 1.6, section 4.2.1). `DecodeConf` reads the Payload of the
  CALLRESULT as the confirmation of that Action, with the strict checks of
  ocpp16j. `ErrUnsupportedAction` reports any other Action.

- Package `dispatch`: `Dispatcher.HandleCall` answers the eight Core
  operations that a Charge Point initiates (OCPP 1.6 chapter 4, section
  3.3) with a CallResult or a CallError. It reads each Payload with the
  strict checks of ocpp16j and answers a fault with the ErrorCode of Table
  7 that ocpp16j names; an unknown Action gets NotImplemented and a known
  one it does not handle gets NotSupported. Business answers come from the
  Decider within `DeciderTimeout`; without one it sends the fallback of
  ADR 0017: BootNotification Pending with `BootRetryInterval`, CALLERROR
  InternalError for the others. Without a Decider, DataTransfer gets
  UnknownVendorId (section 4.3). It stores the reported state through the
  store port.

- `chargepoint` keeps the state that a Charge Point reports, and never lets
  an older message overwrite it. `ReportStatus` keeps the last
  StatusNotification.req of each connector, with its status and error
  fields as reported (section 4.9); the time of a report is its timestamp,
  or the time of receipt (section 6.47). `RecordMeterValues` keeps the
  newest MeterValue of each connector outside a transaction (section 4.7).
  `DataTransferred` carries a DataTransfer.req and its conf untouched
  (section 4.3). New read methods `Status` and `LastMeterValue`, and the
  events `StatusReported`, `MeterValuesRecorded` and `DataTransferred`.
- `memstore` compares Charge Point identities without regard to case, like
  the station registry of the core.
- `transaction` keeps the StartTransaction.conf (transactionId and
  idTagInfo) with `StartResponse`, and every MeterValue of the transaction
  with `RecordMeterValues` and `MeterValues` (section 4.7), also after the
  transaction stopped. New event `MeterValuesRecorded`; `Started` gets the
  `Response`. `Value` reads a sampled value as a `Decimal` (section 7.43).
- `store.Transactions.NextTransactionId` gives each new transaction a
  transactionId (section 4.8): one sequence of positive ids for the whole
  Central System. `memstore` implements it.
- The package layout of the OCPP 1.6 engine. Domain: `chargepoint` (the
  Charge Point aggregate, with `Boot` for BootNotification, section 4.2),
  `transaction` (the transaction aggregate, with `Start` and `Stop`,
  sections 4.8 and 4.10) and `events`. Ports: `store` and `decider`.
  Adapters: `memstore` (in memory, safe for concurrent use) and `postgres`
  (sqlc config, the first migration, `Migrations` and `Schema`). Empty gRPC
  packages under `grpc/`. The aggregates and the port shapes are proposals.

### Build System

- A release tag needs no signature for now.
- Require the released versions of the modules: `ocpp16j` v1.2.0, and v0.1.0 of
  `ocppapi`, `ocppcore`, `ocppj-ws` and `ocppsecurity`.
- Add bats tests of the release scripts (`scripts/*.bats`, from the shared
  template), the `make test-scripts` target and the CI job "Script tests",
  which the required checks now include.
- Add the shared tooling of the evcore Go repositories: CI (lint, tests with
  the race detector, API diff), Makefile, release script, docs layout,
  AGENTS.md and the license files.
- Restore the Dependency Review workflow: it checks the dependencies a pull
  request adds or changes, now that the dependency graph is on.
- Rename the PostgreSQL test setting `DATABASE_URL` to
  `OCPP_DATABASE_URL` in the Makefile and CI, the name the other evcore
  repositories use.
- Adopt the testing policy in [docs/testing.md](docs/testing.md): each test
  file has one level (unit, functional or integration) set by its name and
  build constraint. CI runs every level under `-race`, holds each package
  to 70% coverage and checks the level of each test file. New `make`
  targets: `check`, `test-unit`, `test-functional`, `test-integration`,
  `test-coverage-html`, `lint-levels`. The `postgres`, `race`, `fuzz` and
  `bench` build tags, `make test-postgres`, `make test-all` and the
  "PostgreSQL 19 tests" CI job are gone: integration tests will start
  PostgreSQL 19 with Testcontainers, through `testdb` of
  `github.com/evcorehq/testkit`.
  ([#7](https://github.com/evcorehq/ocpp16/pull/7))
