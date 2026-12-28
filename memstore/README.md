# memstore

```go
import "github.com/evcorehq/ocpp16/memstore"
```

Package memstore is an in-memory store for the OCPP 1.6 engine.

It implements the repositories of package store in memory, for tests and for
projects that embed the engine without a database (decision D8 of the engine
plan). A [Store] is safe for use by many goroutines at once. Its data ends with
the process.

The store compares Charge Point identities without regard to case: "CP001" and
"cp001" are the same Charge Point.

Saved events are kept in order in an outbox, which [Store.Events] returns.

## Example

Save a Charge Point and load it again.

```go
ctx := context.Background()
memory := memstore.New()

err := memory.SaveChargePoint(ctx, chargepoint.New("CP001"))
if err != nil {
    fmt.Println(err)

    return
}

loaded, err := memory.ChargePoint(ctx, "CP001")
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println(loaded.Identity())
```

Output:

```text
CP001
```

## Reference

| Name | What it is |
| --- | --- |
| [`Store`](https://pkg.go.dev/github.com/evcorehq/ocpp16/memstore#Store) | Store is an in-memory store. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/ocpp16/memstore#New) | New returns an empty store. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16/memstore).
This package is part of [`ocpp16`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Store.Events]: https://pkg.go.dev/github.com/evcorehq/ocpp16/memstore#Store.Events
[Store]: https://pkg.go.dev/github.com/evcorehq/ocpp16/memstore#Store
