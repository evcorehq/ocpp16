# chargepoint

```go
import "github.com/evcorehq/ocpp16/chargepoint"
```

Package chargepoint holds the Charge Point aggregate of the OCPP 1.6 engine.

OCPP 1.6 calls the station a Charge Point (section 1). This package keeps the
protocol state that a Charge Point reports to the Central System, and nothing
that belongs to a CSMS, such as its owner or its location.

The aggregate holds:

- the Charge Point identity, its registration status (section 7.38) and its last
  BootNotification.req (section 4.2), from [ChargePoint.Boot];
- the last StatusNotification.req of each connector, with its status and error
  fields as reported (section 4.9), from [ChargePoint.ReportStatus];
- the newest MeterValue of each connector outside a transaction (section 4.7),
  from [ChargePoint.RecordMeterValues].

The last StatusNotification.req that arrived counts, because a Charge Point
sends them in order (section 4.9). An older MeterValue never replaces a newer
one. DataTransfer (section 4.3) changes no state: [DataTransferred] carries the
request and the response untouched to the Events API. The same goes for the
progress reports of sections 4.4 and 4.5: [DiagnosticsStatusReported] and
[FirmwareStatusReported]. [Connected] and [Disconnected] carry its WebSocket
connection there, and [CallRefused] a Call that got a CallError.

Each change returns its domain events, which the store saves with the aggregate
(package store). The event names start with "ChargePoint".

The package imports only the standard library and the OCPP 1.6 primitive
libraries.

## Example

A Charge Point sends BootNotification.req, and the Central System accepts it
with a heartbeat interval of 300 seconds.

```go
const heartbeatSeconds = 300

vendor, err := types.NewCiString20Type("VendorX")
if err != nil {
    fmt.Println(err)

    return
}

model, err := types.NewCiString20Type("ModelY")
if err != nil {
    fmt.Println(err)

    return
}

request := bootnotification.NewReq(bootnotification.ReqFields{
    ChargeBoxSerialNumber:   nil,
    ChargePointModel:        model,
    ChargePointSerialNumber: nil,
    ChargePointVendor:       vendor,
    FirmwareVersion:         nil,
    Iccid:                   nil,
    Imsi:                    nil,
    MeterSerialNumber:       nil,
    MeterType:               nil,
})

currentTime, err := types.NewDateTime("2026-12-21T10:00:00Z")
if err != nil {
    fmt.Println(err)

    return
}

interval, err := types.NewInteger(heartbeatSeconds)
if err != nil {
    fmt.Println(err)

    return
}

response, err := bootnotification.NewConf(bootnotification.ConfFields{
    CurrentTime: currentTime,
    Interval:    interval,
    Status:      types.RegistrationStatusAccepted,
})
if err != nil {
    fmt.Println(err)

    return
}

chargePoint, event, err := chargepoint.New("CP001").Boot(request, response)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println(chargePoint.RegistrationStatus())
fmt.Println(event.EventName(), event.Response.Interval())
```

Output:

```text
Accepted
ChargePointBooted 300
```

## Reference

| Name | What it is |
| --- | --- |
| [`Booted`](https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#Booted) | Booted is the event of a BootNotification that the Central System answered (OCPP 1.6, section 4.2). |
| [`CallRefused`](https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#CallRefused) | CallRefused is the event of a Call that the Central System answered with a CallError, because its Payload breaks a rule or because the Central System does not handle its Action (OCPP-J 1.6, section 4.2.3). |
| [`ChargePoint`](https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#ChargePoint) | ChargePoint is the Charge Point aggregate. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#New) | New returns a Charge Point that has not sent a BootNotification yet. |
| [`Connected`](https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#Connected) | Connected is the event of a Charge Point that opened its WebSocket connection (OCPP-J 1.6, section 3). |
| [`DataTransferred`](https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#DataTransferred) | DataTransferred is the event of a DataTransfer.req of a Charge Point and the DataTransfer.conf of the Central System (OCPP 1.6, section 4.3). |
| [`DiagnosticsStatusReported`](https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#DiagnosticsStatusReported) | DiagnosticsStatusReported is the event of a DiagnosticsStatusNotification.req: the progress of a diagnostics upload (OCPP 1.6, section 4.4). |
| [`Disconnected`](https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#Disconnected) | Disconnected is the event of a Charge Point whose WebSocket connection closed. |
| [`FirmwareStatusReported`](https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#FirmwareStatusReported) | FirmwareStatusReported is the event of a FirmwareStatusNotification.req: the progress of a firmware update (OCPP 1.6, section 4.5). |
| [`Identity`](https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#Identity) | Identity is the identity of a Charge Point: the last segment of the URL path of its connection (OCPP-J 1.6, section 3.1.1). |
| [`Instruction`](https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#Instruction) | Instruction is a message that the Central System told the Charge Point to send before or while its registration status is Pending (OCPP 1.6, section 4.2). |
| [`LogStatusReported`](https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#LogStatusReported) | LogStatusReported is the event of a LogStatusNotification.req: the progress of a log upload (OCPP 1.6 Security Whitepaper, use case N01). |
| [`Message`](https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#Message) | Message is what decides whether a pending Charge Point may send a message. |
| [`MeterValuesRecorded`](https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#MeterValuesRecorded) | MeterValuesRecorded is the event of a MeterValues.req that the Central System records on the Charge Point, not on a transaction (OCPP 1.6, section 4.7). |
| [`SecurityEventReported`](https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#SecurityEventReported) | SecurityEventReported is the event of a SecurityEventNotification.req: a critical security event on the Charge Point (OCPP 1.6 Security Whitepaper, use case A04). |
| [`SignedFirmwareStatusReported`](https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#SignedFirmwareStatusReported) | SignedFirmwareStatusReported is the event of a SignedFirmwareStatusNotification.req: the progress of a signed firmware update (OCPP 1.6 Security Whitepaper, use case L01). |
| [`StatusReport`](https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#StatusReport) | StatusReport is a StatusNotification.req as the Central System received it (OCPP 1.6, section 4.9). |
| [`StatusReported`](https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#StatusReported) | StatusReported is the event of a StatusNotification.req of the Charge Point (OCPP 1.6, section 4.9). |
| [`ErrInvalidRegistrationStatus`](https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#ErrInvalidRegistrationStatus) | ErrInvalidRegistrationStatus is returned when a registration status is not one of the values of OCPP 1.6, section 7.38. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint).
This package is part of [`ocpp16`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[CallRefused]: https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#CallRefused
[ChargePoint.Boot]: https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#ChargePoint.Boot
[ChargePoint.RecordMeterValues]: https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#ChargePoint.RecordMeterValues
[ChargePoint.ReportStatus]: https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#ChargePoint.ReportStatus
[Connected]: https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#Connected
[DataTransferred]: https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#DataTransferred
[DiagnosticsStatusReported]: https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#DiagnosticsStatusReported
[Disconnected]: https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#Disconnected
[FirmwareStatusReported]: https://pkg.go.dev/github.com/evcorehq/ocpp16/chargepoint#FirmwareStatusReported
