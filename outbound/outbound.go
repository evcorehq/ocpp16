package outbound

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/cancelreservation"
	"github.com/evcorehq/ocpp16messages/certificatesigned"
	"github.com/evcorehq/ocpp16messages/changeavailability"
	"github.com/evcorehq/ocpp16messages/changeconfiguration"
	"github.com/evcorehq/ocpp16messages/clearcache"
	"github.com/evcorehq/ocpp16messages/clearchargingprofile"
	"github.com/evcorehq/ocpp16messages/datatransfer"
	"github.com/evcorehq/ocpp16messages/deletecertificate"
	"github.com/evcorehq/ocpp16messages/extendedtriggermessage"
	"github.com/evcorehq/ocpp16messages/getcompositeschedule"
	"github.com/evcorehq/ocpp16messages/getconfiguration"
	"github.com/evcorehq/ocpp16messages/getdiagnostics"
	"github.com/evcorehq/ocpp16messages/getinstalledcertificateids"
	"github.com/evcorehq/ocpp16messages/getlocallistversion"
	"github.com/evcorehq/ocpp16messages/getlog"
	"github.com/evcorehq/ocpp16messages/installcertificate"
	"github.com/evcorehq/ocpp16messages/remotestarttransaction"
	"github.com/evcorehq/ocpp16messages/remotestoptransaction"
	"github.com/evcorehq/ocpp16messages/reservenow"
	"github.com/evcorehq/ocpp16messages/reset"
	"github.com/evcorehq/ocpp16messages/sendlocallist"
	"github.com/evcorehq/ocpp16messages/setchargingprofile"
	"github.com/evcorehq/ocpp16messages/signedupdatefirmware"
	"github.com/evcorehq/ocpp16messages/triggermessage"
	"github.com/evcorehq/ocpp16messages/unlockconnector"
	"github.com/evcorehq/ocpp16messages/updatefirmware"
)

// ErrUnsupportedAction is returned by [DecodeConf] and [CheckCall] for an
// Action that is not one of the operations of [Request], and by [NewCall] for a
// request type that has no Action here.
var ErrUnsupportedAction = errors.New(
	"outbound: not a supported operation of the Central System",
)

// Request is the request of an operation that the Central System initiates
// (OCPP 1.6, chapter 5, and the OCPP 1.6 Security Whitepaper).
type Request interface {
	cancelreservation.Req |
		changeavailability.Req |
		changeconfiguration.Req |
		clearcache.Req |
		clearchargingprofile.Req |
		datatransfer.Req |
		getcompositeschedule.Req |
		getconfiguration.Req |
		getdiagnostics.Req |
		getlocallistversion.Req |
		remotestarttransaction.Req |
		remotestoptransaction.Req |
		reservenow.Req |
		reset.Req |
		sendlocallist.Req |
		setchargingprofile.Req |
		triggermessage.Req |
		unlockconnector.Req |
		updatefirmware.Req |
		certificatesigned.Req |
		deletecertificate.Req |
		extendedtriggermessage.Req |
		getinstalledcertificateids.Req |
		getlog.Req |
		installcertificate.Req |
		signedupdatefirmware.Req
}

