//go:build !unit && !integration

package credentials_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/credentials"
	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocppcore"
	"github.com/evcorehq/ocppsecurity"
)

const (
	station     = "CP001"
	messageID   = "change-1"
	passwordKey = "AuthorizationKey"
	profileKey  = "SecurityProfile"
	changeKey   = "ChangeConfiguration"
	hexKey      = "0001020304050607FFFFFFFFFFFFFFFFFFFFFFFF"
	sent        = "sent"
	accepted    = "Accepted"
	discarded   = "discard CP001 change-1"
)

var errBroken = errors.New("broken")

// journal is a Store and a Caller that writes down what it is asked, in
// order.
type journal struct {
	failure error
	hash    ocppsecurity.KeyHash
	lines   []string
}

func (j *journal) ProposeAuthorizationKey(
	_ context.Context,
	identity chargepoint.Identity,
	id string,
	hash ocppsecurity.KeyHash,
) error {
	j.hash = hash

	return j.add("key %s %s", identity, id)
}

func (j *journal) ProposeSecurityProfile(
	_ context.Context,
	identity chargepoint.Identity,
	id string,
	profile ocppsecurity.Profile,
) error {
	return j.add("profile %s %s %d", identity, id, profile)
}

func (j *journal) Accept(
	_ context.Context,
	identity chargepoint.Identity,
	id string,
) error {
	return j.add("accept %s %s", identity, id)
}

func (j *journal) Discard(
	_ context.Context,
	identity chargepoint.Identity,
	id string,
) error {
	return j.add("discard %s %s", identity, id)
}

//nolint:ireturn // the answer is a CallResult.
func (j *journal) Call(
	_ context.Context,
	_ chargepoint.Identity,
	call ocpp16j.Call,
) (ocpp16j.Message, error) {
	j.lines = append(j.lines, sent)

	return ocpp16j.NewCallResult(
		call.UniqueId(), json.RawMessage(`{"status":"Accepted"}`),
	)
}

func (j *journal) add(format string, args ...any) error {
	j.lines = append(j.lines, fmt.Sprintf(format, args...))

	return j.failure
}

func newCall(t *testing.T, action ocpp16j.Action, payload string) ocpp16j.Call {
	t.Helper()

	call, err := ocpp16j.NewCall(
		uniqueID(t), action, json.RawMessage(payload),
	)
	if err != nil {
		t.Fatalf("NewCall: %v", err)
	}

	return call
}

func uniqueID(t *testing.T) ocpp16j.UniqueId {
	t.Helper()

	id, err := ocpp16j.NewUniqueId(messageID)
	if err != nil {
		t.Fatalf("NewUniqueId: %v", err)
	}

	return id
}

func change(key, value string) string {
	return fmt.Sprintf(`{"key":%q,"value":%q}`, key, value)
}

// The change is stored before the CALL is sent, so the new password works
// also when the answer is lost (Security Whitepaper, use cases A01 and
// A05). Any other CALL passes.
func TestCaller_proposesFirst(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		action  ocpp16j.Action
		payload string
		want    []string
	}{
		"key": {
			action:  ocpp16j.ActionChangeConfiguration,
			payload: change(passwordKey, hexKey),
			want:    []string{"key CP001 change-1", sent},
		},
		"key name in lower case": {
			action:  ocpp16j.ActionChangeConfiguration,
			payload: change("authorizationkey", hexKey),
			want:    []string{"key CP001 change-1", sent},
		},
		"profile": {
			action:  ocpp16j.ActionChangeConfiguration,
			payload: change(profileKey, "2"),
			want:    []string{"profile CP001 change-1 2", sent},
		},
		"another key": {
			action:  ocpp16j.ActionChangeConfiguration,
			payload: change("HeartbeatInterval", "300"),
			want:    []string{sent},
		},
		"another Action": {
			action:  ocpp16j.ActionReset,
			payload: `{"type":"Hard"}`,
			want:    []string{sent},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var log journal

			caller := credentials.NewCaller(&log, &log)

			_, err := caller.Call(
				t.Context(), station, newCall(t, test.action, test.payload),
			)
			if err != nil || !slices.Equal(log.lines, test.want) {
				t.Errorf("did %q, %v; want %q", log.lines, err, test.want)
			}
		})
	}
}

// The store gets a hash of the bytes that the station sends as its password
// (A00.FR.205 and A01.FR.08).
func TestCaller_hashesKey(t *testing.T) {
	t.Parallel()

	var log journal

	_, err := credentials.NewCaller(&log, &log).Call(
		t.Context(), station, newCall(t, ocpp16j.ActionChangeConfiguration,
			change(passwordKey, "30313233343536373839414243444546")),
	)
	if err != nil {
		t.Fatalf("Call: %v", err)
	}

	// CP001:0123456789ABCDEF
	err = log.hash.CheckBasic(
		"Basic Q1AwMDE6MDEyMzQ1Njc4OUFCQ0RFRg==", station,
	)
	if err != nil {
		t.Errorf("CheckBasic: %v", err)
	}
}

