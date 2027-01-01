package dispatch

import (
	"context"
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/triggermessage"
	types "github.com/evcorehq/ocpp16types"
)

// ErrNotAccepted reports a CALL that the Central System may not send, because
// it has not accepted the Charge Point (OCPP 1.6, section 4.2).
var ErrNotAccepted = errors.New(
	"dispatch: the Central System has not accepted the Charge Point",
)

// ErrBootTriggered reports a TriggerMessage.req for a BootNotification.req that
// the Central System may not send, because it has accepted the Charge Point
// (OCPP 1.6, section 5.17, errata v4.0, item 3.40).
var ErrBootTriggered = errors.New(
	"dispatch: the Central System has accepted the Charge Point, so it may " +
		"not trigger a BootNotification",
)

// Sending refuses a CALL of the Central System that the registration status of
// the Charge Point does not allow, with [ErrNotAccepted]: every CALL in status
// Rejected, and RemoteStartTransaction and RemoteStopTransaction in status
// Pending (OCPP 1.6, section 4.2). It refuses a TriggerMessage for a
// BootNotification in status Accepted, with [ErrBootTriggered] (section 5.17,
// errata v4.0, item 3.40).
//
// It lets an ExtendedTriggerMessage for a BootNotification through: the erratum
// names only the TriggerMessage of section 5.17, and the Security Whitepaper
// (section 6.16) sets no such limit.
//
// It notes the message that a TriggerMessage or an ExtendedTriggerMessage asks
// for. In status Pending, HandleCall takes that message (section 4.2) once
// [Dispatcher.Answered] got the answer that accepts the CALL. The status can
// become Pending after the CALL went out, so Sending notes it in every status.
// Call [Dispatcher.Discard] when the CALL never goes out.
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

	status := chargePoint.RegistrationStatus()

	if !mayReceive(status, call.Action()) {
		return fmt.Errorf("%w: %s", ErrNotAccepted, call.Action())
	}

	if status == types.RegistrationStatusAccepted {
		err = checkTrigger(call)
		if err != nil {
			return err
		}
	}

	return d.trigger(ctx, chargePoint, call)
}

// trigger notes the message that call asks the Charge Point for. An
// unanswered instruction of an earlier CALL with the same message ID is over,
// also when call asks for no message.
func (d *Dispatcher) trigger(
	ctx context.Context,
	chargePoint chargepoint.ChargePoint,
	call ocpp16j.Call,
) error {
	instruction, err := askedFor(call)
	if err != nil {
		return err
	}

	chargePoint, changed := chargePoint.Refuse(call.UniqueId().String())
	if instruction.Action != "" {
		chargePoint, changed = chargePoint.Trigger(instruction), true
	}

	return d.saveChanged(ctx)(chargePoint, changed)
}

// checkTrigger refuses a TriggerMessage.req for a BootNotification.req: "Once a
// CSMS has sent a BootNotification.conf message with status registrationStatus
// = Accepted to the Charge Point, then CSMS SHALL not send a TriggerMessage to
// request for a new BootNotification until the Charge Point sends a
// BootNotification.req message" (errata v4.0, item 3.40).
func checkTrigger(call ocpp16j.Call) error {
	if call.Action() != ocpp16j.ActionTriggerMessage {
		return nil
	}

	request, err := ocpp16j.DecodePayload[triggermessage.Req](call.Payload())
	if err != nil {
		return fmt.Errorf("dispatch: TriggerMessage.req: %w", err)
	}

	if request.RequestedMessage() == types.MessageTriggerBootNotification {
		return ErrBootTriggered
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
