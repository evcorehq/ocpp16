//go:build !functional && !integration

package outbound_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp16/outbound"
	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/cancelreservation"
	"github.com/evcorehq/ocpp16messages/certificatesigned"
	"github.com/evcorehq/ocpp16messages/changeavailability"
	"github.com/evcorehq/ocpp16messages/changeconfiguration"
	"github.com/evcorehq/ocpp16messages/clearcache"
	"github.com/evcorehq/ocpp16messages/clearchargingprofile"
	"github.com/evcorehq/ocpp16messages/datatransfer"
	"github.com/evcorehq/ocpp16messages/deletecertificate"
	"github.com/evcorehq/ocpp16messages/extendedtriggermessage"
	"github.com/evcorehq/ocpp16messages/getcompositeschedule"
	"github.com/evcorehq/ocpp16messages/getconfiguration"
	"github.com/evcorehq/ocpp16messages/getdiagnostics"
	"github.com/evcorehq/ocpp16messages/getinstalledcertificateids"
	"github.com/evcorehq/ocpp16messages/getlocallistversion"
	"github.com/evcorehq/ocpp16messages/getlog"
	"github.com/evcorehq/ocpp16messages/installcertificate"
	"github.com/evcorehq/ocpp16messages/remotestarttransaction"
	"github.com/evcorehq/ocpp16messages/remotestoptransaction"
	"github.com/evcorehq/ocpp16messages/reservenow"
	"github.com/evcorehq/ocpp16messages/reset"
	"github.com/evcorehq/ocpp16messages/sendlocallist"
	"github.com/evcorehq/ocpp16messages/setchargingprofile"
	"github.com/evcorehq/ocpp16messages/signedupdatefirmware"
	"github.com/evcorehq/ocpp16messages/triggermessage"
	"github.com/evcorehq/ocpp16messages/unlockconnector"
	"github.com/evcorehq/ocpp16messages/updatefirmware"
)

// separator is between the parts of a subtest name.
const separator = " "

const (
	messageId = "19223201"
	// noFields is the payload of a message without fields.
	noFields = `{}`
)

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

// callCase is one operation with the payload of its .req and its Action.
type callCase struct {
	name    string
	call    func(t *testing.T, payload string) string
	payload string
	action  string
}

// Each Core operation of chapter 5 goes out as a Call with its own Action
// (OCPP-J 1.6, section 4.2.1, Table 4) and the payload of its .req message.
func TestNewCall_CoreOperations(t *testing.T) {
	t.Parallel()

	tests := []callCase{
		{
			"section 5.2", callOf[changeavailability.Req],
			`{"connectorId":1,"type":"Inoperative"}`, "ChangeAvailability",
		},
		{
			"section 5.3", callOf[changeconfiguration.Req],
			`{"key":"HeartbeatInterval","value":"300"}`, "ChangeConfiguration",
		},
		{"section 5.4", callOf[clearcache.Req], noFields, "ClearCache"},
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
		t.Run(test.action+separator+test.name, func(t *testing.T) {
			t.Parallel()

			checkCall(t, test)
		})
	}
}

// The operations of the Security Whitepaper go out the same way.
func TestNewCall_SecurityOperations(t *testing.T) {
	t.Parallel()

	tests := []callCase{
		{
			"section 5.1", callOf[certificatesigned.Req],
			`{"certificateChain":` + quotedPEM + "}", "CertificateSigned",
		},
		{
			"section 5.5", callOf[extendedtriggermessage.Req],
			`{"requestedMessage":"SignChargePointCertificate"}`,
			"ExtendedTriggerMessage",
		},
		{
			"section 5.3", callOf[deletecertificate.Req],
			`{"certificateHashData":{"hashAlgorithm":"SHA256",` +
				`"issuerNameHash":"AA","issuerKeyHash":"BB",` +
				`"serialNumber":"FFF"}}`, "DeleteCertificate",
		},
		{
			"section 5.7", callOf[getinstalledcertificateids.Req],
			`{"certificateType":"ManufacturerRootCertificate"}`,
			"GetInstalledCertificateIds",
		},
		{
			"section 5.9", callOf[getlog.Req],
			`{"logType":"SecurityLog","requestId":1,` +
				`"log":{"remoteLocation":"https://example.com"}}`, "GetLog",
		},
		{
			"section 5.11", callOf[installcertificate.Req],
			`{"certificateType":"CentralSystemRootCertificate",` +
				`"certificate":` + quotedPEM + "}", "InstallCertificate",
		},
		{
			"section 5.21", callOf[signedupdatefirmware.Req],
			`{"requestId":1,"firmware":{"location":"https://example.com",` +
				`"retrieveDateTime":"2026-12-21T13:00:00Z",` +
				`"signingCertificate":` + quotedPEM + `,"signature":"AA=="}}`,
			"SignedUpdateFirmware",
		},
	}

	for _, test := range tests {
		t.Run(test.action+separator+test.name, func(t *testing.T) {
			t.Parallel()

			checkCall(t, test)
		})
	}
}

