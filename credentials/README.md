# credentials

```go
import "github.com/evcorehq/ocpp16/credentials"
```

Package credentials follows the changes of the password and of the security
profile of a Charge Point that the Central System makes over OCPP (OCPP 1.6
Security Whitepaper, use cases A01 and A05).

The Central System makes both with ChangeConfiguration.req, on the configuration
keys AuthorizationKey and SecurityProfile. The Central System and the Charge
Point must then agree on which password is right, also when an answer is lost.
So a change has two steps:

1. [Sending] stores the change in the [Store], under the message ID of the CALL,
   before the CALL goes out.
2. [Answered] reads the answer. Accepted ends the change with Store.Accept, and
   a refusal with Store.Discard.

Until the second step the change is open: the Charge Point may use the old or
the new password. RebootRequired and no answer at all leave it open. The
connection of the Charge Point then shows which password it has.

The package keeps only a hash of a password (A01.FR.08), and never puts a
password in an error (A01.FR.09).

## Example

End a change with the answer of the Charge Point.

```go
package main

import (
    "context"
    "fmt"

    "github.com/evcorehq/ocpp16/chargepoint"
    "github.com/evcorehq/ocpp16/credentials"
    "github.com/evcorehq/ocpp16j"
)

// printStore prints each change that it accepts. A real store keeps the
// changes in a database.
type printStore struct {
    credentials.Store
}

func (printStore) Accept(
    _ context.Context,
    _ chargepoint.Identity,
    messageId string,
) error {
    fmt.Println("accept", messageId)

    return nil
}

// End a change with the answer of the Charge Point.
func main() {
    identity := chargepoint.Identity("CP001")

    answer, err := ocpp16j.Parse([]byte(`[3,"19223201",{"status":"Accepted"}]`))
    if err != nil {
        fmt.Println(err)

        return
    }

    answered := credentials.Answered(printStore{Store: nil})

    err = answered(
        context.Background(), identity,
        ocpp16j.ActionChangeConfiguration, "19223201", answer,
    )
    fmt.Println(err)
}
```

Output:

```text
accept 19223201
<nil>
```

## Reference

| Name | What it is |
| --- | --- |
| [`Answered`](https://pkg.go.dev/github.com/evcorehq/ocpp16/credentials#Answered) | Answered returns the function that ends each change in store with the answer of the Charge Point. |
| [`Sending`](https://pkg.go.dev/github.com/evcorehq/ocpp16/credentials#Sending) | Sending returns the function that opens each change in store. |
| [`Store`](https://pkg.go.dev/github.com/evcorehq/ocpp16/credentials#Store) | Store keeps the password hash and the security profile of each Charge Point, with the changes that are still open. |
| [`ErrInvalidValue`](https://pkg.go.dev/github.com/evcorehq/ocpp16/credentials#ErrInvalidValue) | ErrInvalidValue reports a value that the spec does not allow for AuthorizationKey or SecurityProfile. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16/credentials).
This package is part of [`ocpp16`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Answered]: https://pkg.go.dev/github.com/evcorehq/ocpp16/credentials#Answered
[Sending]: https://pkg.go.dev/github.com/evcorehq/ocpp16/credentials#Sending
[Store]: https://pkg.go.dev/github.com/evcorehq/ocpp16/credentials#Store
