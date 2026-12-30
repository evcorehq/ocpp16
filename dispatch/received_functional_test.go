//go:build !unit && !integration

package dispatch_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/dispatch"
	"github.com/evcorehq/ocpp16/memstore"
	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/bootnotification"
)

// slowDecider answers a BootNotification after a pause: it moves the clock.
type slowDecider struct {
	emptyDecider

	clock *time.Time
}

func (s slowDecider) BootNotification(
	ctx context.Context,
	identity chargepoint.Identity,
	request bootnotification.Req,
) (bootnotification.Conf, error) {
	*s.clock = s.clock.Add(time.Minute)

	return s.emptyDecider.BootNotification(ctx, identity, request)
}

// The event tells when the message arrived. currentTime is the time after the
// answer of the Decider, because the Charge Point sets its clock with it.
func TestDispatcher_ReceivedAt(t *testing.T) {
	t.Parallel()

	received := clock()
	current := received.Add(time.Minute)
	store := memstore.New()
	dispatcher := dispatch.New(dispatch.Config{
		Store:      store,
		Decider:    slowDecider{emptyDecider: emptyDecider{}, clock: &current},
		Now:        func() time.Time { return current },
		ReceivedAt: received,
	})

	// The empty answer gives the fallback Pending, with a fault.
	got, _ := handle(
		t, dispatcher, ocpp16j.ActionBootNotification, bootPayload,
	)

	if !strings.Contains(got, current.UTC().Format(time.RFC3339)) {
		t.Errorf("got %s, want the current time", got)
	}

	first := store.Events()[0] //nolint:revive // the first event
	if !first.ReceivedAt.Equal(received) {
		t.Errorf("event at %s, want %s", first.ReceivedAt, received)
	}
}