// A value that the spec does not allow is not sent.
func TestCaller_invalidValue(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"short key":           change(passwordKey, "0001"),
		"key that is not hex": change(passwordKey, "secret password!"),
		"unknown profile":     change(profileKey, "4"),
		"profile in words":    change(profileKey, "two"),
	}

	for name, payload := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var log journal

			_, err := credentials.NewCaller(&log, &log).Call(
				t.Context(), station,
				newCall(t, ocpp16j.ActionChangeConfiguration, payload),
			)
			if !errors.Is(err, credentials.ErrInvalidValue) {
				t.Errorf("Call: %v, want ErrInvalidValue", err)
			}

			wantNothing(t, &log)
		})
	}
}

func wantNothing(t *testing.T, log *journal) {
	t.Helper()

	if log.lines != nil {
		t.Errorf("did %q, want nothing", log.lines)
	}
}

// A ChangeConfiguration.req that cannot be read is not sent.
func TestCaller_invalidPayload(t *testing.T) {
	t.Parallel()

	var log journal

	_, err := credentials.NewCaller(&log, &log).Call(
		t.Context(), station,
		newCall(t, ocpp16j.ActionChangeConfiguration, `{}`),
	)
	if err == nil || log.lines != nil {
		t.Errorf("Call: %v, did %q; want an error and nothing", err, log.lines)
	}
}

// When the store fails, the change is not sent.
func TestCaller_storeFails(t *testing.T) {
	t.Parallel()

	for _, payload := range []string{
		change(passwordKey, hexKey), change(profileKey, "1"),
	} {
		var log journal

		log.failure = errBroken

		_, err := credentials.NewCaller(&log, &log).Call(
			t.Context(), station,
			newCall(t, ocpp16j.ActionChangeConfiguration, payload),
		)
		if !errors.Is(err, errBroken) || slices.Contains(log.lines, sent) {
			t.Errorf("Call: %v, did %q; want errBroken", err, log.lines)
		}
	}
}

// A01.FR.03: on Accepted the new password replaces the old one. A01.FR.04:
// on any refusal the old one stays. RebootRequired leaves the change open
// until the station connects with it.
func TestAnswered(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		action string
		answer ocpp16j.Message
		want   []string
	}{
		"Accepted": {
			changeKey, result(t, accepted), []string{"accept CP001 change-1"},
		},
		"Rejected": {
			changeKey, result(t, "Rejected"),
			[]string{discarded},
		},
		"NotSupported": {
			changeKey, result(t, "NotSupported"),
			[]string{discarded},
		},
		"RebootRequired": {changeKey, result(t, "RebootRequired"), nil},
		"unreadable":     {changeKey, result(t, "Perhaps"), nil},
		"CALLERROR": {
			changeKey, callError(t), []string{discarded},
		},
		"another Action": {"Reset", result(t, accepted), nil},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var log journal

			err := credentials.Answered(&log)(
				t.Context(), station, pending(test.action), test.answer,
			)
			if err != nil || !slices.Equal(log.lines, test.want) {
				t.Errorf("did %q, %v; want %q", log.lines, err, test.want)
			}
		})
	}
}

func TestAnswered_storeFails(t *testing.T) {
	t.Parallel()

	for _, answer := range []ocpp16j.Message{
		result(t, accepted), callError(t),
	} {
		var log journal

		log.failure = errBroken

		err := credentials.Answered(&log)(
			t.Context(), station, pending(changeKey), answer,
		)
		if !errors.Is(err, errBroken) {
			t.Errorf("Answered: %v, want errBroken", err)
		}
	}
}

func pending(action string) ocppcore.PendingCall {
	var call ocppcore.PendingCall

	call.MessageId, call.Action = messageID, action

	return call
}

func result(t *testing.T, status string) ocpp16j.CallResult {
	t.Helper()

	message, err := ocpp16j.NewCallResult(
		uniqueID(t), json.RawMessage(fmt.Sprintf(`{"status":%q}`, status)),
	)
	if err != nil {
		t.Fatalf("NewCallResult: %v", err)
	}

	return message
}

func callError(t *testing.T) ocpp16j.CallError {
	t.Helper()

	message, err := ocpp16j.NewCallError(
		uniqueID(t), ocpp16j.ErrorCodeNotSupported, "", json.RawMessage(`{}`),
	)
	if err != nil {
		t.Fatalf("NewCallError: %v", err)
	}

	return message
}
