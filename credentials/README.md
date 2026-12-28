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

1. [Caller] stores the change in the [Store], under the message ID of the CALL,
   and only then sends the CALL.
2. [Answered] reads the answer. Accepted ends the change with Store.Accept, and
   a refusal with Store.Discard.

Until the second step the change is open: the Charge Point may use the old or
the new password. RebootRequired and no answer at all leave it open. The
connection of the Charge Point then shows which password it has.

The package keeps only a hash of a password (A01.FR.08), and never puts a
password in an error (A01.FR.09).

## Example

Follow the credential changes of every command. The Runner sends the CALLs and
shows each answer to Answered.

```go
var (
    config session.Config    // the store, the sender and the handler
    store  credentials.Store // the database of the core
)

config.Answered = credentials.Answered(store)
caller := credentials.NewCaller(session.New(config), store)

fmt.Printf("%T\n", caller) // give it to the Command server
```

Output:

```text
*credentials.Caller
```

## Reference

| Name | What it is |
| --- | --- |
| [`Answered`](https://pkg.go.dev/github.com/evcorehq/ocpp16/credentials#Answered) | Answered returns the session.AnsweredFunc that ends each change in store with the answer of the Charge Point: |
| [`Caller`](https://pkg.go.dev/github.com/evcorehq/ocpp16/credentials#Caller) | Caller sends each CALL through a Sender. |
| [`NewCaller`](https://pkg.go.dev/github.com/evcorehq/ocpp16/credentials#NewCaller) | NewCaller returns a Caller that sends through next. |
| [`Sender`](https://pkg.go.dev/github.com/evcorehq/ocpp16/credentials#Sender) | Sender sends a CALL to a Charge Point and waits for its answer. |
| [`Store`](https://pkg.go.dev/github.com/evcorehq/ocpp16/credentials#Store) | Store keeps the password hash and the security profile of each Charge Point, with the changes that are still open. |
| [`ErrInvalidValue`](https://pkg.go.dev/github.com/evcorehq/ocpp16/credentials#ErrInvalidValue) | ErrInvalidValue reports a value that the spec does not allow for AuthorizationKey or SecurityProfile. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16/credentials).
This package is part of [`ocpp16`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Answered]: https://pkg.go.dev/github.com/evcorehq/ocpp16/credentials#Answered
[Caller]: https://pkg.go.dev/github.com/evcorehq/ocpp16/credentials#Caller
[Store]: https://pkg.go.dev/github.com/evcorehq/ocpp16/credentials#Store
