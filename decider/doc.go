// Package decider holds the Decider port of the OCPP 1.6 engine.
//
// Some answers of a Central System are business answers: whether a Charge Point
// is accepted, whether an idTag may charge. The engine never decides them. It
// asks the CSMS through the Decider, which the CSMS implements as a gRPC
// service ([ADR 0016] in evcorehq/ocpp).
//
// When the Decider does not answer in time, the engine sends the answer the
// spec defines for that message ([ADR 0017] in evcorehq/ocpp), and CALLERROR
// InternalError where the spec defines none (OCPP-J 1.6, section 4.2.3). For
// BootNotification that is status Pending with a retry interval (OCPP 1.6,
// section 7.38), and for SignCertificate status Rejected (OCPP 1.6 Security
// Whitepaper, A02.FR.12). Transaction messages get CALLERROR InternalError, and
// the Charge Point retries (OCPP 1.6, section 3.7.1).
//
// The Decider has one method per operation that needs a business answer:
// BootNotification, Authorize, StartTransaction, StopTransaction and
// DataTransfer of the Core profile, and SignCertificate of the OCPP 1.6
// Security Whitepaper. Each one takes the request of ocpp16messages. The engine
// fills the values that are not business answers itself: currentTime and
// transactionId.
//
// [ADR 0016]: https://github.com/evcorehq/ocpp/blob/main/docs/adr/0016-decider-is-a-csms-service.md
// [ADR 0017]: https://github.com/evcorehq/ocpp/blob/main/docs/adr/0017-decider-fallback-per-message.md
package decider
