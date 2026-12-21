package outbound

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/changeavailability"
	"github.com/evcorehq/ocpp16messages/changeconfiguration"
	"github.com/evcorehq/ocpp16messages/clearcache"
	"github.com/evcorehq/ocpp16messages/datatransfer"
	"github.com/evcorehq/ocpp16messages/getconfiguration"
	"github.com/evcorehq/ocpp16messages/remotestarttransaction"
	"github.com/evcorehq/ocpp16messages/remotestoptransaction"
	"github.com/evcorehq/ocpp16messages/reset"
	"github.com/evcorehq/ocpp16messages/unlockconnector"
)

// ErrUnsupportedAction is returned by [DecodeConf] for an Action that is not
// one of the nine Core operations that the Central System initiates, and by
// [NewCall] for a request type that has no Action here.
var ErrUnsupportedAction = errors.New(
	"outbound: not a Core operation initiated by the Central System",
)

// Request is the request of a Core operation that the Central System
// initiates (OCPP 1.6, chapter 5 and section 3.3).
type Request interface {
	changeavailability.Req |
		changeconfiguration.Req |
		clearcache.Req |
		datatransfer.Req |
		getconfiguration.Req |
		remotestarttransaction.Req |
		remotestoptransaction.Req |
		reset.Req |
		unlockconnector.Req
}

// NewCall returns the Call that sends request with the given UniqueId. The
// Action is the one of the request, such as "Reset" for a reset.Req (OCPP-J
// 1.6, section 4.2.1, Table 4).
//
// A request built with its constructor always encodes. NewCall returns the
// error of [ocpp16j.EncodePayload] only for a value that no constructor
// returns, such as the zero value of reset.Req.
func NewCall[R Request](
	uniqueId ocpp16j.UniqueId,
	request R,
) (ocpp16j.Call, error) {
	payload, err := ocpp16j.EncodePayload(request)
	if err != nil {
		return ocpp16j.Call{}, fmt.Errorf("outbound: encode request: %w", err)
	}

	action, ok := actionOf(any(request))
	if !ok {
		return ocpp16j.Call{}, ErrUnsupportedAction
	}

	call, err := ocpp16j.NewCall(uniqueId, action, payload)
	if err != nil {
		return ocpp16j.Call{}, fmt.Errorf("outbound: build call: %w", err)
	}

	return call, nil
}

// actionOf returns the Action of a request, and false for a type that is
// not in [Request]. The constraint of [NewCall] rules that out, so false
// means that a type was added to [Request] and not here.
func actionOf(request any) (ocpp16j.Action, bool) {
	for _, operation := range operations() {
		if operation.isRequest(request) {
			return operation.action, true
		}
	}

	return "", false
}

// DecodeConf returns the confirmation in payload, the Payload of the
// CALLRESULT that answers a Call with the given Action. The value is the
// Conf of the Action's package in ocpp16messages, such as reset.Conf for
// "Reset".
//
// It returns an error that wraps [ErrUnsupportedAction] for any other
// Action, and the error of [ocpp16j.DecodePayload] when the payload breaks
// a rule of OCPP 1.6 or OCPP-J 1.6.
func DecodeConf(action ocpp16j.Action, payload json.RawMessage) (any, error) {
	for _, operation := range operations() {
		if operation.action == action {
			return operation.decodeConf(payload)
		}
	}

	return nil, fmt.Errorf("%w: %q", ErrUnsupportedAction, action.String())
}

// operation is one Core operation that the Central System initiates: its
// Action, a test for its request type, and the decoder of its confirmation.
type operation struct {
	action     ocpp16j.Action
	isRequest  func(request any) bool
	decodeConf func(payload json.RawMessage) (any, error)
}

// operations returns the nine Core operations that the Central System
// initiates (OCPP 1.6, chapter 5 and section 3.3).
func operations() []operation {
	return []operation{
		op[changeavailability.Req, changeavailability.Conf](
			ocpp16j.ActionChangeAvailability,
		),
		op[changeconfiguration.Req, changeconfiguration.Conf](
			ocpp16j.ActionChangeConfiguration,
		),
		op[clearcache.Req, clearcache.Conf](ocpp16j.ActionClearCache),
		op[datatransfer.Req, datatransfer.Conf](ocpp16j.ActionDataTransfer),
		op[getconfiguration.Req, getconfiguration.Conf](
			ocpp16j.ActionGetConfiguration,
		),
		op[remotestarttransaction.Req, remotestarttransaction.Conf](
			ocpp16j.ActionRemoteStartTransaction,
		),
		op[remotestoptransaction.Req, remotestoptransaction.Conf](
			ocpp16j.ActionRemoteStopTransaction,
		),
		op[reset.Req, reset.Conf](ocpp16j.ActionReset),
		op[unlockconnector.Req, unlockconnector.Conf](
			ocpp16j.ActionUnlockConnector,
		),
	}
}

// op returns the operation with the given Action, request type R and
// confirmation type C.
func op[R Request, C ocpp16j.Payload](action ocpp16j.Action) operation {
	return operation{
		action: action,
		isRequest: func(request any) bool {
			_, ok := request.(R)

			return ok
		},
		decodeConf: decode[C],
	}
}

func decode[C ocpp16j.Payload](payload json.RawMessage) (any, error) {
	conf, err := ocpp16j.DecodePayload[C](payload)
	if err != nil {
		return nil, fmt.Errorf("outbound: decode confirmation: %w", err)
	}

	return conf, nil
}
