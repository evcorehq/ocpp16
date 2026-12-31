package dispatch

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/extendedtriggermessage"
	"github.com/evcorehq/ocpp16messages/triggermessage"
	types "github.com/evcorehq/ocpp16types"
)

// Answered notes the answer of the Charge Point to a CALL of the Central
// System. While the registration status is Pending, the Charge Point may send
// the message that a TriggerMessage.req or an ExtendedTriggerMessage.req asked
// for (section 4.2) only after it accepted that CALL: it "SHALL first send the
// TriggerMessage response, before sending the requested message" (section
// 5.17).
//
// action is the Action of the CALL. It is empty for an answer that came after
// the CALL timed out, when the caller does not know the CALL any more: the
// message ID of the answer names it. An answer to any other CALL changes
// nothing.
//
// Call it while no other message of the same Charge Point is handled.
func (d *Dispatcher) Answered(
	ctx context.Context,
	identity chargepoint.Identity,
	action ocpp16j.Action,
	answer ocpp16j.Message,
) error {
	if action != "" && !instructs(action) {
		return nil
	}

	chargePoint, err := d.chargePoint(ctx, identity)
	if err != nil {
		return err
	}

	if isAccepted(answer) {
		return d.saveChanged(ctx)(
			chargePoint.Accept(answer.UniqueId().String()),
		)
	}

	return d.saveChanged(ctx)(
		chargePoint.Refuse(answer.UniqueId().String()),
	)
}

// Discard ends the instruction of a CALL that never went out. No answer can
// belong to such a CALL, so none may let the Charge Point send a message
// (section 4.2). For any other CALL, and for one that the Charge Point
// answered, it changes nothing.
//
// Call it while no message of the same Charge Point is handled, and never for a
// CALL that went out: its answer can still come.
func (d *Dispatcher) Discard(
	ctx context.Context,
	identity chargepoint.Identity,
	messageId string,
) error {
	chargePoint, err := d.chargePoint(ctx, identity)
	if err != nil {
		return err
	}

	return d.saveChanged(ctx)(chargePoint.Refuse(messageId))
}

// saveChanged returns the function that saves a Charge Point that changed.
func (d *Dispatcher) saveChanged(
	ctx context.Context,
) func(chargepoint.ChargePoint, bool) error {
	return func(chargePoint chargepoint.ChargePoint, changed bool) error {
		if !changed {
			return nil
		}

		err := d.store.SaveChargePoint(ctx, chargePoint)
		if err != nil {
			return fmt.Errorf("dispatch: save: %w", err)
		}

		return nil
	}
}

// run calls the handler of a Call. A Call that completes an instruction ends it
// first: when the store cannot save that, nothing is handled, so the Charge
// Point can send the message again without a second record of it. After the
// handler, a fault of the store could let the Charge Point send the message of
// one trigger twice (section 4.2). When the handler refuses the message or
// fails, the instruction opens again. When the store cannot save that either,
// it stays closed, and the Central System has to ask again: it never lets in a
// message that it did not ask for.
func (d *Dispatcher) run(
	ctx context.Context,
	handle handler,
	chargePoint chargepoint.ChargePoint,
	call ocpp16j.Call,
) (json.RawMessage, error) {
	ended, completes := chargePoint.Sent(messageOf(call))
	if !completes {
		return handle(ctx, d, chargePoint.Identity(), call.Payload())
	}

	err := d.saveChanged(ctx)(ended, true)
	if err != nil {
		return nil, err
	}

	payload, fault := handle(ctx, d, ended.Identity(), call.Payload())
	if payload != nil {
		return payload, fault
	}

	err = d.reopen(ctx, chargePoint)
	if err != nil {
		return nil, err
	}

	return nil, fault
}

// reopenTimeout is how long the Dispatcher waits for the store to open an
// instruction again.
const reopenTimeout = 5 * time.Second

// reopen saves the Charge Point with its instruction again. It does so also when
// ctx is over, which can be why the handler failed.
func (d *Dispatcher) reopen(
	ctx context.Context,
	chargePoint chargepoint.ChargePoint,
) error {
	ctx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx), reopenTimeout,
	)
	defer cancel()

	return d.saveChanged(ctx)(chargePoint, true)
}

