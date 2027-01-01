// Package chargepoint holds the Charge Point aggregate of the OCPP 1.6
// engine.
//
// OCPP 1.6 calls the station a Charge Point (section 1). This package keeps
// the protocol state that a Charge Point reports to the Central System, and
// nothing that belongs to a CSMS, such as its owner or its location.
//
// The aggregate holds:
//
//   - the Charge Point identity, its registration status (section 7.38) and
//     its last BootNotification.req (section 4.2), from [ChargePoint.Boot];
//   - the last StatusNotification.req of each connector, with its status
//     and error fields as reported (section 4.9), from
//     [ChargePoint.ReportStatus];
//   - the newest MeterValue of each connector outside a transaction
//     (section 4.7), from [ChargePoint.RecordMeterValues].
//
// The last StatusNotification.req that arrived counts, because a Charge Point
// sends them in order (section 4.9). An older MeterValue never replaces a newer
// one. DataTransfer
// (section 4.3) changes no state: [DataTransferred] carries the request and
// the response untouched to the Events API. The same goes for the progress
// reports of sections 4.4 and 4.5: [DiagnosticsStatusReported] and
// [FirmwareStatusReported].
// [Connected] and [Disconnected] carry its WebSocket connection there, and
// [CallRefused] a Call that got a CallError.
//
// Each change returns its domain events, which the store saves with the
// aggregate (package store). The event names start with "ChargePoint".
//
// The package imports only the standard library and the OCPP 1.6 primitive
// libraries.
package chargepoint
