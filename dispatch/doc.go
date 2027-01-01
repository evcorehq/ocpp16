// Package dispatch answers the operations that a Charge Point initiates.
//
// OCPP 1.6 chapter 4 lists ten of them. The Core profile (section 3.3, Table 2)
// holds eight: Authorize, BootNotification, DataTransfer, Heartbeat,
// MeterValues, StartTransaction, StatusNotification and StopTransaction. The
// Firmware Management profile holds DiagnosticsStatusNotification and
// FirmwareStatusNotification. The OCPP 1.6 Security Whitepaper adds
// LogStatusNotification, SecurityEventNotification, SignCertificate and
// SignedFirmwareStatusNotification.
//
// [Dispatcher.HandleCall] takes one OCPP-J Call of a Charge Point and returns
// the message that answers it: a CallResult with the .conf of the Action, or a
// CallError (OCPP-J 1.6, section 4.2). It reads the Payload with the strict
// checks of github.com/evcorehq/ocpp16j, calls the handler of the Action, which
// applies the domain and asks the CSMS through the Decider where the answer is
// a business answer, and saves the new state with its events in the store.
//
// # CallError
//
// A CallError answers a Call that the Central System cannot handle (OCPP-J 1.6,
// section 4.2.3, Table 7; errata v1.0, item 3.2):
//
//   - An Action that is not one of the 28 Actions of OCPP 1.6 or of the 11 of
//     the Security Whitepaper: NotImplemented, "Requested Action is not known
//     by receiver".
//   - An Action of OCPP 1.6 that the Central System initiates: NotSupported,
//     "Requested Action is recognized but not supported by the receiver".
//   - A Payload that breaks a rule: the ErrorCode that ocpp16j names for the
//     first fault, one of FormationViolation, OccurenceConstraintViolation,
//     TypeConstraintViolation and PropertyConstraintViolation.
//   - No answer from the Decider where the spec defines no fallback, or a fault
//     of the store: InternalError, "An internal error occurred and the receiver
//     was not able to process the requested Action successfully".
//
// The Charge Point can discard a message that gets a CallError. So for the
// first three, the Dispatcher saves a [chargepoint.CallRefused] event with the
// Payload, and the CSMS can still find what the message reported.
//
// # The Decider fallback
//
// When the Decider gives no answer within [DeciderTimeout], or no Decider is
// set, the Dispatcher sends the answer the spec defines for that message, and
// CALLERROR InternalError where the spec defines none ([ADR 0017] in
// evcorehq/ocpp). An answer that breaks a rule of the spec, such as one without
// a status, counts as no answer. The Dispatcher never invents a business
// answer:
//
//   - BootNotification: status Pending with the interval [BootRetryInterval].
//     Pending means the Central System is not yet ready to accept the Charge
//     Point (OCPP 1.6, section 7.38).
//   - StartTransaction: CALLERROR InternalError. The Charge Point retries a
//     transaction message (OCPP 1.6, section 3.7.1).
//   - StopTransaction: a conf without idTagInfo. The stop is recorded, because
//     the Central System cannot prevent it, and the information about the idTag
//     is optional (section 4.10).
//   - Authorize and DataTransfer: CALLERROR InternalError. A DataTransfer.conf
//     with status UnknownVendorId and data counts as no answer (section
//     4.3).
//   - SignCertificate: status Rejected (OCPP 1.6 Security Whitepaper,
//     A02.FR.12).
//
// One case is not a fallback: with no Decider set, the Central System
// implements no vendorId, so DataTransfer gets status UnknownVendorId, as
// section 4.3 says for a recipient "that has no implementation for the specific
// vendorId".
//
// [Dispatcher.HandleCall] returns the error of the Decider next to the
// fallback, so that the caller can log it.
//
// # A Charge Point that is not accepted
//
// A Charge Point with the status Pending or Rejected may send only a
// BootNotification.req and, in status Pending, a message that a
// TriggerMessage.req or an ExtendedTriggerMessage.req asked for (section 4.2).
// [Dispatcher.HandleCall] answers every other message with CALLERROR
// SecurityError (OCPP-J errata v1.0, item 3.8). [Dispatcher.Sending] notes the
// message that a CALL asks for, so call it before the CALL goes out.
// [Dispatcher.Answered] notes that the Charge Point accepted the CALL, so call
// it with each answer. The Charge Point may send the message from then on, and
// no more often than the CALL asks for. [Dispatcher.Discard] ends the note of a
// CALL that never went out. The store must keep
// [chargepoint.ChargePoint.Triggered] with the Charge Point.
//
// # CALLs of the Central System
//
// [Dispatcher.Sending] refuses a CALL of the Central System that the
// registration status of the Charge Point does not allow (section 4.2), with
// [ErrNotAccepted], and a TriggerMessage for a BootNotification of a Charge
// Point that it accepted, with [ErrBootTriggered] (section 5.17, errata v4.0,
// item 3.40).
//
// The package keeps no state of its own, opens no connection and never panics,
// logs or exits.
//
// [ADR 0017]: https://github.com/evcorehq/ocpp/blob/main/docs/adr/0017-decider-fallback-per-message.md
package dispatch
