package chargepoint

import (
	"github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification"
	"github.com/evcorehq/ocpp16messages/firmwarestatusnotification"
)

// DiagnosticsStatusReported is the event of a
// DiagnosticsStatusNotification.req: the progress of a diagnostics upload
// (OCPP 1.6, section 4.4). The Charge Point aggregate keeps no state for it.
type DiagnosticsStatusReported struct {
	// Identity is the identity of the Charge Point.
	Identity Identity
	// Request is the DiagnosticsStatusNotification.req of the Charge Point.
	Request diagnosticsstatusnotification.Req
}

// EventName returns "ChargePointDiagnosticsStatusReported".
func (DiagnosticsStatusReported) EventName() string {
	return "ChargePointDiagnosticsStatusReported"
}

// FirmwareStatusReported is the event of a FirmwareStatusNotification.req:
// the progress of a firmware update (OCPP 1.6, section 4.5). The Charge
// Point aggregate keeps no state for it.
type FirmwareStatusReported struct {
	// Identity is the identity of the Charge Point.
	Identity Identity
	// Request is the FirmwareStatusNotification.req of the Charge Point.
	Request firmwarestatusnotification.Req
}

// EventName returns "ChargePointFirmwareStatusReported".
func (FirmwareStatusReported) EventName() string {
	return "ChargePointFirmwareStatusReported"
}
