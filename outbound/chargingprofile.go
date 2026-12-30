package outbound

import (
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp16messages/remotestarttransaction"
	"github.com/evcorehq/ocpp16messages/setchargingprofile"
	types "github.com/evcorehq/ocpp16types"
)

// ErrInvalidRequest is returned by [NewCall] for a request that breaks a rule
// that OCPP 1.6 gives to the Central System, beyond the fields of the message.
// The text of the error names the rule and its section.
var ErrInvalidRequest = errors.New("outbound: invalid request")

// chargePointConnector is the connectorId of the Charge Point as a whole.
const chargePointConnector = 0

// checkRequest returns an error that wraps [ErrInvalidRequest] when the request
// has a charging profile that the Central System must not send.
func checkRequest(request any) error {
	switch message := request.(type) {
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
	default:
		return nil
	}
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
	case maxProfile && !whole:
		return invalid("connectorId must be 0 for a ChargePointMaxProfile " +
			"(OCPP 1.6, section 3.13.1)")
	case txProfile && connector.Value() <= chargePointConnector:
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
