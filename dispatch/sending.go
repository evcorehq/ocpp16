package dispatch

import (
	"context"
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16j"
	types "github.com/evcorehq/ocpp16types"
)

// ErrNotAccepted reports a CALL that the Central System may not send, because
// it has not accepted the Charge Point (OCPP 1.6, section 4.2).
var ErrNotAccepted = errors.New(
	"dispatch: the Central System has not accepted the Charge Point",
)

// Sending refuses a CALL of the Central System that the registration status of
// the Charge Point does not allow, with [ErrNotAccepted]: every CALL in status
// Rejected, and RemoteStartTransaction and RemoteStopTransaction in status
// Pending (OCPP 1.6, section 4.2).
//
// The rules for the content of a request are in package outbound.
//
// Call it before the CALL is sent, while no CALL of the same Charge Point is
// handled.
func (d *Dispatcher) Sending(
	ctx context.Context,
	identity chargepoint.Identity,
	call ocpp16j.Call,
) error {
	chargePoint, err := d.chargePoint(ctx, identity)
	if err != nil {
		return err
	}

	if !mayReceive(chargePoint.RegistrationStatus(), call.Action()) {
		return fmt.Errorf("%w: %s", ErrNotAccepted, call.Action())
	}

	return nil
}

// mayReceive reports whether the Central System may send a CALL with the Action
// to a Charge Point with the registration status (section 4.2). While Rejected,
// "the Central System SHOULD NOT initiate any" message. While Pending,
// RemoteStartTransaction.req and RemoteStopTransaction.req are not allowed.
func mayReceive(status types.RegistrationStatus, action ocpp16j.Action) bool {
	//nolint:exhaustive // Every other status allows every CALL.
	switch status {
	case types.RegistrationStatusRejected:
		return false
	case types.RegistrationStatusPending:
		return action != ocpp16j.ActionRemoteStartTransaction &&
			action != ocpp16j.ActionRemoteStopTransaction
	default:
		return true
	}
}
