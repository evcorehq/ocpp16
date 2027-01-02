# outbound

```go
import "github.com/evcorehq/ocpp16/outbound"
```

Package outbound builds the CALLs of the operations that the Central System
initiates, and reads the answers of the Charge Point.

OCPP 1.6 chapter 5 lists the operations that the Central System initiates. The
package holds those of the six feature profiles (section 3.3, Table 2):

- Core: ChangeAvailability, ChangeConfiguration, ClearCache, DataTransfer,
  GetConfiguration, RemoteStartTransaction, RemoteStopTransaction, Reset and
  UnlockConnector.
- Firmware Management: GetDiagnostics and UpdateFirmware.
- Local Auth List Management: GetLocalListVersion and SendLocalList.
- Reservation: CancelReservation and ReserveNow.
- Smart Charging: ClearChargingProfile, GetCompositeSchedule and
  SetChargingProfile.
- Remote Trigger: TriggerMessage.

It also holds the seven operations of the OCPP 1.6 Security Whitepaper:
CertificateSigned, DeleteCertificate, ExtendedTriggerMessage,
GetInstalledCertificateIds, GetLog, InstallCertificate and SignedUpdateFirmware.

The caller builds the request with its constructor in
github.com/evcorehq/ocpp16messages, and [NewCall] turns it into an OCPP-J Call
with the Action of the request (OCPP-J 1.6, section 4.2.1). The caller picks the
UniqueId: it must differ from every UniqueId it used before for a CALL on the
same connection (OCPP-J 1.6, section 4.1.4). NewCall also refuses a charging
profile that the Central System must not send, with [ErrInvalidRequest] (OCPP
1.6, sections 3.13.1 and 5.16), and a SignedUpdateFirmware.req without a signing
certificate or a signature. It refuses a certificate that is not PEM encoded too
(Security Whitepaper, A00.FR.507), a signature that is not base64 encoded, and a
location without the scheme of a URI (OCPP 1.6, sections 6.25 and 6.55, and
Security Whitepaper, sections 6.9 and 6.14). It does not check the rest of the
location.

The CALLRESULT that answers the Call does not carry the Action (OCPP-J 1.6,
section 4.2.2). The caller remembers the Action of each pending CALL, and
[DecodeConf] reads the Payload as the confirmation of that Action, with the
strict checks of github.com/evcorehq/ocpp16j.

The package keeps no state, opens no connection and never panics, logs or exits.

## Example

The Central System asks a Charge Point for a hard reset (OCPP 1.6, section 5.14)
and reads its answer.

```go
request, err := reset.NewReq(reset.ReqFields{Type: types.ResetTypeHard})
if err != nil {
    fmt.Println(err)

    return
}

uniqueId, err := ocpp16j.NewUniqueId("19223201")
if err != nil {
    fmt.Println(err)

    return
}

call, err := outbound.NewCall(uniqueId, request)
if err != nil {
    fmt.Println(err)

    return
}

text, err := json.Marshal(call)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println(string(text))

// The Charge Point answers [3,"19223201",{"status":"Accepted"}]. The
// CALLRESULT has no Action, so the caller names the one it sent.
conf, err := outbound.DecodeConf(
    call.Action(),
    json.RawMessage(`{"status":"Accepted"}`),
)
if err != nil {
    fmt.Println(err)

    return
}

if answer, ok := conf.(reset.Conf); ok {
    fmt.Println(answer.Status())
}
```

Output:

```text
[2,"19223201","Reset",{"type":"Hard"}]
Accepted
```

## Reference

| Name | What it is |
| --- | --- |
| [`CheckCall`](https://pkg.go.dev/github.com/evcorehq/ocpp16/outbound#CheckCall) | CheckCall returns an error when the Central System must not send call, a Call that another program built. |
| [`DecodeConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16/outbound#DecodeConf) | DecodeConf returns the confirmation in payload, the Payload of the CALLRESULT that answers a Call with the given Action. |
| [`NewCall`](https://pkg.go.dev/github.com/evcorehq/ocpp16/outbound#NewCall) | NewCall returns the Call that sends request with the given UniqueId. |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp16/outbound#Request) | Request is the request of an operation that the Central System initiates (OCPP 1.6, chapter 5, and the OCPP 1.6 Security Whitepaper). |
| [`ErrInvalidRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp16/outbound#ErrInvalidRequest) | ErrInvalidRequest is returned by NewCall and CheckCall for a request that breaks a rule that OCPP 1.6 gives to the Central System, beyond the fields of the message. |
| [`ErrUnsupportedAction`](https://pkg.go.dev/github.com/evcorehq/ocpp16/outbound#ErrUnsupportedAction) | ErrUnsupportedAction is returned by DecodeConf and CheckCall for an Action that is not one of the operations of Request, and by NewCall for a request type that has no Action here. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16/outbound).
This package is part of [`ocpp16`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[DecodeConf]: https://pkg.go.dev/github.com/evcorehq/ocpp16/outbound#DecodeConf
[ErrInvalidRequest]: https://pkg.go.dev/github.com/evcorehq/ocpp16/outbound#ErrInvalidRequest
[NewCall]: https://pkg.go.dev/github.com/evcorehq/ocpp16/outbound#NewCall
