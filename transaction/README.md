# transaction

```go
import "github.com/evcorehq/ocpp16/transaction"
```

Package transaction holds the transaction aggregate of the OCPP 1.6 engine.

A transaction is the part of the charging process that the Charge Point reports
with StartTransaction (OCPP 1.6, section 4.8) and StopTransaction (section
4.10). Section 3.6 explains how it relates to the energy transfer period. The
Central System gives each transaction its transactionId in
StartTransaction.conf.

Proposal: the aggregate holds, keyed by the Charge Point identity and the
transactionId:

- the StartTransaction.req and the StartTransaction.conf, with the transactionId
  and the idTagInfo that the Central System gave ([Start]);
- every MeterValue of the MeterValues.req of the transaction, as reported
  (section 4.7, [Transaction.RecordMeterValues]);
- the StopTransaction.req, with its transactionData (section 4.10,
  [Transaction.Stop]).

It stores the idTag and the idTagInfo as reported protocol state, never as an
authorization list: whether an idTag may charge is a business answer of the
CSMS.

The store gives each new transaction its transactionId
(store.Transactions.NextTransactionId). A message with a transactionId the
Central System never gave, such as -1 (errata v4.0, item 3.18), finds no
transaction: the dispatch answers it as if the transactionId were valid, and
records its meter values on the Charge Point.

[Value] reads a sampled value as a decimal (section 7.43). The aggregate keeps
the value as reported, so nothing is lost when it is not a number.

The event names start with "Transaction".

The package imports only the standard library, the OCPP 1.6 primitive libraries
and the other domain packages of this module.

## Example

A Charge Point sends StartTransaction.req. The Central System answers with a
transactionId, which a real Central System takes from
store.Transactions.NextTransactionId.

```go
const first, meter = 1, 0

// The first connector, and the first transactionId of the store.
one, err := types.NewInteger(first)
if err != nil {
    fmt.Println(err)

    return
}

meterStart, err := types.NewInteger(meter)
if err != nil {
    fmt.Println(err)

    return
}

tag, err := types.NewCiString20Type("TAG001")
if err != nil {
    fmt.Println(err)

    return
}

timestamp, err := types.NewDateTime("2026-12-21T10:00:00Z")
if err != nil {
    fmt.Println(err)

    return
}

request, err := starttransaction.NewReq(starttransaction.ReqFields{
    ConnectorId:   one,
    IdTag:         types.NewIdToken(tag),
    MeterStart:    meterStart,
    ReservationId: nil,
    Timestamp:     timestamp,
})
if err != nil {
    fmt.Println(err)

    return
}

info, err := types.NewIdTagInfo(types.IdTagInfoFields{
    ExpiryDate:  nil,
    ParentIdTag: nil,
    Status:      types.AuthorizationStatusAccepted,
})
if err != nil {
    fmt.Println(err)

    return
}

response, err := starttransaction.NewConf(starttransaction.ConfFields{
    IdTagInfo:     info,
    TransactionId: one,
})
if err != nil {
    fmt.Println(err)

    return
}

started, event := transaction.Start("CP001", request, response)

fmt.Println(started.TransactionId(), event.EventName())
```

Output:

```text
1 TransactionStarted
```

## Reference

| Name | What it is |
| --- | --- |
| [`Start`](https://pkg.go.dev/github.com/evcorehq/ocpp16/transaction#Start) | Start returns a new transaction from a StartTransaction.req of a Charge Point and the StartTransaction.conf that the Central System answers with (OCPP 1.6, section 4.8), and its event. |
| [`Value`](https://pkg.go.dev/github.com/evcorehq/ocpp16/transaction#Value) | Value returns the number of a sampled value as a decimal. |
| [`MeterValuesRecorded`](https://pkg.go.dev/github.com/evcorehq/ocpp16/transaction#MeterValuesRecorded) | MeterValuesRecorded is the event of a MeterValues.req of a transaction (OCPP 1.6, section 4.7). |
| [`Started`](https://pkg.go.dev/github.com/evcorehq/ocpp16/transaction#Started) | Started is the event of a StartTransaction.req that the Central System answered with a transactionId (OCPP 1.6, section 4.8). |
| [`Stopped`](https://pkg.go.dev/github.com/evcorehq/ocpp16/transaction#Stopped) | Stopped is the event of a StopTransaction.req (OCPP 1.6, section 4.10). |
| [`Transaction`](https://pkg.go.dev/github.com/evcorehq/ocpp16/transaction#Transaction) | Transaction is the transaction aggregate. |
| [`ErrStopped`](https://pkg.go.dev/github.com/evcorehq/ocpp16/transaction#ErrStopped) | ErrStopped is returned when a transaction that has stopped gets a second StopTransaction.req. |
| [`ErrTransactionIdMismatch`](https://pkg.go.dev/github.com/evcorehq/ocpp16/transaction#ErrTransactionIdMismatch) | ErrTransactionIdMismatch is returned when a StopTransaction.req or a MeterValues.req names another transactionId, or none. |
| [`ErrSignedData`](https://pkg.go.dev/github.com/evcorehq/ocpp16/transaction#ErrSignedData) | ErrSignedData is returned by Value for a sampled value in the format SignedData, which is not a number (OCPP 1.6, section 7.49). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16/transaction).
This package is part of [`ocpp16`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Start]: https://pkg.go.dev/github.com/evcorehq/ocpp16/transaction#Start
[Transaction.RecordMeterValues]: https://pkg.go.dev/github.com/evcorehq/ocpp16/transaction#Transaction.RecordMeterValues
[Transaction.Stop]: https://pkg.go.dev/github.com/evcorehq/ocpp16/transaction#Transaction.Stop
[Value]: https://pkg.go.dev/github.com/evcorehq/ocpp16/transaction#Value
