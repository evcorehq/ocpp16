package chargepoint

import (
	"github.com/evcorehq/ocpp16messages/logstatusnotification"
	"github.com/evcorehq/ocpp16messages/securityeventnotification"
	"github.com/evcorehq/ocpp16messages/signedfirmwarestatusnotification"
)

// SecurityEventReported is the event of a SecurityEventNotification.req: a
// critical security event on the Charge Point (OCPP 1.6 Security Whitepaper,
// use case A04). The Charge Point aggregate keeps no state for it.
type SecurityEventReported struct {
	// Identity is the identity of the Charge Point.
	Identity Identity
	// Request is the SecurityEventNotification.req of the Charge Point.
	Request securityeventnotification.Req
}

// EventName returns "ChargePointSecurityEventReported".
func (SecurityEventReported) EventName() string {
	return "ChargePointSecurityEventReported"
}

// LogStatusReported is the event of a LogStatusNotification.req: the
// progress of a log upload (OCPP 1.6 Security Whitepaper, use case N01). The
// Charge Point aggregate keeps no state for it.
type LogStatusReported struct {
	// Identity is the identity of the Charge Point.
	Identity Identity
	// Request is the LogStatusNotification.req of the Charge Point.
	Request logstatusnotification.Req
}

// EventName returns "ChargePointLogStatusReported".
func (LogStatusReported) EventName() string {
	return "ChargePointLogStatusReported"
}

// SignedFirmwareStatusReported is the event of a
// SignedFirmwareStatusNotification.req: the progress of a signed firmware
// update (OCPP 1.6 Security Whitepaper, use case L01). The Charge Point
// aggregate keeps no state for it.
type SignedFirmwareStatusReported struct {
	// Identity is the identity of the Charge Point.
	Identity Identity
	// Request is the SignedFirmwareStatusNotification.req of the Charge
	// Point.
	Request signedfirmwarestatusnotification.Req
}

// EventName returns "ChargePointSignedFirmwareStatusReported".
func (SignedFirmwareStatusReported) EventName() string {
	return "ChargePointSignedFirmwareStatusReported"
}
