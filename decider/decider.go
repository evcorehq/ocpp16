package decider

import (
	"context"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16messages/authorize"
	"github.com/evcorehq/ocpp16messages/bootnotification"
)

// Decider gives the business answers of the CSMS.
//
// Each method returns an error when the CSMS gives no answer, for example
// when ctx ends. The engine then sends the spec fallback.
type Decider interface {
	// BootNotification answers a BootNotification.req (OCPP 1.6,
	// section 4.2).
	BootNotification(
		ctx context.Context,
		chargePoint chargepoint.Identity,
		request bootnotification.Req,
	) (bootnotification.Conf, error)
	// Authorize answers an Authorize.req (OCPP 1.6, section 4.1).
	Authorize(
		ctx context.Context,
		chargePoint chargepoint.Identity,
		request authorize.Req,
	) (authorize.Conf, error)
}
