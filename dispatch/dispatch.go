package dispatch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/decider"
	"github.com/evcorehq/ocpp16/store"
	"github.com/evcorehq/ocpp16j"
	types "github.com/evcorehq/ocpp16types"
)

// DeciderTimeout is how long the Dispatcher waits for an answer of the
// Decider before it sends the fallback.
//
// The answer must reach the Charge Point before the Charge Point stops
// waiting, or it is lost. OCPP-J 1.6 leaves that timeout to the
// implementation (section 4.1.1), and ocppcore uses 30 seconds by default.
// Ten seconds leaves the rest of that time for the store and the transport.
const DeciderTimeout = 10 * time.Second

// BootRetryInterval is the interval, in seconds, of the BootNotification.conf
// with status Pending that the Dispatcher sends when the Decider gives no
// answer. The interval is "the minimum wait time before sending a next
// BootNotification request" (OCPP 1.6, section 6.4). CitrineOS v2.1.0 uses
// the same default (bootRetryInterval).
const BootRetryInterval = 15

// emptyDetails is the errorDetails of a CallError without details: "If
// there are no error details you MUST fill in an empty object {}" (OCPP-J
// 1.6, Table 6).
const emptyDetails = `{}`

// Store is the part of the store that the Dispatcher uses.
type Store interface {
	store.ChargePoints
	store.Transactions
}

// Config holds what a Dispatcher needs.
type Config struct {
	// Store loads and saves the aggregates and their events.
	Store Store
	// Decider gives the business answers of the CSMS. When it is nil, every
	// business answer is the fallback of the spec.
	Decider decider.Decider
	// Now returns the current time of the Central System. When it is nil,
	// the Dispatcher uses time.Now.
	Now func() time.Time
	// ReceivedAt is when the message arrived, for a Dispatcher that handles
	// one message. Its events carry that time. The answers carry the current
	// time, also when the message had to wait. When ReceivedAt is zero, the
	// events carry the current time too.
	ReceivedAt time.Time
}

// Dispatcher answers the Calls of Charge Points. It is safe for concurrent
// use when its Store and Decider are, for different Charge Points. Handle the
// messages of one Charge Point one at a time: a Charge Point waits for the
// answer to a Call before it sends the next (OCPP-J 1.6, section 4.1.1).
//
// The zero value is not a valid Dispatcher. Use [New].
type Dispatcher struct {
	store   Store
	decider decider.Decider
	now     func() time.Time
	// receivedAt returns when the message arrived.
	receivedAt func() time.Time
}

// New returns a Dispatcher with the given Config.
func New(config Config) *Dispatcher {
	now := config.Now
	if now == nil {
		now = time.Now
	}

	receivedAt := now
	if !config.ReceivedAt.IsZero() {
		receivedAt = func() time.Time { return config.ReceivedAt }
	}

	return &Dispatcher{
		store:      config.Store,
		decider:    config.Decider,
		now:        now,
		receivedAt: receivedAt,
	}
}

// handler answers the Call of one Action and returns the Payload of the
// CallResult. An error with a Payload is the fault of the Decider behind a
// fallback. An error without one refuses the Call.
type handler func(
	ctx context.Context,
	dispatcher *Dispatcher,
	identity chargepoint.Identity,
	payload json.RawMessage,
) (json.RawMessage, error)