// The operations of the Smart Charging profile go out the same way.
func TestNewCall_SmartCharging(t *testing.T) {
	t.Parallel()

	tests := []callCase{
		{
			"section 5.5", callOf[clearchargingprofile.Req],
			`{"id":1}`, "ClearChargingProfile",
		},
		{
			"section 5.7", callOf[getcompositeschedule.Req],
			`{"connectorId":1,"duration":3600}`, "GetCompositeSchedule",
		},
		{
			"section 5.16", callOf[setchargingprofile.Req],
			`{"connectorId":1,"csChargingProfiles":{"chargingProfileId":1,` +
				`"stackLevel":0,"chargingProfilePurpose":"TxDefaultProfile",` +
				`"chargingProfileKind":"Relative","chargingSchedule":` +
				`{"chargingRateUnit":"A","chargingSchedulePeriod":` +
				`[{"startPeriod":0,"limit":16.5}]}}}`,
			"SetChargingProfile",
		},
	}

	for _, test := range tests {
		t.Run(test.action+separator+test.name, func(t *testing.T) {
			t.Parallel()

			checkCall(t, test)
		})
	}
}

// The operations of the other feature profiles (section 3.3, Table 2) go out
// the same way.
func TestNewCall_OtherProfiles(t *testing.T) {
	t.Parallel()

	tests := []callCase{
		{
			"section 5.1", callOf[cancelreservation.Req],
			`{"reservationId":7}`, "CancelReservation",
		},
		{
			"section 5.9", callOf[getdiagnostics.Req],
			`{"location":"ftp://example.com/logs","retries":2}`,
			"GetDiagnostics",
		},
		{
			"section 5.10", callOf[getlocallistversion.Req],
			noFields, "GetLocalListVersion",
		},
		{
			"section 5.13", callOf[reservenow.Req],
			`{"connectorId":1,"expiryDate":"2026-12-21T13:00:00Z",` +
				`"idTag":"B4A63CDF","reservationId":7}`,
			"ReserveNow",
		},
		{
			"section 5.15", callOf[sendlocallist.Req],
			`{"listVersion":3,"localAuthorizationList":` +
				`[{"idTag":"B4A63CDF"}],"updateType":"Differential"}`,
			"SendLocalList",
		},
		{
			"section 5.17", callOf[triggermessage.Req],
			`{"requestedMessage":"Heartbeat"}`, "TriggerMessage",
		},
		{
			"section 5.19", callOf[updatefirmware.Req],
			`{"location":"https://example.com/fw",` +
				`"retrieveDate":"2026-12-21T13:00:00Z"}`,
			"UpdateFirmware",
		},
	}

	for _, test := range tests {
		t.Run(test.action+separator+test.name, func(t *testing.T) {
			t.Parallel()

			checkCall(t, test)
		})
	}
}

