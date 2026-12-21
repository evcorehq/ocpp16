// Package outbound builds the CALLs of the Core operations that the Central
// System initiates, and reads the answers of the Charge Point.
//
// OCPP 1.6 chapter 5 lists the operations that the Central System
// initiates. The Core profile (section 3.3, Table 2) holds nine of them:
// ChangeAvailability, ChangeConfiguration, ClearCache, DataTransfer,
// GetConfiguration, RemoteStartTransaction, RemoteStopTransaction, Reset and
// UnlockConnector.
//
// The caller builds the request with its constructor in
// github.com/evcorehq/ocpp16messages, and [NewCall] turns it into an OCPP-J
// Call with the Action of the request (OCPP-J 1.6, section 4.2.1). The
// caller picks the UniqueId: it must differ from every UniqueId it used
// before for a CALL on the same connection (OCPP-J 1.6, section 4.1.4).
//
// The CALLRESULT that answers the Call does not carry the Action (OCPP-J
// 1.6, section 4.2.2). The caller remembers the Action of each pending
// CALL, and [DecodeConf] reads the Payload as the confirmation of that
// Action, with the strict checks of github.com/evcorehq/ocpp16j.
//
// The package keeps no state, opens no connection and never panics, logs
// or exits.
package outbound
