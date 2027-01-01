package outbound

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/clearchargingprofile"
	"github.com/evcorehq/ocpp16messages/getcompositeschedule"
	"github.com/evcorehq/ocpp16messages/remotestarttransaction"
	"github.com/evcorehq/ocpp16messages/setchargingprofile"
	"github.com/evcorehq/ocpp16messages/signedupdatefirmware"
	types "github.com/evcorehq/ocpp16types"
)

// ErrInvalidRequest is returned by [NewCall] and [CheckCall] for a request
// that breaks a rule that OCPP 1.6 gives to the Central System, beyond the
// fields of the message. The text of the error names the rule and its section.
var ErrInvalidRequest = errors.New("outbound: invalid request")

// chargePointConnector is the connectorId of the Charge Point as a whole.
const chargePointConnector = 0

// CheckCall returns an error when the Central System must not send call, a Call
// that another program built. It applies the rules of [NewCall], and returns:
//
//   - an error that wraps [ErrUnsupportedAction] for an Action that is not one
//     of the operations of [Request];
//   - the error of [ocpp16j.DecodePayload] for a Payload that does not fit its
//     message;
//   - an error that wraps [ErrInvalidRequest], as [NewCall] does.
func CheckCall(call ocpp16j.Call) error {
	for _, operation := range operations() {
		if operation.action == call.Action() {
			return operation.check(call.Payload())
		}
	}

	return fmt.Errorf("%w: %q", ErrUnsupportedAction, call.Action().String())
}

func checkPayload[R Request](payload json.RawMessage) error {
	request, err := ocpp16j.DecodePayload[R](payload)
	if err != nil {
		return fmt.Errorf("outbound: decode request: %w", err)
	}

	return checkRequest(request)
}

// checkRequest returns an error that wraps [ErrInvalidRequest] when the request
// has a charging profile or a firmware that the Central System must not send.
// It does the same for a negative connector: "ID of the first connector MUST be
// 1", and "ConnectorId 0 is reserved for addressing the entire Charge Point"
// (OCPP 1.6, section 3.8).
func checkRequest(request any) error {
	switch message := request.(type) {
	case clearchargingprofile.Req:
		if connector := message.ConnectorId(); connector != nil {
			return checkConnector(*connector)
		}

		return nil
	case getcompositeschedule.Req:
		return checkConnector(message.ConnectorId())
	case setchargingprofile.Req:
		return checkProfileTarget(
			message.ConnectorId(), message.CsChargingProfiles(),
		)
	case remotestarttransaction.Req:
		profile := message.ChargingProfile()
		if profile != nil && profile.TransactionId() != nil {
			return invalid("chargingProfile.transactionId must not be set " +
				"(OCPP 1.6, section 5.16.2)")
		}

		return nil
	case signedupdatefirmware.Req:
		return checkFirmware(message.Firmware())
	default:
		return nil
	}
}

// checkFirmware refuses a firmware that the Charge Point cannot verify. Both
// fields are required, but their type allows an empty string. The Charge Point
// verifies their content (Security Whitepaper, L01.FR.04), so this does not.
func checkFirmware(firmware types.FirmwareType) error {
	switch {
	case firmware.SigningCertificate() == "":
		return invalid("firmware.signingCertificate must not be empty " +
			"(Security Whitepaper, L01.FR.11)")
	case firmware.Signature() == "":
		return invalid("firmware.signature must not be empty " +
			"(Security Whitepaper, L01.FR.09)")
	default:
		return nil
	}
}

// checkConnector refuses a negative connectorId.
func checkConnector(connector types.Integer) error {
	if connector.Value() < chargePointConnector {
		return invalid("connectorId must be 0 or more (OCPP 1.6, section 3.8)")
	}

	return nil
}

// checkProfileTarget checks the connector and the transaction of a charging
// profile against its purpose (OCPP 1.6, sections 3.13.1 and 5.16).
func checkProfileTarget(
	connector types.Integer,
	profile types.ChargingProfile,
) error {
	whole := connector.Value() == chargePointConnector
	purpose := profile.ChargingProfilePurpose()
	maxProfile := purpose ==
		types.ChargingProfilePurposeTypeChargePointMaxProfile
	txProfile := purpose == types.ChargingProfilePurposeTypeTxProfile

	switch {
	case connector.Value() < chargePointConnector:
		return checkConnector(connector)
	case maxProfile && !whole:
		return invalid("connectorId must be 0 for a ChargePointMaxProfile " +
			"(OCPP 1.6, section 3.13.1)")
	case txProfile && whole:
		return invalid("connectorId must be more than 0 for a TxProfile " +
			"(OCPP 1.6, section 3.13.1)")
	case txProfile && profile.TransactionId() == nil:
		return invalid("csChargingProfiles.transactionId is required for a " +
			"TxProfile (OCPP 1.6, section 5.16)")
	default:
		return nil
	}
}

func invalid(rule string) error {
	return fmt.Errorf("%w: %s", ErrInvalidRequest, rule)
}