// HandleCall answers a Call of the Charge Point with the given identity. It
// returns the CallResult or the CallError that answers it, with the
// UniqueId of the Call (OCPP-J 1.6, section 4.1.4).
//
// The message is always set. When the answer is a CallError because the
// Central System failed, such as a fault of the store, or when it is a fallback
// because the Decider failed, the error tells the caller why, so that it can
// log it. A CallError for a fault of the Charge
// Point, such as a Payload that breaks a rule, comes with a nil error. The
// store then has a [chargepoint.CallRefused] event with the Payload.
//
// A Charge Point with the status Pending or Rejected gets the CallError
// SecurityError for a Call that [chargepoint.ChargePoint.MaySend] does not
// allow, as OCPP-J 1.6 recommends (errata v1.0, item 3.8). It leaves no event.
//
//nolint:ireturn // The answer is a CallResult or a CallError.
func (d *Dispatcher) HandleCall(
	ctx context.Context,
	identity chargepoint.Identity,
	call ocpp16j.Call,
) (ocpp16j.Message, error) {
	chargePoint, err := d.chargePoint(ctx, identity)
	if err != nil {
		return internalError(call.UniqueId(), err)
	}

	if !chargePoint.MaySend(messageOf(call)) {
		return newCallError(
			call.UniqueId(), ocpp16j.ErrorCodeSecurityError,
			"The Central System has not accepted the Charge Point",
		)
	}

	handle, known := handlers()[call.Action()]
	if !known {
		return d.refuseAction(ctx, identity, call)
	}

	payload, fault := handle(ctx, d, identity, call.Payload())
	if payload == nil {
		return d.refuse(ctx, identity, call, fault)
	}

	return d.accept(ctx, chargePoint, call, payload, fault)
}

// accept ends the instruction that a Call completes, and answers the Call with
// the payload and the fault of its handler. When the store cannot save the end,
// the answer is a CallError: after a CallResult, the Charge Point could send
// the message of one trigger again (section 4.2).
//
//nolint:ireturn // The answer is a CallResult or a CallError.
func (d *Dispatcher) accept(
	ctx context.Context,
	chargePoint chargepoint.ChargePoint,
	call ocpp16j.Call,
	payload json.RawMessage,
	fault error,
) (ocpp16j.Message, error) {
	err := d.completed(ctx, chargePoint, call)
	if err != nil {
		return internalError(call.UniqueId(), errors.Join(fault, err))
	}

	result, err := ocpp16j.NewCallResult(call.UniqueId(), payload)
	if err != nil {
		return internalError(
			call.UniqueId(),
			fmt.Errorf("dispatch: build CallResult: %w", err),
		)
	}

	return result, fault
}

// handlers returns the handler of each Action that the Dispatcher answers.
func handlers() map[ocpp16j.Action]handler {
	all := map[ocpp16j.Action]handler{
		ocpp16j.ActionAuthorize:          handleAuthorize,
		ocpp16j.ActionBootNotification:   handleBootNotification,
		ocpp16j.ActionDataTransfer:       handleDataTransfer,
		ocpp16j.ActionHeartbeat:          handleHeartbeat,
		ocpp16j.ActionMeterValues:        handleMeterValues,
		ocpp16j.ActionSignCertificate:    handleSignCertificate,
		ocpp16j.ActionStartTransaction:   handleStartTransaction,
		ocpp16j.ActionStatusNotification: handleStatusNotification,
		ocpp16j.ActionStopTransaction:    handleStopTransaction,
	}
	maps.Copy(all, reportHandlers())

	return all
}

// refuseAction answers a Call whose Action has no handler (OCPP-J 1.6,
// Table 7).
func (d *Dispatcher) refuseAction(
	ctx context.Context,
	identity chargepoint.Identity,
	call ocpp16j.Call,
) (ocpp16j.CallError, error) {
	if !call.Action().IsValid() {
		return d.reject(
			ctx, identity, call, ocpp16j.ErrorCodeNotImplemented,
			"Requested Action is not known by receiver",
		)
	}

	return d.reject(
		ctx, identity, call, ocpp16j.ErrorCodeNotSupported,
		"Requested Action is recognized but not supported by the receiver",
	)
}

// refuse answers a Call whose handler failed. A Payload that breaks a rule
// gets the ErrorCode that ocpp16j names for its first fault. Any other
// fault is an InternalError of the Central System, and refuse returns it.
func (d *Dispatcher) refuse(
	ctx context.Context,
	identity chargepoint.Identity,
	call ocpp16j.Call,
	err error,
) (ocpp16j.CallError, error) {
	payloadErr, ok := errors.AsType[*ocpp16j.PayloadError](err)
	if !ok || errors.Is(err, errNoAnswer) {
		return internalError(call.UniqueId(), err)
	}

	return d.reject(
		ctx, identity, call, payloadErr.ErrorCode, payloadErr.Error(),
	)
}

