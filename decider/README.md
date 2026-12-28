# decider

```go
import "github.com/evcorehq/ocpp16/decider"
```

Package decider holds the Decider port of the OCPP 1.6 engine.

Some answers of a Central System are business answers: whether a Charge Point is
accepted, whether an idTag may charge. The engine never decides them. It asks
the CSMS through the Decider, which the CSMS implements as a gRPC service ([ADR
0016](https://github.com/evcorehq/ocpp/blob/main/docs/adr/0016-decider-is-a-csms-service.md)
in evcorehq/ocpp).

When the Decider does not answer in time, the engine sends the answer the spec
defines for that message ([ADR
0017](https://github.com/evcorehq/ocpp/blob/main/docs/adr/0017-decider-fallback-per-message.md)
in evcorehq/ocpp), and CALLERROR InternalError where the spec defines none
(OCPP-J 1.6, section 4.2.3). For BootNotification that is status Pending with a
retry interval (OCPP 1.6, section 7.38), and for SignCertificate status Rejected
(OCPP 1.6 Security Whitepaper, A02.FR.12). Transaction messages get CALLERROR
InternalError, and the Charge Point retries (OCPP 1.6, section 3.7.1).

The Decider has one method per operation that needs a business answer:
BootNotification, Authorize, StartTransaction, StopTransaction and DataTransfer
of the Core profile, and SignCertificate of the OCPP 1.6 Security Whitepaper.
Each one takes the request of ocpp16messages. The engine fills the values that
are not business answers itself: currentTime and transactionId.

## Example

Give the business answers of a Central System, here from a list of idTags.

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
    types "github.com/evcorehq/ocpp16types"
)

// allowList accepts the idTags of one list. A real Decider implements every
// method. This one embeds the interface, because the example calls only
// Authorize.
type allowList struct {
    decider.Decider

    idTags map[string]bool
}

// Authorize answers Accepted for an idTag of the list, and Invalid for any
// other (OCPP 1.6, section 7.2).
func (list allowList) Authorize(
    _ context.Context,
    _ chargepoint.Identity,
    request authorize.Req,
) (authorize.Conf, error) {
    status := types.AuthorizationStatusInvalid
    if list.idTags[request.IdTag().String()] {
        status = types.AuthorizationStatusAccepted
    }

    info, err := types.NewIdTagInfo(types.IdTagInfoFields{
        Status: status, ExpiryDate: nil, ParentIdTag: nil,
    })
    if err != nil {
        return authorize.Conf{}, err
    }

    return authorize.NewConf(authorize.ConfFields{IdTagInfo: info})
}

// Give the business answers of a Central System, here from a list of idTags.
func main() {
    dispatcher := dispatch.New(dispatch.Config{
        Store: memstore.New(),
        Decider: allowList{
            Decider: nil, idTags: map[string]bool{"RFID-ABC123": true},
        },
        Now: nil,
    })

    for _, frame := range []string{
        `[2,"1","Authorize",{"idTag":"RFID-ABC123"}]`,
        `[2,"2","Authorize",{"idTag":"RFID-UNKNOWN"}]`,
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

            return
        }

        text, err := json.Marshal(answer)
        if err != nil {
            fmt.Println(err)

            return
        }

        fmt.Println(string(text))
    }
}
```

Output:

```text
[3,"1",{"idTagInfo":{"status":"Accepted"}}]
[3,"2",{"idTagInfo":{"status":"Invalid"}}]
```

## Reference

| Name | What it is |
| --- | --- |
| [`Decider`](https://pkg.go.dev/github.com/evcorehq/ocpp16/decider#Decider) | Decider gives the business answers of the CSMS. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16/decider).
This package is part of [`ocpp16`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
