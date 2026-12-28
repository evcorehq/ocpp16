# store

```go
import "github.com/evcorehq/ocpp16/store"
```

Package store holds the store ports of the OCPP 1.6 engine.

The engine holds no state in memory between messages: it loads an aggregate,
applies the spec rules and saves it. This package defines the repositories that
load and save each aggregate. Adapters implement them: package memstore in
memory. The core of the evcore OCPP engine (github.com/evcorehq/ocpp) implements
them on PostgreSQL, on the data model that every OCPP version shares ([ADR
0027](https://github.com/evcorehq/ocpp/blob/main/docs/adr/0027-shared-data-model.md)
in evcorehq/ocpp).

Proposal: a save writes the aggregate and its events in one atomic step. The
events go to an outbox, and package events carries them out of the engine. This
is the write side of CQRS. The Data API of evcorehq/ocpp reads through a port of
its own.

## Example

Load a Charge Point, or start a new one if the store does not know it.

```go
ctx := context.Background()

var chargePoints store.ChargePoints = memstore.New()

chargePoint, err := chargePoints.ChargePoint(ctx, "CP001")
if errors.Is(err, store.ErrNotFound) {
    fmt.Println("first contact")

    chargePoint, err = chargepoint.New("CP001"), nil
}

if err != nil {
    fmt.Println(err)

    return
}

// The Charge Point and its events are saved in one atomic step.
err = chargePoints.SaveChargePoint(ctx, chargePoint)
if err != nil {
    fmt.Println(err)

    return
}

chargePoint, err = chargePoints.ChargePoint(ctx, "CP001")
fmt.Println(chargePoint.Identity(), err)
```

Output:

```text
first contact
CP001 <nil>
```

## Reference

| Name | What it is |
| --- | --- |
| [`ChargePoints`](https://pkg.go.dev/github.com/evcorehq/ocpp16/store#ChargePoints) | ChargePoints loads and saves Charge Point aggregates. |
| [`Transactions`](https://pkg.go.dev/github.com/evcorehq/ocpp16/store#Transactions) | Transactions loads and saves transaction aggregates, and gives each new transaction its transactionId. |
| [`ErrNotFound`](https://pkg.go.dev/github.com/evcorehq/ocpp16/store#ErrNotFound) | ErrNotFound is returned when the store holds no aggregate for a key. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16/store).
This package is part of [`ocpp16`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