// reject answers a Call with the given code and description, and saves the
// [chargepoint.CallRefused] event. When the event cannot be saved, the answer
// is an InternalError, as for each fault of the store: a report that is lost
// is never acknowledged.
func (d *Dispatcher) reject(
	ctx context.Context,
	identity chargepoint.Identity,
	call ocpp16j.Call,
	code ocpp16j.ErrorCode,
	description string,
) (ocpp16j.CallError, error) {
	err := d.recordReport(ctx, identity, chargepoint.CallRefused{
		Identity:         identity,
		Action:           call.Action().String(),
		UniqueId:         call.UniqueId().String(),
		ErrorCode:        code.String(),
		ErrorDescription: description,
		Payload:          call.Payload(),
	})
	if err != nil {
		return internalError(call.UniqueId(), err)
	}

	return newCallError(call.UniqueId(), code, description)
}

// internalError answers with CALLERROR InternalError and returns err, the
// fault of the Central System.
func internalError(
	uniqueId ocpp16j.UniqueId,
	err error,
) (ocpp16j.CallError, error) {
	message, buildErr := newCallError(
		uniqueId,
		ocpp16j.ErrorCodeInternalError,
		"An internal error occurred and the receiver was not able to "+
			"process the requested Action successfully",
	)

	return message, errors.Join(err, buildErr)
}

// newCallError returns the CallError with the given code and description,
// and no details.
func newCallError(
	uniqueId ocpp16j.UniqueId,
	code ocpp16j.ErrorCode,
	description string,
) (ocpp16j.CallError, error) {
	callError, err := ocpp16j.NewCallError(
		uniqueId, code, description, json.RawMessage(emptyDetails),
	)
	if err != nil {
		return callError, fmt.Errorf("dispatch: build CallError: %w", err)
	}

	return callError, nil
}

// decide calls ask with the Decider and a context that ends after
// [DeciderTimeout]. It returns [errNoDecider] when no Decider is set, and an
// error that wraps [errNoAnswer] and the error of the Decider when it gives no
// answer. The caller then sends the fallback.
//
//nolint:ireturn // A is the answer type of one Decider method.
func decide[A any](
	ctx context.Context,
	dispatcher *Dispatcher,
	ask func(ctx context.Context, csms decider.Decider) (A, error),
) (A, error) {
	if dispatcher.decider == nil {
		var none A

		return none, errNoDecider
	}

	ctx, cancel := context.WithTimeout(ctx, DeciderTimeout)
	defer cancel()

	answer, err := ask(ctx, dispatcher.decider)
	if err != nil {
		return answer, fmt.Errorf("%w: %w", errNoAnswer, err)
	}

	return answer, nil
}

// faultOf returns the fault that the caller of the Dispatcher gets with the
// fallback of action. A Central System without a Decider has no fault.
func faultOf(action ocpp16j.Action, err error) error {
	if errors.Is(err, errNoDecider) {
		return nil
	}

	return fmt.Errorf("dispatch: %s: %w", action, err)
}

// currentTime returns the current time of the Central System as a
// dateTime (OCPP 1.6, section 3.15).
func (d *Dispatcher) currentTime() (types.DateTime, error) {
	now, err := types.NewDateTime(d.now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return types.DateTime{}, fmt.Errorf("dispatch: current time: %w", err)
	}

	return now, nil
}

var (
	// errNoDecider is the reason for a fallback when no Decider is set.
	errNoDecider = errors.New("no Decider is set")
	// errNoAnswer is the reason for a fallback, or for CALLERROR InternalError
	// where the spec defines none (ADR 0017), when the Decider gives no answer.
	errNoAnswer = errors.New("no answer from the Decider")
	// errUnknownVendorData is the reason why a DataTransfer.conf of the Decider
	// counts as no answer.
	errUnknownVendorData = errors.New("data: must not be present with " +
		"status UnknownVendorId (OCPP 1.6, section 4.3)")
)
