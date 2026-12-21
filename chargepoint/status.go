package chargepoint

import (
	"time"

	"github.com/evcorehq/ocpp16messages/statusnotification"
)

// StatusReport is a StatusNotification.req as the Central System received
// it (OCPP 1.6, section 4.9).
type StatusReport struct {
	// Request is the StatusNotification.req, with its status, errorCode,
	// info, vendorId and vendorErrorCode as the Charge Point reported them.
	Request statusnotification.Req
	// ReceivedAt is the time the Central System received the request.
	ReceivedAt time.Time
}

// ReportedAt returns the time of the report: the timestamp of the request
// when it has one (section 6.47), and ReceivedAt when it has none.
func (r StatusReport) ReportedAt() time.Time {
	if timestamp := r.Request.Timestamp(); timestamp != nil {
		return timestamp.Value()
	}

	return r.ReceivedAt
}