// NewCall returns the Call that sends request with the given UniqueId. The
// Action is the one of the request, such as "Reset" for a reset.Req (OCPP-J
// 1.6, section 4.2.1, Table 4).
//
// A request built with its constructor always encodes. NewCall returns the
// error of [ocpp16j.EncodePayload] only for a value that no constructor
// returns, such as the zero value of reset.Req.
//
// It returns an error that wraps [ErrInvalidRequest] for a charging profile on
// the wrong connector, or with the wrong transactionId (OCPP 1.6, sections
// 3.13.1 and 5.16), and for a SignedUpdateFirmware.req without a signing
// certificate or a signature (Security Whitepaper, L01.FR.09 and L01.FR.11), or
// a certificate that is not PEM encoded (A00.FR.507), or a signature that is
// not base64 encoded (section 6.9). The same holds for a
// location of a firmware, a log or a diagnostics file that is not a URI.
func NewCall[R Request](
	uniqueId ocpp16j.UniqueId,
	request R,
) (ocpp16j.Call, error) {
	payload, err := ocpp16j.EncodePayload(request)
	if err != nil {
		return ocpp16j.Call{}, fmt.Errorf("outbound: encode request: %w", err)
	}

	err = checkRequest(request)
	if err != nil {
		return ocpp16j.Call{}, err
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

// operation is one operation that the Central System initiates: its
// Action, a test for its request type, the check of a request, and the decoder
// of its confirmation.
type operation struct {
	action     ocpp16j.Action
	isRequest  func(request any) bool
	check      func(payload json.RawMessage) error
	decodeConf func(payload json.RawMessage) (any, error)
}

// operations returns the operations of [Request].
func operations() []operation {
	return slices.Concat(chapterOperations(), securityOperations())
}

// chapterOperations returns the operations of OCPP 1.6, chapter 5.
func chapterOperations() []operation {
	return []operation{
		op[cancelreservation.Req, cancelreservation.Conf](
			ocpp16j.ActionCancelReservation,
		),
		op[changeavailability.Req, changeavailability.Conf](
			ocpp16j.ActionChangeAvailability,
		),
		op[changeconfiguration.Req, changeconfiguration.Conf](
			ocpp16j.ActionChangeConfiguration,
		),
		op[clearcache.Req, clearcache.Conf](ocpp16j.ActionClearCache),
		op[clearchargingprofile.Req, clearchargingprofile.Conf](
			ocpp16j.ActionClearChargingProfile,
		),
		op[datatransfer.Req, datatransfer.Conf](ocpp16j.ActionDataTransfer),
		op[getcompositeschedule.Req, getcompositeschedule.Conf](
			ocpp16j.ActionGetCompositeSchedule,
		),
		op[getconfiguration.Req, getconfiguration.Conf](
			ocpp16j.ActionGetConfiguration,
		),
		op[getdiagnostics.Req, getdiagnostics.Conf](
			ocpp16j.ActionGetDiagnostics,
		),
		op[getlocallistversion.Req, getlocallistversion.Conf](
			ocpp16j.ActionGetLocalListVersion,
		),
		op[remotestarttransaction.Req, remotestarttransaction.Conf](
			ocpp16j.ActionRemoteStartTransaction,
		),
		op[remotestoptransaction.Req, remotestoptransaction.Conf](
			ocpp16j.ActionRemoteStopTransaction,
		),
		op[reservenow.Req, reservenow.Conf](ocpp16j.ActionReserveNow),
		op[reset.Req, reset.Conf](ocpp16j.ActionReset),
		op[sendlocallist.Req, sendlocallist.Conf](ocpp16j.ActionSendLocalList),
		op[setchargingprofile.Req, setchargingprofile.Conf](
			ocpp16j.ActionSetChargingProfile,
		),
		op[triggermessage.Req, triggermessage.Conf](
			ocpp16j.ActionTriggerMessage,
		),
		op[unlockconnector.Req, unlockconnector.Conf](
			ocpp16j.ActionUnlockConnector,
		),
		op[updatefirmware.Req, updatefirmware.Conf](
			ocpp16j.ActionUpdateFirmware,
		),
	}
}

// securityOperations returns the operations of the OCPP 1.6 Security
// Whitepaper.
func securityOperations() []operation {
	return []operation{
		op[certificatesigned.Req, certificatesigned.Conf](
			ocpp16j.ActionCertificateSigned,
		),
		op[deletecertificate.Req, deletecertificate.Conf](
			ocpp16j.ActionDeleteCertificate,
		),
		op[extendedtriggermessage.Req, extendedtriggermessage.Conf](
			ocpp16j.ActionExtendedTriggerMessage,
		),
		op[getinstalledcertificateids.Req, getinstalledcertificateids.Conf](
			ocpp16j.ActionGetInstalledCertificateIds,
		),
		op[getlog.Req, getlog.Conf](ocpp16j.ActionGetLog),
		op[installcertificate.Req, installcertificate.Conf](
			ocpp16j.ActionInstallCertificate,
		),
		op[signedupdatefirmware.Req, signedupdatefirmware.Conf](
			ocpp16j.ActionSignedUpdateFirmware,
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
		check:      checkPayload[R],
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