// checkCall checks the JSON text of the Call of test.
func checkCall(t *testing.T, test callCase) {
	t.Helper()

	want := fmt.Sprintf(`[2,%q,%q,%s]`, messageId, test.action, test.payload)
	if got := test.call(t, test.payload); got != want {
		t.Errorf("got %s, want %s", got, want)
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

// The rules for the connector and the transaction of a charging profile
// (sections 3.13.1 and 5.16). A RemoteStartTransaction.req has no transactionId
// yet (section 5.16.2).
func TestNewCall_ChargingProfileRules(t *testing.T) {
	t.Parallel()

	const (
		maxProfile = "ChargePointMaxProfile"
		txProfile  = "TxProfile"
		inTx       = `"transactionId":42,`
		noTx       = ""
		station    = "0"
		connector  = "1"
	)

	tests := map[string]struct {
		send func(t *testing.T, payload string) error
		text string
		want error
	}{
		"ChargePointMaxProfile on connector 0": {
			newCallError[setchargingprofile.Req],
			profileOn(station, maxProfile, noTx), nil,
		},
		"ChargePointMaxProfile on connector 1": {
			newCallError[setchargingprofile.Req],
			profileOn(connector, maxProfile, noTx), outbound.ErrInvalidRequest,
		},
		"TxDefaultProfile on connector 0": {
			newCallError[setchargingprofile.Req],
			profileOn(station, "TxDefaultProfile", noTx), nil,
		},
		"TxProfile on connector 1": {
			newCallError[setchargingprofile.Req],
			profileOn(connector, txProfile, inTx), nil,
		},
		"TxProfile on connector 0": {
			newCallError[setchargingprofile.Req],
			profileOn(station, txProfile, inTx), outbound.ErrInvalidRequest,
		},
		"TxProfile without transactionId": {
			newCallError[setchargingprofile.Req],
			profileOn(connector, txProfile, noTx), outbound.ErrInvalidRequest,
		},
		"RemoteStartTransaction without transactionId": {
			newCallError[remotestarttransaction.Req],
			startWith(noTx), nil,
		},
		"RemoteStartTransaction with transactionId": {
			newCallError[remotestarttransaction.Req],
			startWith(inTx), outbound.ErrInvalidRequest,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := test.send(t, test.text)
			if !errors.Is(err, test.want) {
				t.Errorf("got %v, want %v", err, test.want)
			}
		})
	}
}

// newCallError reads payload as the request R, and returns the error of
// NewCall.
func newCallError[R outbound.Request](t *testing.T, payload string) error {
	t.Helper()

	request, err := ocpp16j.DecodePayload[R](json.RawMessage(payload))
	if err != nil {
		t.Fatalf("DecodePayload: %v", err)
	}

	uniqueId, err := ocpp16j.NewUniqueId(messageId)
	if err != nil {
		t.Fatal(err)
	}

	_, err = outbound.NewCall(uniqueId, request)
	checkSameRule(t, uniqueId, request, payload, err)

	return err //nolint:wrapcheck // the test checks it
}

// checkSameRule checks that CheckCall finds the fault that NewCall found in the
// request.
func checkSameRule(
	t *testing.T,
	uniqueId ocpp16j.UniqueId,
	request any,
	payload string,
	want error,
) {
	t.Helper()

	action := ocpp16j.ActionSetChargingProfile
	if _, isStart := request.(remotestarttransaction.Req); isStart {
		action = ocpp16j.ActionRemoteStartTransaction
	}

	call, err := ocpp16j.NewCall(uniqueId, action, json.RawMessage(payload))
	if err != nil {
		t.Fatal(err)
	}

	got := outbound.CheckCall(call)
	if errors.Is(got, outbound.ErrInvalidRequest) != (want != nil) ||
		(got == nil) != (want == nil) {
		t.Errorf("CheckCall() = %v, want %v", got, want)
	}
}

// CheckCall refuses a Payload that does not fit its message, and a message that
// the Central System does not send.
func TestCheckCall(t *testing.T) {
	t.Parallel()

	uniqueId, err := ocpp16j.NewUniqueId(messageId)
	if err != nil {
		t.Fatal(err)
	}

	for action, want := range map[ocpp16j.Action]error{
		ocpp16j.ActionClearCache: nil,
		ocpp16j.ActionReset:      ocpp16j.ErrInvalidMessage,
		ocpp16j.ActionHeartbeat:  outbound.ErrUnsupportedAction,
	} {
		call, err := ocpp16j.NewCall(uniqueId, action, json.RawMessage(`{}`))
		if err != nil {
			t.Fatal(err)
		}

		got := outbound.CheckCall(call)
		if !errors.Is(got, want) {
			t.Errorf("%s: got %v, want %v", action, got, want)
		}
	}
}

// "ID of the first connector MUST be 1", and "ConnectorId 0 is reserved for
// addressing the entire Charge Point" (section 3.8). No connector is under 0.
func TestCheckCall_negativeConnector(t *testing.T) {
	t.Parallel()

	uniqueId, err := ocpp16j.NewUniqueId(messageId)
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		action  ocpp16j.Action
		payload string
	}{
		{
			ocpp16j.ActionSetChargingProfile,
			profileOn("-1", "TxDefaultProfile", ""),
		},
		{
			// No connector is negative, whatever the purpose (section 3.8).
			ocpp16j.ActionSetChargingProfile,
			profileOn("-1", "TxProfile", `"transactionId":42,`),
		},
		{
			ocpp16j.ActionGetCompositeSchedule,
			`{"connectorId":-1,"duration":60}`,
		},
		{ocpp16j.ActionClearChargingProfile, `{"connectorId":-1}`},
	} {
		call, err := ocpp16j.NewCall(
			uniqueId, test.action, json.RawMessage(test.payload),
		)
		if err != nil {
			t.Fatal(err)
		}

		err = outbound.CheckCall(call)
		if !errors.Is(err, outbound.ErrInvalidRequest) {
			t.Errorf("%s: got %v, want %v", test.payload, err,
				outbound.ErrInvalidRequest)
		}
	}
}

