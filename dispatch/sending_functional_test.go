//go:build !unit && !integration

package dispatch_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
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
		// statusPayload is a StatusNotification.req of the main controller.
		statusPayload = `{"connectorId":0,"errorCode":"NoError",` +
			`"status":"Available"}`
	)

	never := takenTwice{first: false, second: false}
	once := takenTwice{first: true, second: false}
	always := takenTwice{first: true, second: true}

	for name, test := range map[string]struct {
		trigger ocpp16j.Action
		asked   string
		send    ocpp16j.Action
		payload string
		taken   takenTwice
	}{
		"same": {
			trigger, heartbeat, ocpp16j.ActionHeartbeat, noFields, once,
		},
		"another": {
			trigger, `"StatusNotification"`, ocpp16j.ActionHeartbeat, noFields,
			never,
		},
		"one connector": {
			trigger, `"StatusNotification","connectorId":0`,
			ocpp16j.ActionStatusNotification, statusPayload, once,
		},
		"every connector": {
			trigger, `"StatusNotification"`,
			ocpp16j.ActionStatusNotification, statusPayload, always,
		},
		// A Charge Point may repeat it (Security Whitepaper, A02.FR.17).
		"certificate": {
			extended, `"SignChargePointCertificate"`,
			ocpp16j.ActionSignCertificate, `{"csr":"x"}`, always,
		},
		"firmware status": {
			extended, `"FirmwareStatusNotification"`,
			ocpp16j.ActionSignedFirmwareStatusNotification,
			`{"status":"Idle"}`, once,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			dispatcher := registered(t, types.RegistrationStatusPending)

			ask(t, dispatcher, test.trigger, test.asked)
			answered(t, dispatcher, test.trigger, willSend)

			got := takesTwice(t, dispatcher, test.send, test.payload)
			if got != test.taken {
				t.Errorf("taken %v, want %v", got, test.taken)
			}
		})
	}
}

// takenTwice says whether the Dispatcher takes the same message twice.
type takenTwice struct {
	first, second bool
}

func takesTwice(
	t *testing.T,
	dispatcher *dispatch.Dispatcher,
	action ocpp16j.Action,
	payload string,
) takenTwice {
	t.Helper()

	return takenTwice{
		first:  takes(t, dispatcher, action, payload),
		second: takes(t, dispatcher, action, payload),
	}
}

// heartbeat is the message of a trigger for a Heartbeat.
const heartbeat = `"Heartbeat"`

// willSend is the status of a Charge Point that accepts a trigger.
const willSend = "Accepted"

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
			t, action, `{"requestedMessage":`+message+`}`,
		),
	)
	if err != nil {
		t.Fatal(err)
	}
}

// answered gives the Dispatcher the answer to the CALL with the Action. The
// Action is empty for an answer that came after the timeout.
func answered(
	t *testing.T,
	dispatcher *dispatch.Dispatcher,
	action ocpp16j.Action,
	status string,
) {
	t.Helper()

	answeredWith(t, dispatcher, action, `{"status":"`+status+`"}`)
}

// answeredWith is answered with a whole payload.
func answeredWith(
	t *testing.T,
	dispatcher *dispatch.Dispatcher,
	action ocpp16j.Action,
	payload string,
) {
	t.Helper()

	answer, err := ocpp16j.NewCallResult(
		stationCall(t, ocpp16j.ActionHeartbeat, noFields).UniqueId(),
		json.RawMessage(payload),
	)
	if err != nil {
		t.Fatal(err)
	}

	err = dispatcher.Answered(
		context.Background(), chargePointId, action, answer,
	)
	if err != nil {
		t.Fatal(err)
	}
}

// Only the answer that accepts the trigger lets the message in (section 5.17).
// It also counts when it came after the timeout of the CALL.
func TestDispatcher_Answered(t *testing.T) {
	t.Parallel()

	const trigger = ocpp16j.ActionTriggerMessage

	for name, test := range map[string]struct {
		action ocpp16j.Action
		status string
		taken  bool
	}{
		"accepted":     {trigger, willSend, true},
		"late":         {"", willSend, true},
		"rejected":     {trigger, "Rejected", false},
		"another CALL": {ocpp16j.ActionReset, willSend, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			dispatcher := registered(t, types.RegistrationStatusPending)
			ask(t, dispatcher, trigger, heartbeat)
			answered(t, dispatcher, test.action, test.status)

			got := takes(t, dispatcher, ocpp16j.ActionHeartbeat, noFields)
			if got != test.taken {
				t.Errorf("taken %t, want %t", got, test.taken)
			}
		})
	}
}

// A CALL with the message ID of an unanswered trigger ends it, also when the
// CALL asks for no message. Its late answer lets nothing in.
func TestDispatcher_Sending_sameMessageId(t *testing.T) {
	t.Parallel()

	dispatcher := registered(t, types.RegistrationStatusPending)
	ask(t, dispatcher, ocpp16j.ActionTriggerMessage, heartbeat)

	err := dispatcher.Sending(
		context.Background(), chargePointId,
		stationCall(t, ocpp16j.ActionReset, `{"type":"Soft"}`),
	)
	if err != nil {
		t.Fatal(err)
	}

	answered(t, dispatcher, "", willSend)

	if takes(t, dispatcher, ocpp16j.ActionHeartbeat, noFields) {
		t.Error("the answer to the Reset let a Heartbeat in")
	}
}

