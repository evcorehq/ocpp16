package credentials

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/outbound"
	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/changeconfiguration"
	types "github.com/evcorehq/ocpp16types"
	"github.com/evcorehq/ocppsecurity"
)

// The configuration keys of the credentials (OCPP 1.6 Security Whitepaper,
// sections 7.2 and 7.6). Section 5.3 of OCPP 1.6 makes a key a CiString: its
// case does not count.
const (
	authorizationKey = "AuthorizationKey"
	securityProfile  = "SecurityProfile"
)

// ErrInvalidValue reports a value that the spec does not allow for
// AuthorizationKey or SecurityProfile. The CALL was not sent.
var ErrInvalidValue = errors.New("credentials: invalid value")

// Store keeps the password hash and the security profile of each Charge
// Point, with the changes that are still open. The core implements it.
//
// messageId is the message ID of the ChangeConfiguration CALL. A Charge Point
// can have more than one open change, because an answer can be lost. Accept
// and Discard do nothing for a messageId that has no open change: the change
// was of another configuration key, or the answer came twice.
type Store interface {
	// ProposeAuthorizationKey opens a change of the password. Until it ends,
	// the Charge Point can connect with the old password and with the new
	// one.
	ProposeAuthorizationKey(
		ctx context.Context,
		identity chargepoint.Identity,
		messageId string,
		hash ocppsecurity.KeyHash,
	) error
	// ProposeSecurityProfile opens a change of the security profile.
	ProposeSecurityProfile(
		ctx context.Context,
		identity chargepoint.Identity,
		messageId string,
		profile ocppsecurity.Profile,
	) error
	// Accept ends a change that the Charge Point accepted. The old password
	// is no longer right (A01.FR.03). A change of the profile stays open
	// until the Charge Point connects with the new profile: when it cannot,
	// it comes back with the old one (A05.FR.08).
	Accept(
		ctx context.Context,
		identity chargepoint.Identity,
		messageId string,
	) error
	// Discard ends a change that the Charge Point refused. The old password
	// (A01.FR.04) and the old profile stay.
	Discard(
		ctx context.Context,
		identity chargepoint.Identity,
		messageId string,
	) error
}

// Sending returns the function that opens each change in store. Call it with
// each CALL of the Central System, before the CALL goes out. It returns
// [ErrInvalidValue], so that the CALL is not sent, when the CALL sets the
// AuthorizationKey to another value than 32 to 40 hexadecimal digits
// (A00.FR.205), or the SecurityProfile to another value than 0 to 3.
func Sending(store Store) func(
	ctx context.Context,
	identity chargepoint.Identity,
	call ocpp16j.Call,
) error {
	return func(
		ctx context.Context,
		identity chargepoint.Identity,
		call ocpp16j.Call,
	) error {
		if call.Action() != ocpp16j.ActionChangeConfiguration {
			return nil
		}

		request, err := ocpp16j.DecodePayload[changeconfiguration.Req](
			call.Payload(),
		)
		if err != nil {
			return fmt.Errorf("credentials: ChangeConfiguration.req: %w", err)
		}

		name, value := request.Key().Value(), request.Value().Value()
		messageID := call.UniqueId().String()

		switch {
		case strings.EqualFold(name, authorizationKey):
			return proposeKey(ctx, store, identity, messageID, value)
		case strings.EqualFold(name, securityProfile):
			return proposeProfile(ctx, store, identity, messageID, value)
		default:
			return nil
		}
	}
}

func proposeKey(
	ctx context.Context,
	store Store,
	chargePoint chargepoint.Identity,
	messageID, value string,
) error {
	key, err := ocppsecurity.ParseAuthorizationKey(value)
	if err != nil {
		return fmt.Errorf("%w: %s: %w", ErrInvalidValue, authorizationKey, err)
	}

	hash, err := key.Hash()
	if err != nil {
		return fmt.Errorf("credentials: hash: %w", err)
	}

	err = store.ProposeAuthorizationKey(ctx, chargePoint, messageID, hash)
	if err != nil {
		return fmt.Errorf("credentials: propose the password: %w", err)
	}

	return nil
}

func proposeProfile(
	ctx context.Context,
	store Store,
	chargePoint chargepoint.Identity,
	messageID, value string,
) error {
	number, err := strconv.Atoi(value)

	profile := ocppsecurity.Profile(number)
	if err != nil || !profile.IsValid() {
		return fmt.Errorf(
			"%w: %s: must be 0, 1, 2 or 3", ErrInvalidValue, securityProfile,
		)
	}

	err = store.ProposeSecurityProfile(ctx, chargePoint, messageID, profile)
	if err != nil {
		return fmt.Errorf("credentials: propose the profile: %w", err)
	}

	return nil
}

// Answered returns the function that ends each change in store with the answer
// of the Charge Point. Call it with the Action and the message ID of the CALL
// that answer ends:
//
//   - Accepted: Store.Accept.
//   - Rejected, NotSupported or a CALLERROR: Store.Discard.
//   - RebootRequired, or a .conf that breaks the spec: the change stays open.
func Answered(store Store) func(
	ctx context.Context,
	identity chargepoint.Identity,
	action ocpp16j.Action,
	messageId string,
	answer ocpp16j.Message,
) error {
	return func(
		ctx context.Context,
		identity chargepoint.Identity,
		action ocpp16j.Action,
		messageId string,
		answer ocpp16j.Message,
	) error {
		if action != ocpp16j.ActionChangeConfiguration {
			return nil
		}

		end := endOf(store, answer)
		if end == nil {
			return nil
		}

		err := end(ctx, identity, messageId)
		if err != nil {
			return fmt.Errorf("credentials: end the change: %w", err)
		}

		return nil
	}
}

// endOf returns the method of store that ends the change with this answer,
// or nil when the change stays open.
func endOf(
	store Store,
	answer ocpp16j.Message,
) func(context.Context, chargepoint.Identity, string) error {
	result, ok := answer.(ocpp16j.CallResult)
	if !ok {
		return store.Discard
	}

	switch configurationStatus(result) {
	case types.ConfigurationStatusAccepted:
		return store.Accept
	case types.ConfigurationStatusRejected,
		types.ConfigurationStatusNotSupported:
		return store.Discard
	case types.ConfigurationStatusRebootRequired:
		return nil
	}

	// A .conf that breaks the spec leaves the change open.
	return nil
}

// configurationStatus returns the status of a ChangeConfiguration.conf, or
// "" when the .conf breaks the spec. The caller of the CALL reports that.
func configurationStatus(
	result ocpp16j.CallResult,
) types.ConfigurationStatus {
	decoded, err := outbound.DecodeConf(
		ocpp16j.ActionChangeConfiguration, result.Payload(),
	)
	if err != nil {
		return ""
	}

	conf, ok := decoded.(changeconfiguration.Conf)
	if !ok {
		return ""
	}

	return conf.Status()
}