// profileOn returns a SetChargingProfile.req. transaction is the field
// transactionId, or empty.
func profileOn(connector, purpose, transaction string) string {
	return `{"connectorId":` + connector + `,"csChargingProfiles":` +
		chargingProfile(purpose, transaction) + `}`
}

// startWith returns a RemoteStartTransaction.req with a TxProfile.
func startWith(transaction string) string {
	return `{"connectorId":1,"idTag":"B4A63CDF","chargingProfile":` +
		chargingProfile("TxProfile", transaction) + `}`
}

func chargingProfile(purpose, transaction string) string {
	return `{"chargingProfileId":1,` + transaction + `"stackLevel":0,` +
		`"chargingProfilePurpose":"` + purpose + `",` +
		`"chargingProfileKind":"Relative","chargingSchedule":` +
		`{"chargingRateUnit":"A","chargingSchedulePeriod":` +
		`[{"startPeriod":0,"limit":16.5}]}}`
}

// The Charge Point verifies the firmware with both fields: "the Central System
// SHALL include the Firmware Signing certificate" (Security Whitepaper,
// L01.FR.11), and "Firmware updates SHALL be digitally protected" (L01.FR.09).
func TestCheckCall_firmware(t *testing.T) {
	t.Parallel()

	const certificate, signature = certificatePEM, "c2ln"

	err := checkFirmware(t, certificate, signature)
	if err != nil {
		t.Errorf("a signed firmware: %v", err)
	}

	for rule, err := range map[string]error{
		"L01.FR.11":  checkFirmware(t, "", signature),
		"L01.FR.09":  checkFirmware(t, certificate, ""),
		"A00.FR.507": checkFirmware(t, "3082", signature),
		// "Base64 encoded firmware signature" (section 6.9).
		"no base64": checkFirmware(t, certificate, "!!"),
	} {
		if !errors.Is(err, outbound.ErrInvalidRequest) {
			t.Errorf("%s: got %v", rule, err)
		}
	}
}

const (
	// certificatePEM is the smallest text that is a certificate in PEM format
	// for the outbound package, which does not read its fields.
	certificatePEM = "-----BEGIN CERTIFICATE-----\nMAA=\n" +
		"-----END CERTIFICATE-----\n"
	// quotedPEM is the same as a JSON string.
	quotedPEM = `"-----BEGIN CERTIFICATE-----\nMAA=\n` +
		`-----END CERTIFICATE-----\n"`
)

// "The certificates SHALL be stored and transmitted in the X.509 format encoded
// in Privacy-Enhanced Mail (PEM) format" (Security Whitepaper, A00.FR.507).
func TestCheckCall_certificate(t *testing.T) {
	t.Parallel()

	const key = "-----BEGIN PRIVATE KEY-----\nMAA=\n-----END PRIVATE KEY-----\n"

	for name, test := range map[string]struct {
		certificate string
		want        error
	}{
		"one":               {certificatePEM, nil},
		"two":               {certificatePEM + certificatePEM, nil},
		"with a text first": {"subject=CN=A\n" + certificatePEM, nil},
		"empty":             {"", outbound.ErrInvalidRequest},
		"DER in hex":        {"3082", outbound.ErrInvalidRequest},
		"a private key":     {key, outbound.ErrInvalidRequest},
		"with a key":        {certificatePEM + key, outbound.ErrInvalidRequest},
		"with a marker in the text": {
			"made with -----BEGIN CERTIFICATE-----\n" + certificatePEM, nil,
		},
		"with a broken key first": {
			strings.ReplaceAll(key, "MAA=", "?") + certificatePEM,
			outbound.ErrInvalidRequest,
		},
		"with an indented key first": {
			"  " + key + certificatePEM, outbound.ErrInvalidRequest,
		},
		"with a text last": {certificatePEM + "x", outbound.ErrInvalidRequest},
		"no ASN.1": {
			strings.ReplaceAll(certificatePEM, "MAA=", "AAAA"),
			outbound.ErrInvalidRequest,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			wantChecked(t, ocpp16j.ActionCertificateSigned, test.want,
				fmt.Sprintf(`{"certificateChain":%q}`, test.certificate))
			wantChecked(t, ocpp16j.ActionInstallCertificate, test.want,
				fmt.Sprintf(`{"certificateType":`+
					`"CentralSystemRootCertificate","certificate":%q}`,
					test.certificate))
		})
	}
}

