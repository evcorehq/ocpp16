//go:build !functional && !integration

package outbound_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/evcorehq/ocpp16/outbound"
	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/changeavailability"
	"github.com/evcorehq/ocpp16messages/changeconfiguration"
	"github.com/evcorehq/ocpp16messages/clearcache"
	"github.com/evcorehq/ocpp16messages/datatransfer"
	"github.com/evcorehq/ocpp16messages/getconfiguration"
	"github.com/evcorehq/ocpp16messages/remotestarttransaction"
	"github.com/evcorehq/ocpp16messages/remotestoptransaction"
	"github.com/evcorehq/ocpp16messages/reset"
	"github.com/evcorehq/ocpp16messages/unlockconnector"
)

const messageId = "19223201"

// callOf reads payload as the request R, the way the Charge Point would
// read it, and returns the JSON text of the Call that sends it.
func callOf[R outbound.Request](t *testing.T, payload string) string {
	t.Helper()

	request, err := ocpp16j.DecodePayload[R](json.RawMessage(payload))
	if err != nil {
		t.Fatalf("DecodePayload: %v", err)
	}

	uniqueId, err := ocpp16j.NewUniqueId(messageId)
	if err != nil {
		t.Fatal(err)
	}

	call, err := outbound.NewCall(uniqueId, request)
	if err != nil {
		t.Fatalf("NewCall: %v", err)
	}

	text, err := json.Marshal(call)
	if err != nil {
		t.Fatal(err)
	}

	return string(text)
}

// Each Core operation of chapter 5 goes out as a Call with its own Action
// (OCPP-J 1.6, section 4.2.1, Table 4) and the payload of its .req message.
func TestNewCall_CoreOperations(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		call    func(t *testing.T, payload string) string
		payload string
		action  string
	}{
		{
			"section 5.2", callOf[changeavailability.Req],
			`{"connectorId":1,"type":"Inoperative"}`, "ChangeAvailability",
		},
		{
			"section 5.3", callOf[changeconfiguration.Req],
			`{"key":"HeartbeatInterval","value":"300"}`, "ChangeConfiguration",
		},
		{"section 5.4", callOf[clearcache.Req], `{}`, "ClearCache"},
		{
			"section 5.6", callOf[datatransfer.Req],
			`{"vendorId":"com.example","messageId":"Hello","data":"x"}`,
			"DataTransfer",
		},
		{
			"section 5.8", callOf[getconfiguration.Req],
			`{"key":["HeartbeatInterval"]}`, "GetConfiguration",
		},
		{
			"section 5.11", callOf[remotestarttransaction.Req],
			`{"connectorId":1,"idTag":"B4A63CDF"}`, "RemoteStartTransaction",
		},
		{
			"section 5.12", callOf[remotestoptransaction.Req],
			`{"transactionId":42}`, "RemoteStopTransaction",
		},
		{"section 5.14", callOf[reset.Req], `{"type":"Hard"}`, "Reset"},
		{
			"section 5.18", callOf[unlockconnector.Req],
			`{"connectorId":1}`, "UnlockConnector",
		},
	}

	for _, test := range tests {
		t.Run(test.action+", "+test.name, func(t *testing.T) {
			t.Parallel()

			want := fmt.Sprintf(
				`[2,%q,%q,%s]`, messageId, test.action, test.payload,
			)
			if got := test.call(t, test.payload); got != want {
				t.Errorf("got %s, want %s", got, want)
			}
		})
	}
}

// A value that no constructor returns does not encode, so no Call goes out.
func TestNewCall_ZeroRequest(t *testing.T) {
	t.Parallel()

	uniqueId, err := ocpp16j.NewUniqueId(messageId)
	if err != nil {
		t.Fatal(err)
	}

	_, err = outbound.NewCall(uniqueId, reset.Req{})
	if !errors.Is(err, ocpp16j.ErrInvalidMessage) {
		t.Errorf("got %v, want an error that wraps ErrInvalidMessage", err)
	}
}

// The CALLRESULT carries no Action (OCPP-J 1.6, section 4.2.2), so the
// caller names it, and DecodeConf reads the .conf of that Action.
func TestDecodeConf_CoreOperations(t *testing.T) {
	t.Parallel()

	tests := []struct {
		action  ocpp16j.Action
		payload string
		want    any
	}{
		{
			ocpp16j.ActionChangeAvailability,
			`{"status":"Scheduled"}`,
			changeavailability.Conf{},
		},
		{
			ocpp16j.ActionChangeConfiguration,
			`{"status":"RebootRequired"}`,
			changeconfiguration.Conf{},
		},
		{
			ocpp16j.ActionClearCache,
			`{"status":"Rejected"}`,
			clearcache.Conf{},
		},
		{
			ocpp16j.ActionDataTransfer,
			`{"status":"UnknownVendorId"}`,
			datatransfer.Conf{},
		},
		{
			ocpp16j.ActionGetConfiguration,
			`{"unknownKey":["Foo"]}`,
			getconfiguration.Conf{},
		},
		{
			ocpp16j.ActionRemoteStartTransaction,
			`{"status":"Accepted"}`,
			remotestarttransaction.Conf{},
		},
		{
			ocpp16j.ActionRemoteStopTransaction,
			`{"status":"Rejected"}`,
			remotestoptransaction.Conf{},
		},
		{ocpp16j.ActionReset, `{"status":"Accepted"}`, reset.Conf{}},
		{
			ocpp16j.ActionUnlockConnector,
			`{"status":"UnlockFailed"}`,
			unlockconnector.Conf{},
		},
	}

	for _, test := range tests {
		t.Run(test.action.String(), func(t *testing.T) {
			t.Parallel()

			checkConf(t, test.action, test.payload, test.want)
		})
	}
}

// checkConf checks that DecodeConf reads payload as a value of the type of
// want.
func checkConf(
	t *testing.T,
	action ocpp16j.Action,
	payload string,
	want any,
) {
	t.Helper()

	conf, err := outbound.DecodeConf(action, json.RawMessage(payload))
	if err != nil {
		t.Fatalf("DecodeConf: %v", err)
	}

	got, wantType := fmt.Sprintf("%T", conf), fmt.Sprintf("%T", want)
	if got != wantType {
		t.Errorf("got %s, want %s", got, wantType)
	}
}

// A field the message does not define is a FormationViolation (OCPP-J 1.6
// errata v1.0, item 3.1).
func TestDecodeConf_ExtraField(t *testing.T) {
	t.Parallel()

	_, err := outbound.DecodeConf(
		ocpp16j.ActionReset,
		json.RawMessage(`{"status":"Accepted","extra":1}`),
	)

	payloadErr, ok := errors.AsType[*ocpp16j.PayloadError](err)
	if !ok {
		t.Fatalf("got %v, want a *ocpp16j.PayloadError", err)
	}

	if payloadErr.ErrorCode != ocpp16j.ErrorCodeFormationViolation {
		t.Errorf("got %s, want FormationViolation", payloadErr.ErrorCode)
	}
}

// An Action outside the nine Core operations of chapter 5 has no
// confirmation here.
func TestDecodeConf_UnsupportedAction(t *testing.T) {
	t.Parallel()

	for _, action := range []ocpp16j.Action{
		ocpp16j.ActionBootNotification,
		ocpp16j.ActionTriggerMessage,
		"Unknown",
	} {
		_, err := outbound.DecodeConf(action, json.RawMessage(`{}`))
		if !errors.Is(err, outbound.ErrUnsupportedAction) {
			t.Errorf("%s: got %v, want ErrUnsupportedAction", action, err)
		}
	}
}
