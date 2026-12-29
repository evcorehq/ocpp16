//go:build !functional && !integration

package chargepoint_test

import (
	"testing"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/bootnotification"
	types "github.com/evcorehq/ocpp16types"
)

// booted returns a Charge Point that got the status in its
// BootNotification.conf.
func booted(
	t *testing.T, status types.RegistrationStatus,
) chargepoint.ChargePoint {
	t.Helper()

	accepted := bootResponse(t)

	response, err := bootnotification.NewConf(bootnotification.ConfFields{
		CurrentTime: accepted.CurrentTime(),
		Interval:    accepted.Interval(),
		Status:      status,
	})
	if err != nil {
		t.Fatal(err)
	}

	chargePoint, _, err := chargepoint.New(identity).
		Boot(bootRequest(t), response)
	if err != nil {
		t.Fatal(err)
	}

	return chargePoint
}

// While Rejected, "the Central System SHOULD NOT initiate any" message. While
// Pending, RemoteStartTransaction.req and RemoteStopTransaction.req "are not
// allowed" (OCPP 1.6, section 4.2).
func TestChargePoint_MayReceive(t *testing.T) {
	t.Parallel()

	const (
		reset = ocpp16j.ActionReset
		start = ocpp16j.ActionRemoteStartTransaction
		stop  = ocpp16j.ActionRemoteStopTransaction
	)

	pending := booted(t, types.RegistrationStatusPending)
	rejected := booted(t, types.RegistrationStatusRejected)

	for name, test := range map[string]struct {
		chargePoint chargepoint.ChargePoint
		action      ocpp16j.Action
		want        bool
	}{
		"never booted": {chargepoint.New(identity), start, true},
		"accepted": {
			booted(t, types.RegistrationStatusAccepted), start, true,
		},
		"pending":        {pending, reset, true},
		"pending, start": {pending, start, false},
		"pending, stop":  {pending, stop, false},
		"rejected":       {rejected, reset, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := test.chargePoint.MayReceive(test.action); got !=
				test.want {
				t.Errorf("MayReceive(%s) = %t", test.action, got)
			}
		})
	}
}