// "This contains a string containing a URI pointing to a location" (sections
// 6.25 and 6.55), and the type of both fields is anyURI. The fields of the
// Security Whitepaper hold a URI and a URL (sections 6.9 and 6.14).
func TestCheckCall_location(t *testing.T) {
	t.Parallel()

	for location, want := range map[string]error{
		"https://example.com/fw":        nil,
		"FTP://user:p^ss@example.com/a": nil,
		"s3+v4.a-b:bucket/fw":           nil,
		"not a url at all":              outbound.ErrInvalidRequest,
		"":                              outbound.ErrInvalidRequest,
		"example.com/fw":                outbound.ErrInvalidRequest,
		"://example.com/fw":             outbound.ErrInvalidRequest,
		"192.0.2.1:21/fw":               outbound.ErrInvalidRequest,
		"see this: example.com/fw":      outbound.ErrInvalidRequest,
	} {
		t.Run(location, func(t *testing.T) {
			t.Parallel()
			wantChecked(t, ocpp16j.ActionGetDiagnostics, want,
				fmt.Sprintf(`{"location":%q}`, location))
			wantChecked(t, ocpp16j.ActionUpdateFirmware, want,
				fmt.Sprintf(`{"location":%q,`+
					`"retrieveDate":"2027-01-02T00:00:00Z"}`, location))
			wantChecked(t, ocpp16j.ActionGetLog, want,
				fmt.Sprintf(`{"logType":"SecurityLog","requestId":1,`+
					`"log":{"remoteLocation":%q}}`, location))
			wantChecked(t, ocpp16j.ActionSignedUpdateFirmware, want,
				fmt.Sprintf(`{"requestId":1,"firmware":{"location":%q,`+
					`"retrieveDateTime":"2027-01-02T00:00:00Z",`+
					`"signingCertificate":%q,"signature":"AA=="}}`,
					location, certificatePEM))
		})
	}
}

// wantChecked checks the error of CheckCall for a CALL.
func wantChecked(
	t *testing.T, action ocpp16j.Action, want error, payload string,
) {
	t.Helper()

	err := checkText(t, action, payload)
	if !errors.Is(err, want) {
		t.Errorf("%s: got the error %v, want %v", action, err, want)
	}
}

// checkFirmware checks a SignedUpdateFirmware.req with the two fields.
func checkFirmware(t *testing.T, certificate, signature string) error {
	t.Helper()

	return checkText(t, ocpp16j.ActionSignedUpdateFirmware,
		fmt.Sprintf(`{"requestId":1,"firmware":{`+
			`"location":"https://example.com/fw",`+
			`"retrieveDateTime":"2027-01-02T00:00:00Z",`+
			`"signingCertificate":%q,"signature":%q}}`,
			certificate, signature))
}

