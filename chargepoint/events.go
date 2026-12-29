package chargepoint

import (
	"time"

	"github.com/evcorehq/ocpp16messages/bootnotification"
	"github.com/evcorehq/ocpp16messages/datatransfer"
	"github.com/evcorehq/ocpp16messages/metervalues"
	"github.com/evcorehq/ocpp16messages/statusnotification"
)

// Booted is the event of a BootNotification that the Central System
// answered (OCPP 1.6, section 4.2).
type Booted struct {
	// Identity is the identity of the Charge Point.
	Identity Identity
	// Request is the BootNotification.req of the Charge Point.
	Request bootnotification.Req
	// Response is the BootNotification.conf of the Central System, with
	// its status, currentTime and interval.
	Response bootnotification.Conf
}

// EventName returns "ChargePointBooted".
func (Booted) EventName() string {
	return "ChargePointBooted"
}

// StatusReported is the event of a StatusNotification.req of the Charge
// Point (OCPP 1.6, section 4.9). Every report gives the event, also when the
// status stays the same. A report that is older than the kept one gives it
// too, and the Charge Point still keeps the newer one.
type StatusReported struct {
	// Identity is the identity of the Charge Point.
	Identity Identity
	// Request is the StatusNotification.req of the Charge Point.
	Request statusnotification.Req
	// ReceivedAt is the time the Central System received the request.
	ReceivedAt time.Time
}

// EventName returns "ChargePointStatusReported".
func (StatusReported) EventName() string {
	return "ChargePointStatusReported"
}

// MeterValuesRecorded is the event of a MeterValues.req that the Central
// System records on the Charge Point, not on a transaction (OCPP 1.6,
// section 4.7).
type MeterValuesRecorded struct {
	// Identity is the identity of the Charge Point.
	Identity Identity
	// Request is the MeterValues.req of the Charge Point.
	Request metervalues.Req
}

// EventName returns "ChargePointMeterValuesRecorded".
func (MeterValuesRecorded) EventName() string {
	return "ChargePointMeterValuesRecorded"
}

// DataTransferred is the event of a DataTransfer.req of a Charge Point and
// the DataTransfer.conf of the Central System (OCPP 1.6, section 4.3).
//
// The engine passes the data through untouched: vendorId, messageId and
// data are as the Charge Point sent them, and the meaning of the exchange
// is a matter for the CSMS (section 4.3). The Charge Point aggregate keeps
// no state for it.
type DataTransferred struct {
	// Identity is the identity of the Charge Point.
	Identity Identity
	// Request is the DataTransfer.req of the Charge Point.
	Request datatransfer.Req
	// Response is the DataTransfer.conf of the Central System.
	Response datatransfer.Conf
}

// EventName returns "ChargePointDataTransferred".
func (DataTransferred) EventName() string {
	return "ChargePointDataTransferred"
}
