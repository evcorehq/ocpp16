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
// one of the nine Core operations that the Central System initiates.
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

	call, err := ocpp16j.NewCall(uniqueId, actionOf(any(request)), payload)
	if err != nil {
		return ocpp16j.Call{}, fmt.Errorf("outbound: build call: %w", err)
	}

	return call, nil
}

// actionOf returns the Action of a request. The type switch covers every
// type of [Request].
func actionOf(request any) ocpp16j.Action {
	switch request.(type) {
	case changeavailability.Req:
		return ocpp16j.ActionChangeAvailability
	case changeconfiguration.Req:
		return ocpp16j.ActionChangeConfiguration
	case clearcache.Req:
		return ocpp16j.ActionClearCache
	case datatransfer.Req:
		return ocpp16j.ActionDataTransfer
	case getconfiguration.Req:
		return ocpp16j.ActionGetConfiguration
	case remotestarttransaction.Req:
		return ocpp16j.ActionRemoteStartTransaction
	case remotestoptransaction.Req:
		return ocpp16j.ActionRemoteStopTransaction
	case reset.Req:
		return ocpp16j.ActionReset
	default:
		return ocpp16j.ActionUnlockConnector
	}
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
	for _, conf := range confs() {
		if conf.action == action {
			return conf.decode(payload)
		}
	}

	return nil, fmt.Errorf("%w: %q", ErrUnsupportedAction, action.String())
}

// conf pairs an Action with the decoder of its confirmation.
type conf struct {
	action ocpp16j.Action
	decode func(payload json.RawMessage) (any, error)
}

// confs returns the decoder of the confirmation of each Core operation that
// the Central System initiates.
func confs() []conf {
	return []conf{
		{ocpp16j.ActionChangeAvailability, decode[changeavailability.Conf]},
		{ocpp16j.ActionChangeConfiguration, decode[changeconfiguration.Conf]},
		{ocpp16j.ActionClearCache, decode[clearcache.Conf]},
		{ocpp16j.ActionDataTransfer, decode[datatransfer.Conf]},
		{ocpp16j.ActionGetConfiguration, decode[getconfiguration.Conf]},
		{
			ocpp16j.ActionRemoteStartTransaction,
			decode[remotestarttransaction.Conf],
		},
		{
			ocpp16j.ActionRemoteStopTransaction,
			decode[remotestoptransaction.Conf],
		},
		{ocpp16j.ActionReset, decode[reset.Conf]},
		{ocpp16j.ActionUnlockConnector, decode[unlockconnector.Conf]},
	}
}

func decode[C ocpp16j.Payload](payload json.RawMessage) (any, error) {
	conf, err := ocpp16j.DecodePayload[C](payload)
	if err != nil {
		return nil, fmt.Errorf("outbound: decode confirmation: %w", err)
	}

	return conf, nil
}
