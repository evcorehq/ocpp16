package decider

import (
	"context"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16messages/authorize"
	"github.com/evcorehq/ocpp16messages/bootnotification"
	"github.com/evcorehq/ocpp16messages/datatransfer"
	"github.com/evcorehq/ocpp16messages/starttransaction"
	"github.com/evcorehq/ocpp16messages/stoptransaction"
	types "github.com/evcorehq/ocpp16types"
)

// Decider gives the business answers of the CSMS.
//
// Each method returns an error when the CSMS gives no answer, for example
// when ctx ends. The engine then sends the spec fallback (ADR 0017 in
// evcorehq/ocpp).
//
// Every method must return as soon as ctx ends. The engine gives the
// Decider a deadline below the Charge Point's own timeout; a method that
// ignores ctx holds the answer past it, and the Charge Point never gets it.
type Decider interface {
	// BootNotification answers a BootNotification.req (OCPP 1.6,
	// section 4.2). The engine uses the status and the interval of the
	// answer, and sets currentTime from its own clock.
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
	// StartTransaction gives the idTagInfo of a StartTransaction.req (OCPP
	// 1.6, section 4.8). The engine issues the transactionId.
	StartTransaction(
		ctx context.Context,
		chargePoint chargepoint.Identity,
		request starttransaction.Req,
	) (types.IdTagInfo, error)
	// StopTransaction gives the idTagInfo of a StopTransaction.req that
	// carries an idTag (OCPP 1.6, section 4.10). The engine does not call
	// it for a request without an idTag.
	StopTransaction(
		ctx context.Context,
		chargePoint chargepoint.Identity,
		request stoptransaction.Req,
	) (types.IdTagInfo, error)
	// DataTransfer answers a DataTransfer.req of the Charge Point (OCPP 1.6,
	// section 4.3). The engine passes the request and the answer through
	// untouched.
	DataTransfer(
		ctx context.Context,
		chargePoint chargepoint.Identity,
		request datatransfer.Req,
	) (datatransfer.Conf, error)
}