// messageOf returns what a CALL of the Charge Point is about. It leaves out a
// connectorId that it cannot read: the handler refuses a payload that breaks a
// rule.
func messageOf(call ocpp16j.Call) chargepoint.Message {
	var fields struct {
		ConnectorId *int32 `json:"connectorId"`
	}

	_ = json.Unmarshal(call.Payload(), &fields)

	return chargepoint.Message{
		Action: call.Action(), ConnectorId: fields.ConnectorId,
	}
}

// instructs reports whether a CALL with the Action can ask the Charge Point for
// a message.
func instructs(action ocpp16j.Action) bool {
	return action == ocpp16j.ActionTriggerMessage ||
		action == ocpp16j.ActionExtendedTriggerMessage
}

// isAccepted reports whether answer is a valid CALLRESULT with status Accepted.
// An answer that breaks a rule of OCPP-J accepts nothing (errata v1.0, item
// 3.1).
//
// A TriggerMessage.conf and an ExtendedTriggerMessage.conf have the same field,
// with the same values. So it reads each of them as a TriggerMessage.conf, also
// when nobody knows the Action any more.
func isAccepted(answer ocpp16j.Message) bool {
	result, ok := answer.(ocpp16j.CallResult)
	if !ok {
		return false
	}

	conf, err := ocpp16j.DecodePayload[triggermessage.Conf](result.Payload())

	return err == nil && conf.Status() == types.TriggerMessageStatusAccepted
}

// askedFor returns the instruction in a CALL. Its Action is empty when the CALL
// asks for no message.
func askedFor(call ocpp16j.Call) (chargepoint.Instruction, error) {
	instruction := chargepoint.Instruction{
		MessageId: call.UniqueId().String(),
		Message:   chargepoint.Message{Action: "", ConnectorId: nil},
		Once:      false, Accepted: false,
	}

	//nolint:exhaustive // Every other Action asks for no message.
	switch call.Action() {
	case ocpp16j.ActionTriggerMessage:
		request, err := ocpp16j.DecodePayload[triggermessage.Req](
			call.Payload(),
		)
		if err != nil {
			return instruction, fmt.Errorf(
				"dispatch: TriggerMessage.req: %w", err,
			)
		}

		// Each value is the name of its Action (section 7.32).
		instruction.Message = about(
			ocpp16j.Action(request.RequestedMessage()), request.ConnectorId(),
		)
		instruction.Once = isOnce(instruction.Message)
	case ocpp16j.ActionExtendedTriggerMessage:
		request, err := ocpp16j.DecodePayload[extendedtriggermessage.Req](
			call.Payload(),
		)
		if err != nil {
			return instruction, fmt.Errorf(
				"dispatch: ExtendedTriggerMessage.req: %w", err,
			)
		}

		instruction.Message = about(
			askedForExtended(request.RequestedMessage()),
			request.ConnectorId(),
		)
		instruction.Once = isOnce(instruction.Message)
	default:
	}

	return instruction, nil
}

// about returns the message with the Action for the connector, or for every one
// when connectorId is nil.
func about(
	action ocpp16j.Action, connectorId *types.Integer,
) chargepoint.Message {
	message := chargepoint.Message{Action: action, ConnectorId: nil}
	if connectorId != nil {
		message.ConnectorId = new(connectorId.Value())
	}

	return message
}

// askedForExtended returns the Action of the message that an
// ExtendedTriggerMessage.req asks for (Security Whitepaper, section 6.16).
// Every value but two is the name of its Action.
func askedForExtended(message types.MessageTriggerEnumType) ocpp16j.Action {
	//nolint:exhaustive // Every other value is an Action.
	switch message {
	case types.MessageTriggerEnumTypeFirmwareStatusNotification:
		return ocpp16j.ActionSignedFirmwareStatusNotification
	case types.MessageTriggerEnumTypeSignChargePointCertificate:
		return ocpp16j.ActionSignCertificate
	default:
		return ocpp16j.Action(message)
	}
}

// isOnce reports whether a request for the message asks for one. Without a
// connectorId, it asks for the messages of "all allowed connectorId values"
// (section 5.17). A Charge Point may repeat a SignCertificate.req (Security
// Whitepaper, A02.FR.17).
func isOnce(message chargepoint.Message) bool {
	//nolint:exhaustive // Every other message is sent once.
	switch message.Action {
	case ocpp16j.ActionSignCertificate:
		return false
	case ocpp16j.ActionMeterValues, ocpp16j.ActionStatusNotification:
		return message.ConnectorId != nil
	default:
		return true
	}
}
