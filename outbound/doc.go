// Package outbound builds the CALLs of the operations that the Central
// System initiates, and reads the answers of the Charge Point.
//
// OCPP 1.6 chapter 5 lists the operations that the Central System
// initiates. The package holds those of the six feature profiles (section 3.3,
// Table 2):
//
//   - Core: ChangeAvailability, ChangeConfiguration, ClearCache,
//     DataTransfer, GetConfiguration, RemoteStartTransaction,
//     RemoteStopTransaction, Reset and UnlockConnector.
//   - Firmware Management: GetDiagnostics and UpdateFirmware.
//   - Local Auth List Management: GetLocalListVersion and SendLocalList.
//   - Reservation: CancelReservation and ReserveNow.
//   - Smart Charging: ClearChargingProfile, GetCompositeSchedule and
//     SetChargingProfile.
//   - Remote Trigger: TriggerMessage.
//
// It also holds the seven operations of the OCPP 1.6 Security Whitepaper:
// CertificateSigned, DeleteCertificate, ExtendedTriggerMessage,
// GetInstalledCertificateIds, GetLog, InstallCertificate and
// SignedUpdateFirmware.
//
// The caller builds the request with its constructor in
// github.com/evcorehq/ocpp16messages, and [NewCall] turns it into an OCPP-J
// Call with the Action of the request (OCPP-J 1.6, section 4.2.1). The
// caller picks the UniqueId: it must differ from every UniqueId it used
// before for a CALL on the same connection (OCPP-J 1.6, section 4.1.4).
// NewCall also refuses a charging profile that the Central System must not
// send, with [ErrInvalidRequest] (OCPP 1.6, sections 3.13.1 and 5.16), and a
// SignedUpdateFirmware.req without a signing certificate or a signature. It
// refuses a certificate that is not PEM encoded too (Security Whitepaper,
// A00.FR.507), a signature that is not base64 encoded, and a location without
// the scheme of a URI (OCPP 1.6, sections 6.25 and 6.55, and Security
// Whitepaper, sections 6.9 and 6.14). It does not check the rest of the
// location.
//
// The CALLRESULT that answers the Call does not carry the Action (OCPP-J
// 1.6, section 4.2.2). The caller remembers the Action of each pending
// CALL, and [DecodeConf] reads the Payload as the confirmation of that
// Action, with the strict checks of github.com/evcorehq/ocpp16j.
//
// The package keeps no state, opens no connection and never panics, logs
// or exits.
package outbound
