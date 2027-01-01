//go:build !unit && !integration

package dispatch_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/decider"
	"github.com/evcorehq/ocpp16/dispatch"
	"github.com/evcorehq/ocpp16/memstore"
	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/authorize"
	"github.com/evcorehq/ocpp16messages/bootnotification"
	"github.com/evcorehq/ocpp16messages/datatransfer"
	"github.com/evcorehq/ocpp16messages/signcertificate"
	"github.com/evcorehq/ocpp16messages/starttransaction"
	"github.com/evcorehq/ocpp16messages/stoptransaction"
	types "github.com/evcorehq/ocpp16types"
)

// emptyDecider answers with the zero value, which has no status, and no error.
type emptyDecider struct{}

var _ decider.Decider = emptyDecider{}

func (emptyDecider) Authorize(
	context.Context, chargepoint.Identity, authorize.Req,
) (authorize.Conf, error) {
	return authorize.Conf{}, nil
}

func (emptyDecider) BootNotification(
	context.Context, chargepoint.Identity, bootnotification.Req,
) (bootnotification.Conf, error) {
	return bootnotification.Conf{}, nil
}

func (emptyDecider) DataTransfer(
	context.Context, chargepoint.Identity, datatransfer.Req,
) (datatransfer.Conf, error) {
	return datatransfer.Conf{}, nil
}

func (emptyDecider) SignCertificate(
	context.Context, chargepoint.Identity, signcertificate.Req,
) (signcertificate.Conf, error) {
	return signcertificate.Conf{}, nil
}

func (emptyDecider) StartTransaction(
	context.Context, chargepoint.Identity, starttransaction.Req,
) (types.IdTagInfo, error) {
	return types.IdTagInfo{}, nil
}

func (emptyDecider) StopTransaction(
	context.Context, chargepoint.Identity, stoptransaction.Req,
) (types.IdTagInfo, error) {
	return types.IdTagInfo{}, nil
}

// An answer without a status is no answer: the Charge Point gets the fallback
// of the spec, no event says that its CALL was wrong, and the caller gets the
// reason.
func TestHandleCall_EmptyAnswer(t *testing.T) {
	t.Parallel()

	const (
		internalError = `[4,"19223201","InternalError","An internal error ` +
			`occurred and the receiver was not able to process the ` +
			`requested Action successfully",{}]`
		pending = `[3,"19223201",{"currentTime":"` + centralSystemTime +
			`","interval":15,"status":"Pending"}]`
	)

	for action, test := range map[ocpp16j.Action]struct {
		payload string
		want    string
		events  []string
	}{
		ocpp16j.ActionAuthorize:    {tagPayload, internalError, nil},
		ocpp16j.ActionDataTransfer: {vendorPayload, internalError, nil},
		ocpp16j.ActionBootNotification: {
			bootPayload, pending, []string{"ChargePointBooted"},
		},
		ocpp16j.ActionSignCertificate: {
			`{"csr":"PEM"}`, `[3,"19223201",{"status":"Rejected"}]`, nil,
		},
		ocpp16j.ActionStartTransaction: {startPayload, internalError, nil},
		ocpp16j.ActionStopTransaction: {
			stopPayload, emptyConf, []string{transactionStopped},
		},
	} {
		t.Run(action.String(), func(t *testing.T) {
			t.Parallel()

			store := memstore.New()

			got, err := handle(t, dispatch.New(dispatch.Config{
				Store: store, Decider: emptyDecider{}, Now: clock,
				ReceivedAt: time.Time{},
			}), action, test.payload)
			if got != test.want || err == nil {
				t.Errorf("got %s, %v, want %s and the reason",
					got, err, test.want)
			}

			checkEvents(t, store, test.events...)
		})
	}
}

// timedDecider keeps the time that its context leaves for the answer.
type timedDecider struct {
	emptyDecider

	left chan<- time.Duration
}

func (d timedDecider) Authorize(
	ctx context.Context, _ chargepoint.Identity, _ authorize.Req,
) (authorize.Conf, error) {
	deadline, _ := ctx.Deadline()
	d.left <- time.Until(deadline)

	return authorize.Conf{}, errNoAnswer
}

// The Decider has DeciderTimeout for an answer.
func TestHandleCall_DeciderTimeout(t *testing.T) {
	t.Parallel()

	const (
		one    = 1
		margin = 5 * time.Second
	)

	left := make(chan time.Duration, one)

	_, err := handle(t, dispatch.New(dispatch.Config{
		Store:      memstore.New(),
		Decider:    timedDecider{emptyDecider: emptyDecider{}, left: left},
		Now:        clock,
		ReceivedAt: time.Time{},
	}), ocpp16j.ActionAuthorize, tagPayload)
	if !errors.Is(err, errNoAnswer) {
		t.Fatal(err)
	}

	got := <-left
	if got > dispatch.DeciderTimeout || got < dispatch.DeciderTimeout-margin {
		t.Errorf("the Decider has %v, want %v", got, dispatch.DeciderTimeout)
	}
}
