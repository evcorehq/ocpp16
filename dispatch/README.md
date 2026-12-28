# dispatch

```go
import "github.com/evcorehq/ocpp16/dispatch"
```

Package dispatch answers the operations that a Charge Point initiates.

OCPP 1.6 chapter 4 lists ten of them. The Core profile (section 3.3, Table 2)
holds eight: Authorize, BootNotification, DataTransfer, Heartbeat, MeterValues,
StartTransaction, StatusNotification and StopTransaction. The Firmware
Management profile holds DiagnosticsStatusNotification and
FirmwareStatusNotification. The OCPP 1.6 Security Whitepaper adds
LogStatusNotification, SecurityEventNotification, SignCertificate and
SignedFirmwareStatusNotification.

[Dispatcher.HandleCall] takes one OCPP-J Call of a Charge Point and returns the
message that answers it: a CallResult with the .conf of the Action, or a
CallError (OCPP-J 1.6, section 4.2). It reads the Payload with the strict checks
of github.com/evcorehq/ocpp16j, calls the handler of the Action, which applies
the domain and asks the CSMS through the Decider where the answer is a business
answer, and saves the new state with its events in the store.

The package reference also explains:

- [CallError](https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch#hdr-CallError)
- [The Decider fallback](https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch#hdr-The_Decider_fallback)

## Example

A Charge Point sends a Heartbeat.req, and the Central System answers with its
current time (OCPP 1.6, section 4.6). An Action that the receiver does not know
gets CALLERROR NotImplemented (OCPP-J 1.6, Table 7).

```go
now, err := time.Parse(time.RFC3339, "2026-12-21T12:00:00Z")
if err != nil {
    fmt.Println(err)

    return
}

// An embedder also sets a Decider. Heartbeat needs none.
dispatcher := dispatch.New(dispatch.Config{
    Store:   memstore.New(),
    Decider: nil,
    Now:     func() time.Time { return now },
})

for _, frame := range []string{
    `[2,"19223201","Heartbeat",{}]`,
    `[2,"19223202","FooBar",{}]`,
} {
    message, err := ocpp16j.Parse([]byte(frame))
    if err != nil {
        fmt.Println(err)

        return
    }

    call, isCall := message.(ocpp16j.Call)
    if !isCall {
        return
    }

    answer, err := dispatcher.HandleCall(
        context.Background(), "CP001", call,
    )
    if err != nil {
        fmt.Println(err)
    }

    text, err := json.Marshal(answer)
    if err != nil {
        fmt.Println(err)

        return
    }

    fmt.Println(string(text))
}
```

Output:

```text
[3,"19223201",{"currentTime":"2026-12-21T12:00:00Z"}]
[4,"19223202","NotImplemented","Requested Action is not known by receiver",{}]
```

## Config

| Field | Type | What it holds |
| --- | --- | --- |
| `Store` | `Store` | Store loads and saves the aggregates and their events. |
| `Decider` | `decider.Decider` | Decider gives the business answers of the CSMS. When it is nil, every business answer is the fallback of the spec. |
| `Now` | `func() time.Time` | Now returns the current time of the Central System. When it is nil, the Dispatcher uses time.Now. |

## Reference

| Name | What it is |
| --- | --- |
| [`Config`](https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch#Config) | Config holds what a Dispatcher needs. |
| [`Dispatcher`](https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch#Dispatcher) | Dispatcher answers the Calls of Charge Points. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch#New) | New returns a Dispatcher with the given Config. |
| [`Store`](https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch#Store) | Store is the part of the store that the Dispatcher uses. |
| [`BootRetryInterval`](https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch#BootRetryInterval) | BootRetryInterval is the interval, in seconds, of the BootNotification.conf with status Pending that the Dispatcher sends when the Decider gives no answer. |
| [`DeciderTimeout`](https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch#DeciderTimeout) | DeciderTimeout is how long the Dispatcher waits for an answer of the Decider before it sends the fallback. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch).
This package is part of [`ocpp16`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Dispatcher.HandleCall]: https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch#Dispatcher.HandleCall
