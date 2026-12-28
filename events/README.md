# events

```go
import "github.com/evcorehq/ocpp16/events"
```

Package events holds what every domain event of the OCPP 1.6 engine has.

A domain event says what happened to an aggregate, in the words of OCPP 1.6: a
Charge Point booted, a transaction started. The domain packages define their own
events, and a store keeps each one as a [Record].

Proposal: events leave the engine through the outbox of the store, in the same
database transaction as the aggregate they describe, so an event is never lost
and never sent for a change that did not happen. The Events API (package
grpc/events) reads them from there.

## Example

Read a Record of the outbox. Each domain event is a type of its aggregate, so a
type switch gives its values.

```go
request, err := diagnosticsstatusnotification.NewReq(
    diagnosticsstatusnotification.ReqFields{
        Status: types.DiagnosticsStatusUploaded,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

receivedAt, err := time.Parse(time.RFC3339, "2026-12-28T10:00:00Z")
if err != nil {
    fmt.Println(err)

    return
}

record := events.Record{
    Event: chargepoint.DiagnosticsStatusReported{
        Identity: "CP001",
        Request:  request,
    },
    ReceivedAt: receivedAt,
}

fmt.Println(record.Event.EventName())

reported, isStatus := record.Event.(chargepoint.DiagnosticsStatusReported)
if isStatus {
    fmt.Println(reported.Identity, reported.Request.Status())
}
```

Output:

```text
ChargePointDiagnosticsStatusReported
CP001 Uploaded
```

## Reference

| Name | What it is |
| --- | --- |
| [`Event`](https://pkg.go.dev/github.com/evcorehq/ocpp16/events#Event) | Event is a domain event of the OCPP 1.6 engine. |
| [`Record`](https://pkg.go.dev/github.com/evcorehq/ocpp16/events#Record) | Record is an event with the time the Central System received the message that caused it. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16/events).
This package is part of [`ocpp16`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Record]: https://pkg.go.dev/github.com/evcorehq/ocpp16/events#Record
