package chargepoint

import (
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp16messages/bootnotification"
	types "github.com/evcorehq/ocpp16types"
)

// ErrInvalidRegistrationStatus is returned when a registration status is not
// one of the values of OCPP 1.6, section 7.38.
var ErrInvalidRegistrationStatus = errors.New(
	"chargepoint: invalid registration status",
)

// Identity is the identity of a Charge Point: the last segment of the URL
// path of its connection (OCPP-J 1.6, section 3.1.1).
//
// The transport reads and checks it. This package only uses it as the key
// of the aggregate.
type Identity string

// ChargePoint is the Charge Point aggregate.
//
// The zero value is not a valid ChargePoint. Use [New].
type ChargePoint struct {
	identity           Identity
	registrationStatus types.RegistrationStatus
	boot               *bootnotification.Req
}

// New returns a Charge Point that has not sent a BootNotification yet.
func New(identity Identity) ChargePoint {
	return ChargePoint{
		identity:           identity,
		registrationStatus: "",
		boot:               nil,
	}
}

// Identity returns the identity of the Charge Point.
func (c ChargePoint) Identity() Identity {
	return c.identity
}

// RegistrationStatus returns the status that the Central System gave in its
// last BootNotification.conf. It is empty before the first BootNotification.
func (c ChargePoint) RegistrationStatus() types.RegistrationStatus {
	return c.registrationStatus
}

// LastBoot returns the last BootNotification.req of the Charge Point, and
// false before the first one.
func (c ChargePoint) LastBoot() (bootnotification.Req, bool) {
	if c.boot == nil {
		return bootnotification.Req{}, false
	}

	return *c.boot, true
}

// Booted is the event of a BootNotification that the Central System
// answered (OCPP 1.6, section 4.2).
type Booted struct {
	// Identity is the identity of the Charge Point.
	Identity Identity
	// Request is the BootNotification.req of the Charge Point.
	Request bootnotification.Req
	// Status is the status of the BootNotification.conf.
	Status types.RegistrationStatus
}

// EventName returns "ChargePointBooted".
func (Booted) EventName() string {
	return "ChargePointBooted"
}

// Boot records a BootNotification.req and the registration status that the
// Central System answers with (OCPP 1.6, section 4.2). The status comes
// from the CSMS through the Decider, or from the spec fallback.
//
// Boot returns the new state and its event. It returns
// [ErrInvalidRegistrationStatus] and leaves the Charge Point unchanged when
// the status is not one of section 7.38.
func (c ChargePoint) Boot(
	request bootnotification.Req,
	status types.RegistrationStatus,
) (ChargePoint, Booted, error) {
	if !status.IsValid() {
		return c, Booted{}, fmt.Errorf(
			"%w: %q",
			ErrInvalidRegistrationStatus,
			status.String(),
		)
	}

	c.registrationStatus = status
	c.boot = &request

	return c, Booted{
		Identity: c.identity,
		Request:  request,
		Status:   status,
	}, nil
}
