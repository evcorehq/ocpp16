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
- [A Charge Point that is not accepted](https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch#hdr-A_Charge_Point_that_is_not_accepted)
- [CALLs of the Central System](https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch#hdr-CALLs_of_the_Central_System)

## Example

The business decides who may charge, and the Dispatcher does the rest.

```go
package main

import (
    "context"
    "encoding/json"
    "fmt"

    "github.com/evcorehq/ocpp16/chargepoint"
    "github.com/evcorehq/ocpp16/decider"
    "github.com/evcorehq/ocpp16/dispatch"
    "github.com/evcorehq/ocpp16/memstore"
    "github.com/evcorehq/ocpp16j"
    "github.com/evcorehq/ocpp16messages/authorize"
)

// smallBusiness accepts one idTag. A real Central System implements every
// method of the Decider.
type smallBusiness struct {
    decider.Decider
}

func (smallBusiness) Authorize(
    _ context.Context,
    _ chargepoint.Identity,
    request authorize.Req,
) (authorize.Conf, error) {
    answer := `{"idTagInfo":{"status":"Invalid"}}`
    if request.IdTag().String() == "TAG001" {
        answer = `{"idTagInfo":{"status":"Accepted"}}`
    }

    conf, err := ocpp16j.DecodePayload[authorize.Conf](json.RawMessage(answer))
    if err != nil {
        return authorize.Conf{}, fmt.Errorf("authorize: %w", err)
    }

    return conf, nil
}

// The business decides who may charge, and the Dispatcher does the rest.
func main() {
    dispatcher := dispatch.New(dispatch.Config{
        Store: memstore.New(), Decider: smallBusiness{Decider: nil},
    })

    message, err := ocpp16j.Parse(
        []byte(`[2,"19223201","Authorize",{"idTag":"TAG001"}]`),
    )
    if err != nil {
        fmt.Println(err)

        return
    }

    call, ok := message.(ocpp16j.Call)
    if !ok {
        return
    }

    answer, err := dispatcher.HandleCall(context.Background(), "CP001", call)
    if err != nil {
        fmt.Println(err)

        return
    }

    frame, err := answer.MarshalJSON()
    fmt.Println(string(frame), err)
}
```

Output:

```text
[3,"19223201",{"idTagInfo":{"status":"Accepted"}}] <nil>
```

## Config

| Field | Type | What it holds |
| --- | --- | --- |
| `Store` | `Store` | Store loads and saves the aggregates and their events. It is required. |
| `Decider` | `decider.Decider` | Decider gives the business answers of the CSMS. When it is nil, every business answer is the fallback of the spec. |
| `Now` | `func() time.Time` | Now returns the current time of the Central System. When it is nil, the Dispatcher uses time.Now. |
| `ReceivedAt` | `time.Time` | ReceivedAt is when the message arrived, for a Dispatcher that handles one message. Its events carry that time. The answers carry the current time, also when the message had to wait. When ReceivedAt is zero, the events carry the current time too. |

## Reference

| Name | What it is |
| --- | --- |
| [`Config`](https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch#Config) | Config holds what a Dispatcher needs. |
| [`Dispatcher`](https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch#Dispatcher) | Dispatcher answers the Calls of Charge Points. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch#New) | New returns a Dispatcher with the given Config. |
| [`Store`](https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch#Store) | Store is the part of the store that the Dispatcher uses. |
| [`BootRetryInterval`](https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch#BootRetryInterval) | BootRetryInterval is the interval, in seconds, of the BootNotification.conf with status Pending that the Dispatcher sends when the Decider gives no answer. |
| [`DeciderTimeout`](https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch#DeciderTimeout) | DeciderTimeout is how long the Dispatcher waits for an answer of the Decider before it sends the fallback. |
| [`ErrBootTriggered`](https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch#ErrBootTriggered) | ErrBootTriggered reports a TriggerMessage.req for a BootNotification.req that the Central System may not send, because it has accepted the Charge Point (OCPP 1.6, section 5.17, errata v4.0, item 3.40). |
| [`ErrNotAccepted`](https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch#ErrNotAccepted) | ErrNotAccepted reports a CALL that the Central System may not send, because it has not accepted the Charge Point (OCPP 1.6, section 4.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch).
This package is part of [`ocpp16`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Dispatcher.HandleCall]: https://pkg.go.dev/github.com/evcorehq/ocpp16/dispatch#Dispatcher.HandleCall
