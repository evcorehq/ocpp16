//go:build !unit && !integration

package dispatch_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/dispatch"
	"github.com/evcorehq/ocpp16/events"
	"github.com/evcorehq/ocpp16/memstore"
	"github.com/evcorehq/ocpp16/store"
	"github.com/evcorehq/ocpp16j"
	types "github.com/evcorehq/ocpp16types"
)

// unreadableStore is a store that cannot load a Charge Point.
type unreadableStore struct {
	*memstore.Store
}

func (unreadableStore) ChargePoint(
	context.Context, chargepoint.Identity,
) (chargepoint.ChargePoint, error) {
	return chargepoint.ChargePoint{}, errStore
}

func (unreadableStore) SaveChargePoint(
	context.Context, chargepoint.ChargePoint, ...events.Record,
) error {
	return errStore
}

var _ store.ChargePoints = unreadableStore{Store: nil}

// registered returns a Dispatcher whose Charge Point got the status in its
// BootNotification.conf, or never booted when the status is empty.
func registered(
	t *testing.T, status types.RegistrationStatus,
) *dispatch.Dispatcher {
	t.Helper()

	dispatcher := dispatch.New(dispatch.Config{
		Store: memstore.New(),
		Decider: bootDecider{
			fakeDecider: *answering(), status: status,
		},
		Now:        clock,
		ReceivedAt: time.Time{},
	})
	if status == "" {
		return dispatcher
	}

	_, err := handle(t, dispatcher,
		ocpp16j.ActionBootNotification, bootPayload)
	if err != nil {
		t.Fatal(err)
	}

	return dispatcher
}

// The Central System sends a Charge Point no CALL in status Rejected, and no
// RemoteStartTransaction.req or RemoteStopTransaction.req in status Pending
// (OCPP 1.6, section 4.2). A Charge Point that never booted gets every CALL.
func TestDispatcher_Sending(t *testing.T) {
	t.Parallel()

	const (
		reset = ocpp16j.ActionReset
		start = ocpp16j.ActionRemoteStartTransaction
		stop  = ocpp16j.ActionRemoteStopTransaction

		accepted = types.RegistrationStatusAccepted
		pending  = types.RegistrationStatusPending
		rejected = types.RegistrationStatusRejected
	)

	for name, test := range map[string]struct {
		status types.RegistrationStatus
		action ocpp16j.Action
		want   error
	}{
		"never booted":    {"", start, nil},
		"accepted, start": {accepted, start, nil},
		"pending, reset":  {pending, reset, nil},
		"pending, start":  {pending, start, dispatch.ErrNotAccepted},
		"pending, stop":   {pending, stop, dispatch.ErrNotAccepted},
		"rejected, reset": {rejected, reset, dispatch.ErrNotAccepted},
		"rejected, start": {rejected, start, dispatch.ErrNotAccepted},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			dispatcher := registered(t, test.status)

			err := dispatcher.Sending(context.Background(), chargePointId,
				stationCall(t, test.action, `{}`))
			if !errors.Is(err, test.want) {
				t.Errorf("Sending() = %v, want %v", err, test.want)
			}
		})
	}
}

// "CSMS SHALL not send a TriggerMessage to request for a new BootNotification"
// to a Charge Point that it accepted (errata v4.0, item 3.40).
func TestDispatcher_Sending_triggerBoot(t *testing.T) {
	t.Parallel()

	const (
		boot      = `{"requestedMessage":"BootNotification"}`
		heartbeat = `{"requestedMessage":"Heartbeat"}`

		accepted = types.RegistrationStatusAccepted
		pending  = types.RegistrationStatusPending
	)

	for name, test := range map[string]struct {
		status  types.RegistrationStatus
		payload string
		want    error
	}{
		"never booted":        {"", boot, nil},
		"pending":             {pending, boot, nil},
		"accepted":            {accepted, boot, dispatch.ErrBootTriggered},
		"accepted, heartbeat": {accepted, heartbeat, nil},
		"accepted, no trigger": {
			accepted, noFields, ocpp16j.ErrInvalidMessage,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := registered(t, test.status).Sending(
				context.Background(), chargePointId,
				stationCall(t, ocpp16j.ActionTriggerMessage, test.payload),
			)
			if !errors.Is(err, test.want) {
				t.Errorf("Sending() = %v, want %v", err, test.want)
			}
		})
	}
}