// checkText checks a CALL with the Action and the payload.
func checkText(t *testing.T, action ocpp16j.Action, payload string) error {
	t.Helper()

	uniqueId, err := ocpp16j.NewUniqueId(messageId)
	if err != nil {
		t.Fatal(err)
	}

	call, err := ocpp16j.NewCall(uniqueId, action, json.RawMessage(payload))
	if err != nil {
		t.Fatal(err)
	}

	return outbound.CheckCall(call) //nolint:wrapcheck // The test reads it.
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

// The operations of the other feature profiles have their .conf too.
func TestDecodeConf_OtherProfiles(t *testing.T) {
	t.Parallel()

	const rejected = `{"status":"Rejected"}`

	tests := []struct {
		action  ocpp16j.Action
		payload string
		want    any
	}{
		{
			ocpp16j.ActionCancelReservation, rejected,
			cancelreservation.Conf{},
		},
		{
			ocpp16j.ActionGetDiagnostics, `{"fileName":"cp.log"}`,
			getdiagnostics.Conf{},
		},
		{
			ocpp16j.ActionGetLocalListVersion, `{"listVersion":-1}`,
			getlocallistversion.Conf{},
		},
		{ocpp16j.ActionReserveNow, rejected, reservenow.Conf{}},
		{
			ocpp16j.ActionSendLocalList, `{"status":"VersionMismatch"}`,
			sendlocallist.Conf{},
		},
		{ocpp16j.ActionTriggerMessage, rejected, triggermessage.Conf{}},
		{ocpp16j.ActionUpdateFirmware, noFields, updatefirmware.Conf{}},
		{
			ocpp16j.ActionSetChargingProfile, `{"status":"NotSupported"}`,
			setchargingprofile.Conf{},
		},
		{
			ocpp16j.ActionClearChargingProfile, `{"status":"Unknown"}`,
			clearchargingprofile.Conf{},
		},
		{
			ocpp16j.ActionGetCompositeSchedule, rejected,
			getcompositeschedule.Conf{},
		},
	}

	for _, test := range tests {
		t.Run(test.action.String(), func(t *testing.T) {
			t.Parallel()

			checkConf(t, test.action, test.payload, test.want)
		})
	}
}

// The operations of the Security Whitepaper have their .conf too.
func TestDecodeConf_SecurityOperations(t *testing.T) {
	t.Parallel()

	const accepted = `{"status":"Accepted"}`

	tests := []struct {
		action  ocpp16j.Action
		payload string
		want    any
	}{
		{
			ocpp16j.ActionCertificateSigned, accepted,
			certificatesigned.Conf{},
		},
		{
			ocpp16j.ActionDeleteCertificate, accepted,
			deletecertificate.Conf{},
		},
		{
			ocpp16j.ActionExtendedTriggerMessage, accepted,
			extendedtriggermessage.Conf{},
		},
		{
			ocpp16j.ActionGetInstalledCertificateIds,
			`{"status":"NotFound"}`,
			getinstalledcertificateids.Conf{},
		},
		{ocpp16j.ActionGetLog, accepted, getlog.Conf{}},
		{
			ocpp16j.ActionInstallCertificate, accepted,
			installcertificate.Conf{},
		},
		{
			ocpp16j.ActionSignedUpdateFirmware, accepted,
			signedupdatefirmware.Conf{},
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

// An Action that the Charge Point initiates, or an unknown one, has no
// confirmation here.
func TestDecodeConf_UnsupportedAction(t *testing.T) {
	t.Parallel()

	for _, action := range []ocpp16j.Action{
		ocpp16j.ActionBootNotification,
		ocpp16j.ActionSignCertificate,
		"Unknown",
	} {
		_, err := outbound.DecodeConf(action, json.RawMessage(noFields))
		if !errors.Is(err, outbound.ErrUnsupportedAction) {
			t.Errorf("%s: got %v, want ErrUnsupportedAction", action, err)
		}
	}
}

// The CSMS writes the certificate. No text makes CheckCall panic, and no
// private key passes.
func FuzzCheckCall_certificate(f *testing.F) {
	const key = "-----BEGIN PRIVATE KEY-----\n?\n-----END PRIVATE KEY-----\n"

	f.Add(certificatePEM)
	f.Add(certificatePEM + certificatePEM)
	f.Add("subject=CN=A\n" + certificatePEM)
	f.Add(key + certificatePEM)
	f.Add(certificatePEM + key)
	f.Add("  " + key + certificatePEM)
	f.Add("not PEM")

	f.Fuzz(func(t *testing.T, text string) {
		payload, err := json.Marshal(map[string]string{
			"certificateChain": text,
		})
		if err != nil {
			t.Fatal(err)
		}

		err = checkText(t, ocpp16j.ActionCertificateSigned, string(payload))
		if err == nil && hasKey(text) {
			t.Errorf("a private key passes: %q", text)
		}
	})
}

// hasKey reports whether a line of text begins a private key in PEM format.
func hasKey(text string) bool {
	for line := range strings.Lines(text) {
		if strings.HasPrefix(
			strings.TrimSpace(line), "-----BEGIN PRIVATE KEY",
		) {
			return true
		}
	}

	return false
}
