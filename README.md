# ocpp16

[![CI](https://github.com/evcorehq/ocpp16/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpp16/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpp16.svg)](https://pkg.go.dev/github.com/evcorehq/ocpp16)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpp16?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

The Central System side of OCPP 1.6 (Edition 2), as an embeddable Go
library.

OCPP 1.6 calls the two actors the Charge Point and the Central System. The
Central System is the CSMS side of the protocol. `ocpp16` does at the
protocol level what the spec says a Central System does, and nothing more.
It is one piece of the evcore OCPP engine, and any other project can use it
on its own.

> **Status:** in development, before v1.0.0. The API can change in any
> commit. Other repositories pin this module by commit until v1.0.0.
> [CHANGELOG.md](CHANGELOG.md) lists each change.

## Overview

What it does:

- It answers the operations that a Charge Point initiates (OCPP 1.6,
  chapter 4), such as BootNotification, Authorize and StartTransaction.
- It sends the operations that a Central System initiates (chapter 5), such
  as RemoteStartTransaction and ChangeConfiguration.
- It keeps the protocol state that each Charge Point reports, in a store.
  An in-memory store comes with the module. The module holds no SQL: the
  core of the engine, [`evcorehq/ocpp`](https://github.com/evcorehq/ocpp),
  owns the one data model that all OCPP versions share and implements the
  store port on PostgreSQL (its ADR 0027). Another project can write its
  own adapter for the store port.

| `ocpp16` never does this | It lives here |
| --- | --- |
| Decide a business answer, such as whether an idTag may charge | The CSMS, through the Decider port |
| Store idTags, users, tariffs or billing data | The CSMS |
| Open a WebSocket or hold a connection | [`ocppj-ws`](https://github.com/evcorehq/ocppj-ws) and the gateway |
| Track a pending CALL or apply a timeout | [`ocppcore`](https://github.com/evcorehq/ocppcore) |
| Check a rule of a type, a message or OCPP-J | [`ocpp16types`](https://github.com/evcorehq/ocpp16types), [`ocpp16messages`](https://github.com/evcorehq/ocpp16messages), [`ocpp16j`](https://github.com/evcorehq/ocpp16j) |
| Know OCPP 2.0.1 or OCPP 2.1 | [`ocpp201`](https://github.com/evcorehq/ocpp201), [`ocpp21`](https://github.com/evcorehq/ocpp21) |

Design:

- **Bounded context.** OCPP 1.6 shares no model with OCPP 2.0.1 or 2.1.
- **Spec words.** Package, type and function names are the words of the
  OCPP 1.6 spec: Charge Point, Central System, connectorId, idTag,
  transactionId. Docs cite the spec section of every behaviour.
- **DDD and CQRS.** The domain packages import only the primitive libraries.
  They know no SQL, gRPC, queue or WebSocket. The store, the Decider and the
  events are ports. Writes and reads take separate paths.
- **Standard library first.** The module depends on the standard library,
  the primitive libraries and `ocppcore`. Each other dependency is listed
  here with its reason.
- **Report, do not decide.** The module never panics, logs or exits. Every
  fault is a returned error.

## Requirements

- Go 1.26 or later.

## Install

```sh
go get github.com/evcorehq/ocpp16
```

## Try it

[`examples/csms`](examples/csms) is a whole Central System in one process,
without a database:

```sh
go run github.com/evcorehq/ocpp16/examples/csms@latest
```

A Charge Point connects to `ws://localhost:9000/<identity>`. The example
accepts each Charge Point and each idTag, and checks no password: use it only
for a test on a closed network. To start your own, copy the folder and put your
business answers in `decider.go`.

## Packages

| Package | What it holds |
| --- | --- |
| [`chargepoint`](chargepoint) | The Charge Point aggregate (Proposal): identity, registration status, last BootNotification, last status of each connector, newest meter value of each connector outside a transaction, and the DataTransfer, diagnostics and firmware events, those of the Security Whitepaper, and the event of each refused Call |
| [`transaction`](transaction) | The transaction aggregate (Proposal): StartTransaction.req and .conf, the meter values of the transaction, StopTransaction.req; `Value` reads a sampled value as a decimal |
| [`events`](events) | The event type, and the record of a saved event with its time of receipt |
| [`store`](store) | The repositories of the aggregates, and the transactionId sequence, a port |
| [`decider`](decider) | The Decider port: business answers from the CSMS |
| [`outbound`](outbound) | The Calls of the operations that the Central System initiates, and the decoding of their answers |
| [`dispatch`](dispatch) | The answers to the operations that a Charge Point initiates, with the CallError of OCPP-J 1.6 and the Decider fallback |
| [`memstore`](memstore) | An in-memory store, safe for concurrent use |
| [`grpc/decider`](grpc/decider) | The Decider client: implements the `decider` port over the DeciderService of the CSMS (gRPC) |
| [`grpc/command`](grpc/command) | The Command server: serves the CommandService (gRPC), sends each command to the Charge Point through a `Caller` and returns its answer as typed data |
| [`grpc/events`](grpc/events) | The Events server: serves the EventsService (gRPC), a stream of what the Charge Points reported and of the Calls that got a CallError, from the `Log` port on the outbox of the store; `NewEvent` gives the proto form of a domain event |
| [`grpc/data`](grpc/data) | The Data server: serves the DataService (gRPC), the last boot, the last status and meter value of each connector, and the transactions, from the `Reader` port |
| [`credentials`](credentials) | The changes of the password and of the security profile over OCPP: a `Caller` stores each change before it sends it, and `Answered` ends it with the answer; the `Store` port keeps them |
| [`session`](session) | The OCPP-J session of each Charge Point connection: answers to CALLs, one CALL of the Central System in flight, duplicates and timeouts, on the ocppcore session store |

The domain packages (`chargepoint`, `transaction`, `events`) import only the
standard library and the OCPP 1.6 primitive libraries. A depguard rule in
`golangci.yml` checks it.

## Usage

A Charge Point boots, and the Central System records it in the in-memory
store:

```go
chargePoint, event, err := chargepoint.New("CP001").Boot(
    request,  // a bootnotification.Req
    response, // the bootnotification.Conf, from the Decider or the fallback
)
if err != nil {
    return err
}

memory := memstore.New()
err = memory.SaveChargePoint(
    ctx, chargePoint, events.Record{Event: event, ReceivedAt: time.Now()},
)
```

The Central System asks a Charge Point for a hard reset (section 5.14):

```go
request, err := reset.NewReq(reset.ReqFields{Type: ocpp16types.ResetTypeHard})
if err != nil {
    return err
}

call, err := outbound.NewCall(uniqueId, request) // [2,"<id>","Reset",{"type":"Hard"}]
// Send the call. When the CALLRESULT comes back:
conf, err := outbound.DecodeConf(call.Action(), result.Payload()) // a reset.Conf
```

## Dependencies

The standard library comes first. This module uses only these modules:

| Module | Why |
| --- | --- |
| [`github.com/evcorehq/ocpp16types`](https://github.com/evcorehq/ocpp16types) v1.2.0 | The types of chapter 7 |
| [`github.com/evcorehq/ocpp16messages`](https://github.com/evcorehq/ocpp16messages) v1.3.0 | The messages of chapter 6 |
| [`github.com/evcorehq/ocpp16j`](https://github.com/evcorehq/ocpp16j) aa6f7dc | OCPP-J 1.6: the Call, CallResult and CallError of each message, and the strict check of each payload |
| [`github.com/evcorehq/ocppapi`](https://github.com/evcorehq/ocppapi) | The protos of the Command, Events and Decider APIs, for the adapters under `grpc/` (ADR 0014) |
| [`google.golang.org/grpc`](https://pkg.go.dev/google.golang.org/grpc), [`google.golang.org/protobuf`](https://pkg.go.dev/google.golang.org/protobuf) | gRPC and protobuf for those adapters (plan decision D5). The domain packages never import them |
| [`github.com/evcorehq/ocppcore`](https://github.com/evcorehq/ocppcore) | The session mechanics of OCPP-J that every version shares: pending CALLs, the outbox, duplicates and timeouts (package `session`) |
| [`github.com/evcorehq/ocppsecurity`](https://github.com/evcorehq/ocppsecurity) | The security profiles and the password hash (package `credentials`) |
| [`github.com/evcorehq/ocppj-ws`](https://github.com/evcorehq/ocppj-ws) | The WebSocket, used only under `examples` |
| [`github.com/coder/websocket`](https://github.com/coder/websocket) | The Charge Point in the test of the example, used only under `examples` |

## Tests

[docs/testing.md](docs/testing.md) is the testing policy: the test levels,
what a change owes, and how to run each level. Unit tests are `*_test.go`,
functional tests `*_functional_test.go`, integration tests
`*_integration_test.go`; each file's build constraint matches its name.
This repository has no integration test, so no test needs Docker.

```sh
make check          # Lint, unit, functional and integration tests, build
make test-coverage  # Every level under -race, each package held to its floor
```

[AGENTS.md](AGENTS.md) lists every `make` target.

## Spec

The OCPP 1.6 spec is in
[aasanchez/ocpp.md](https://github.com/aasanchez/ocpp.md): `OCPP16.md`, with
OCPP-J 1.6 and the Security Whitepaper as parts at the end.

## Documentation

- [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16): the API
  reference and the runnable examples.
- [docs/](docs/README.md): design notes, the testing policy and
  architecture decision records.
- [AGENTS.md](AGENTS.md): the commands and rules for people and coding
  agents who change this repository.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). By opening a pull request you accept
the [Contributor License Agreement](CLA.md).

## License

[MIT](LICENSE), copyright Alexis Sánchez.
