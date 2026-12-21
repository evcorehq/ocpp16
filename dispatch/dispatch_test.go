//go:build !functional && !integration

package dispatch_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/evcorehq/ocpp16/dispatch"
	"github.com/evcorehq/ocpp16j"
)

const (
	messageId = "19223201"
	station   = "CP001"
	// now is the clock of the Central System in the tests.
	now = "2026-12-21T13:00:00Z"
)

// fixedNow returns now.
func fixedNow() time.Time {
	at, _ := time.Parse(time.RFC3339, now)

	return at
}

// newCall returns the Call with the given Action and Payload, as a Charge
// Point sends it.
func newCall(t *testing.T, action ocpp16j.Action, payload string) ocpp16j.Call {
	t.Helper()

	uniqueId, err := ocpp16j.NewUniqueId(messageId)
	if err != nil {
		t.Fatal(err)
	}

	call, err := ocpp16j.NewCall(uniqueId, action, json.RawMessage(payload))
	if err != nil {
		t.Fatal(err)
	}

	return call
}

// wire returns the JSON text of a message.
func wire(t *testing.T, message ocpp16j.Message) string {
	t.Helper()

	text, err := json.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}

	return string(text)
}

// withoutStore returns a Dispatcher without store or Decider. It answers
// every Call that needs neither.
func withoutStore() *dispatch.Dispatcher {
	return dispatch.New(dispatch.Config{
		Store:   nil,
		Decider: nil,
		Now:     fixedNow,
	})
}

// Table 7 of OCPP-J 1.6, section 4.2.3: an Action the receiver does not
// know is NotImplemented; one it knows and does not support is
// NotSupported.
func TestHandleCall_Action(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		action ocpp16j.Action
		want   string
	}{
		{
			"not one of the 28 Actions",
			"FooBar",
			`[4,"19223201","NotImplemented","Requested Action is not known ` +
				`by receiver",{}]`,
		},
		{
			"wrong case: Actions are case-sensitive (Table 4)",
			"heartbeat",
			`[4,"19223201","NotImplemented","Requested Action is not known ` +
				`by receiver",{}]`,
		},
		{
			"an operation the Central System initiates (chapter 5)",
			ocpp16j.ActionReset,
			`[4,"19223201","NotSupported","Requested Action is recognized ` +
				`but not supported by the receiver",{}]`,
		},
		{
			"an operation of another feature profile (section 3.3)",
			ocpp16j.ActionFirmwareStatusNotification,
			`[4,"19223201","NotSupported","Requested Action is recognized ` +
				`but not supported by the receiver",{}]`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			checkAnswer(t, newCall(t, test.action, `{}`), test.want)
		})
	}
}

// A Payload that breaks a rule gets the ErrorCode of Table 7 that ocpp16j
// names for the fault (OCPP-J 1.6, section 4.2.3).
func TestHandleCall_Payload(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		action  ocpp16j.Action
		payload string
		want    ocpp16j.ErrorCode
	}{
		{
			"a field the message does not define (errata v1.0, item 3.1)",
			ocpp16j.ActionHeartbeat, `{"foo":1}`,
			ocpp16j.ErrorCodeFormationViolation,
		},
		{
			"a required field is missing (section 6.3)",
			ocpp16j.ActionBootNotification, `{"chargePointVendor":"VendorX"}`,
			ocpp16j.ErrorCodeOccurenceConstraintViolation,
		},
		{
			"a string where the field is an integer (section 6.47)",
			ocpp16j.ActionStatusNotification,
			`{"connectorId":"1","errorCode":"NoError","status":"Available"}`,
			ocpp16j.ErrorCodeTypeConstraintViolation,
		},
		{
			"a status outside ChargePointStatus (section 7.7)",
			ocpp16j.ActionStatusNotification,
			`{"connectorId":1,"errorCode":"NoError","status":"Free"}`,
			ocpp16j.ErrorCodePropertyConstraintViolation,
		},
		{
			"an idTag longer than CiString20Type (section 6.1)",
			ocpp16j.ActionAuthorize, `{"idTag":"123456789012345678901"}`,
			ocpp16j.ErrorCodePropertyConstraintViolation,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			checkErrorCode(t, newCall(t, test.action, test.payload), test.want)
		})
	}
}

// Heartbeat.conf carries the current time of the Central System (OCPP 1.6,
// section 6.30).
func TestHandleCall_Heartbeat(t *testing.T) {
	t.Parallel()

	answer, err := withoutStore().HandleCall(
		context.Background(),
		station, newCall(t, ocpp16j.ActionHeartbeat, `{}`),
	)
	if err != nil {
		t.Fatal(err)
	}

	want := `[3,"19223201",{"currentTime":"` + now + `"}]`
	if got := wire(t, answer); got != want {
		t.Errorf(gotWant, got, want)
	}
}

// Without a Decider, Authorize and DataTransfer have no fallback: the
// Central System answers CALLERROR InternalError (ADR 0017) and reports why.
func TestHandleCall_NoDecider(t *testing.T) {
	t.Parallel()

	for action, payload := range map[ocpp16j.Action]string{
		ocpp16j.ActionAuthorize:    `{"idTag":"B4A63CDF"}`,
		ocpp16j.ActionDataTransfer: `{"vendorId":"com.example"}`,
	} {
		answer, err := withoutStore().HandleCall(
			context.Background(), station, newCall(t, action, payload),
		)
		if err == nil {
			t.Errorf("%s: err = nil, want the reason", action)
		}

		checkInternalError(t, answer)
	}
}

const (
	// gotWant is the message of a test that compares two values.
	gotWant = "got %s\nwant %s"
	// noFault is the message of a test that expects no fault of the
	// Central System.
	noFault = "err = %v, want nil"
)

// checkAnswer checks that the Dispatcher without store answers call with
// want, and reports no fault of its own.
func checkAnswer(t *testing.T, call ocpp16j.Call, want string) {
	t.Helper()

	answer, err := withoutStore().HandleCall(
		context.Background(), station, call,
	)
	if err != nil {
		t.Errorf(noFault, err)
	}

	if got := wire(t, answer); got != want {
		t.Errorf(gotWant, got, want)
	}
}

// checkErrorCode checks that the Dispatcher without store answers call with
// a CallError with the code want and the UniqueId of the Call, and reports
// no fault of its own: the fault is the Charge Point's.
func checkErrorCode(
	t *testing.T,
	call ocpp16j.Call,
	want ocpp16j.ErrorCode,
) {
	t.Helper()

	answer, err := withoutStore().HandleCall(
		context.Background(), station, call,
	)
	if err != nil {
		t.Errorf(noFault, err)
	}

	callError, isCallError := answer.(ocpp16j.CallError)
	if !isCallError {
		t.Fatalf("got %s, want a CallError", wire(t, answer))
	}

	if callError.ErrorCode() != want {
		t.Errorf(gotWant, callError.ErrorCode(), want)
	}

	if callError.UniqueId() != call.UniqueId() {
		t.Errorf("UniqueId %q, want %q", callError.UniqueId(), messageId)
	}
}

// checkInternalError checks that answer is a CALLERROR InternalError.
func checkInternalError(t *testing.T, answer ocpp16j.Message) {
	t.Helper()

	callError, isCallError := answer.(ocpp16j.CallError)
	if !isCallError ||
		callError.ErrorCode() != ocpp16j.ErrorCodeInternalError {
		t.Errorf("got %s, want CALLERROR InternalError", wire(t, answer))
	}
}
