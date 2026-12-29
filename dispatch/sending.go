package dispatch

import (
	"context"
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16j"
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

	if !chargePoint.MayReceive(call.Action()) {
		return fmt.Errorf("%w: %s", ErrNotAccepted, call.Action())
	}

	return nil
}
