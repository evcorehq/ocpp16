//go:build !unit && !integration

package dispatch_test

import (
	"context"
	"errors"
	"testing"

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

			dispatcher := newDispatcher(memstore.New(), nil)
			if test.status != "" {
				dispatcher = dispatch.New(dispatch.Config{
					Store:   memstore.New(),
					Decider: bootDecider{status: test.status},
					Now:     clock,
				})

				_, err := handle(t, dispatcher,
					ocpp16j.ActionBootNotification, bootPayload)
				if err != nil {
					t.Fatal(err)
				}
			}

			err := dispatcher.Sending(context.Background(), chargePointId,
				stationCall(t, test.action, `{}`))
			if !errors.Is(err, test.want) {
				t.Errorf("Sending() = %v, want %v", err, test.want)
			}
		})
	}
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