// The Central System can answer Pending after the trigger went out: at the
// first boot, or at a new one. It still instructed the Charge Point to send the
// message (section 4.2).
func TestDispatcher_Sending_beforePending(t *testing.T) {
	t.Parallel()

	chargePoints := memstore.New()
	dispatcher := dispatch.New(dispatch.Config{
		Store: chargePoints, Decider: nil, Now: clock, ReceivedAt: time.Time{},
	})

	for _, before := range []string{"none", willSend} {
		ask(t, dispatcher, ocpp16j.ActionTriggerMessage, heartbeat)
		boot(t, chargePoints, types.RegistrationStatusPending)
		answered(t, dispatcher, ocpp16j.ActionTriggerMessage, willSend)

		if !takes(t, dispatcher, ocpp16j.ActionHeartbeat, noFields) {
			t.Errorf("status before %s: the message was refused", before)
		}

		if takes(t, dispatcher, ocpp16j.ActionHeartbeat, noFields) {
			t.Errorf("status before %s: a second one was taken", before)
		}

		boot(t, chargePoints, types.RegistrationStatusAccepted)
	}
}

// boot lets the Charge Point boot, and answers with the status.
func boot(
	t *testing.T,
	chargePoints dispatch.Store,
	status types.RegistrationStatus,
) {
	t.Helper()

	_, err := handle(t, dispatch.New(dispatch.Config{
		Store: chargePoints,
		Decider: bootDecider{
			fakeDecider: *answering(), status: status,
		},
		Now: clock, ReceivedAt: time.Time{},
	}), ocpp16j.ActionBootNotification, bootPayload)
	if err != nil {
		t.Fatal(err)
	}
}

// No answer can belong to a CALL that never went out (section 4.2).
func TestDispatcher_Discard(t *testing.T) {
	t.Parallel()

	dispatcher := registered(t, types.RegistrationStatusPending)
	ask(t, dispatcher, ocpp16j.ActionTriggerMessage, heartbeat)

	err := dispatcher.Discard(
		context.Background(), chargePointId,
		stationCall(t, ocpp16j.ActionHeartbeat, noFields).UniqueId().String(),
	)
	if err != nil {
		t.Fatal(err)
	}

	answered(t, dispatcher, "", willSend)

	if takes(t, dispatcher, ocpp16j.ActionHeartbeat, noFields) {
		t.Error("the CALL never went out, and it let a Heartbeat in")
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

// Only a valid answer accepts a trigger (OCPP-J 1.6, errata v1.0, item 3.1).
// One that breaks a rule does not, also when it looks like Accepted, and also
// when it came after the timeout.
func TestDispatcher_Answered_invalid(t *testing.T) {
	t.Parallel()

	const trigger = ocpp16j.ActionTriggerMessage

	for _, action := range []ocpp16j.Action{
		trigger, ocpp16j.ActionExtendedTriggerMessage, "",
	} {
		for _, payload := range []string{
			`{"STATUS":"Accepted"}`,
			`{"status":"accepted"}`,
			`{"status":"Accepted","other":1}`,
			noFields,
		} {
			dispatcher := registered(t, types.RegistrationStatusPending)
			ask(t, dispatcher, trigger, heartbeat)
			answeredWith(t, dispatcher, action, payload)

			if takes(t, dispatcher, ocpp16j.ActionHeartbeat, noFields) {
				t.Errorf("%q, %s: the Heartbeat is taken", action, payload)
			}
		}
	}
}

// failingSave is a store whose save number fails fails.
type failingSave struct {
	*memstore.Store

	saves, fails int
}

func (s *failingSave) SaveChargePoint(
	ctx context.Context,
	chargePoint chargepoint.ChargePoint,
	saved ...events.Record,
) error {
	s.saves++
	if s.saves == s.fails {
		return errStore
	}

	//nolint:wrapcheck // a test double
	return s.Store.SaveChargePoint(ctx, chargePoint, saved...)
}

// The Charge Point may send the message of a trigger once (section 4.2). So the
// Central System answers it with a CALLRESULT only when the store has the end
// of the trigger. After the CALLERROR the Charge Point can send it again.
func TestDispatcher_HandleCall_triggerNotEnded(t *testing.T) {
	t.Parallel()

	const (
		trigger = ocpp16j.ActionTriggerMessage
		status  = ocpp16j.ActionStatusNotification
		payload = `{"connectorId":0,"errorCode":"NoError",` +
			`"status":"Available"}`
		// The handler saves the status, and then the trigger ends.
		endOfTrigger = 2
	)

	saves := new(failingSave)
	saves.Store = memstore.New()

	dispatcher := dispatch.New(dispatch.Config{
		Store: saves,
		Decider: bootDecider{
			fakeDecider: *answering(),
			status:      types.RegistrationStatusPending,
		},
		Now: clock, ReceivedAt: time.Time{},
	})

	_, err := handle(t, dispatcher, ocpp16j.ActionBootNotification, bootPayload)
	if err != nil {
		t.Fatal(err)
	}

	ask(t, dispatcher, trigger, `"StatusNotification","connectorId":0`)
	answered(t, dispatcher, trigger, willSend)

	saves.fails = saves.saves + endOfTrigger

	answer, err := handle(t, dispatcher, status, payload)
	if !strings.Contains(answer, "InternalError") ||
		!errors.Is(err, errStore) {
		t.Errorf("got %s, %v; want InternalError and the fault", answer, err)
	}

	got := takesTwice(t, dispatcher, status, payload)
	if got != (takenTwice{first: true, second: false}) {
		t.Errorf("taken %v, want once", got)
	}
}