// refused is the answer to a Call of a Charge Point that the Central System has
// not accepted.
const refused = `[4,"19223201","SecurityError",` +
	`"The Central System has not accepted the Charge Point",{}]`

// A Charge Point that the Central System has not accepted gets SecurityError
// for each message but a BootNotification.req (OCPP-J errata v1.0, item 3.8).
func TestDispatcher_HandleCall_notAccepted(t *testing.T) {
	t.Parallel()

	for status, taken := range map[types.RegistrationStatus]bool{
		"":                               true, // no answer yet
		types.RegistrationStatusAccepted: true,
		types.RegistrationStatusPending:  false,
		types.RegistrationStatusRejected: false,
	} {
		t.Run("status "+string(status), func(t *testing.T) {
			t.Parallel()

			got := takes(
				t, registered(t, status), ocpp16j.ActionHeartbeat, noFields,
			)
			if got != taken {
				t.Errorf("taken %t, want %t", got, taken)
			}
		})
	}
}

// In status Pending a Charge Point may send what the Central System asked for
// (section 4.2).
func TestDispatcher_HandleCall_triggered(t *testing.T) {
	t.Parallel()

	const (
		trigger  = ocpp16j.ActionTriggerMessage
		extended = ocpp16j.ActionExtendedTriggerMessage
	)

	for name, test := range map[string]struct {
		trigger ocpp16j.Action
		asked   string
		send    ocpp16j.Action
		payload string
		taken   bool
	}{
		"same": {
			trigger, "Heartbeat", ocpp16j.ActionHeartbeat, noFields, true,
		},
		"another": {
			trigger, "StatusNotification", ocpp16j.ActionHeartbeat, noFields,
			false,
		},
		"certificate": {
			extended, "SignChargePointCertificate",
			ocpp16j.ActionSignCertificate, `{"csr":"x"}`, true,
		},
		"firmware status": {
			extended, "FirmwareStatusNotification",
			ocpp16j.ActionSignedFirmwareStatusNotification,
			`{"status":"Idle"}`, true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			dispatcher := registered(t, types.RegistrationStatusPending)

			ask(t, dispatcher, test.trigger, test.asked)

			got := takes(t, dispatcher, test.send, test.payload)
			if got != test.taken {
				t.Errorf("taken %t, want %t", got, test.taken)
			}
		})
	}
}

// ask sends the CALL with the Action that asks for the message.
func ask(
	t *testing.T,
	dispatcher *dispatch.Dispatcher,
	action ocpp16j.Action,
	message string,
) {
	t.Helper()

	err := dispatcher.Sending(
		context.Background(), chargePointId, stationCall(
			t, action, `{"requestedMessage":"`+message+`"}`,
		),
	)
	if err != nil {
		t.Fatal(err)
	}
}

// takes reports whether the Dispatcher takes a Call. It refuses one with
// SecurityError.
func takes(
	t *testing.T,
	dispatcher *dispatch.Dispatcher,
	action ocpp16j.Action,
	payload string,
) bool {
	t.Helper()

	answer, err := handle(t, dispatcher, action, payload)
	if err != nil {
		t.Fatal(err)
	}

	return answer != refused
}

// A store that fails gives its own error, not a refusal.
func TestDispatcher_Sending_storeFault(t *testing.T) {
	t.Parallel()

	err := newDispatcher(unreadableStore{Store: memstore.New()}, nil).Sending(
		context.Background(), chargePointId,
		stationCall(t, ocpp16j.ActionReset, `{}`),
	)
	if !errors.Is(err, errStore) || errors.Is(err, dispatch.ErrNotAccepted) {
		t.Errorf("Sending() = %v, want the error of the store", err)
	}
}
