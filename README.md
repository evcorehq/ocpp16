# ocpp16

The Central System side of OCPP 1.6 (Edition 2), as an embeddable Go
library.

OCPP 1.6 calls the two actors the Charge Point and the Central System. The
Central System is the CSMS side of the protocol. `ocpp16` does at the
protocol level what the spec says a Central System does, and nothing more.
It is one piece of the evcore OCPP engine, and any other project can use it
on its own.

> **Status:** skeleton. The module has no public API yet. The package layout
> comes next.

## What it does

- It answers the operations that a Charge Point initiates (OCPP 1.6,
  chapter 4), such as BootNotification, Authorize and StartTransaction.
- It sends the operations that a Central System initiates (chapter 5), such
  as RemoteStartTransaction and ChangeConfiguration.
- It keeps the protocol state that each Charge Point reports, in a store.
  An in-memory store comes with the module. A PostgreSQL adapter is a
  sub-package, so an embedder that does not use it does not import it.

## What it never does

| `ocpp16` never does this | It lives here |
| --- | --- |
| Decide a business answer, such as whether an idTag may charge | The CSMS, through the Decider port |
| Store idTags, users, tariffs or billing data | The CSMS |
| Open a WebSocket or hold a connection | [`ocppj-ws`](https://github.com/evcorehq/ocppj-ws) and the gateway |
| Track a pending CALL or apply a timeout | [`ocppcore`](https://github.com/evcorehq/ocppcore) |
| Check a rule of a type, a message or OCPP-J | [`ocpp16types`](https://github.com/evcorehq/ocpp16types), [`ocpp16messages`](https://github.com/evcorehq/ocpp16messages), [`ocpp16j`](https://github.com/evcorehq/ocpp16j) |
| Know OCPP 2.0.1 or OCPP 2.1 | [`ocpp201`](https://github.com/evcorehq/ocpp201), [`ocpp21`](https://github.com/evcorehq/ocpp21) |

## Design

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

## Dependencies

| Module | Why |
| --- | --- |
| None yet | The skeleton has no code. |

## Spec

The OCPP 1.6 spec is in
[aasanchez/ocpp.md](https://github.com/aasanchez/ocpp.md): `OCPP16.md`, with
OCPP-J 1.6 and the Security Whitepaper as parts at the end.

## Contributing

Read [AGENTS.md](AGENTS.md) and [CONTRIBUTING.md](CONTRIBUTING.md).
Contributions are accepted under the [Contributor License Agreement](CLA.md).

## License

[MIT](LICENSE), copyright Alexis Sánchez.
