//go:build !unit && !integration

package dispatch_test

import (
	"testing"

	"github.com/evcorehq/ocpp16/memstore"
	"github.com/evcorehq/ocpp16j"
)

// A security event, the status of a log upload and the status of a signed
// firmware update are one event each (OCPP 1.6 Security Whitepaper, use
// cases A04, N01 and L01). The answers have no fields.
func TestHandleCall_SecurityReports(t *testing.T) {
	t.Parallel()

	store := memstore.New()
	dispatcher := newDispatcher(store, nil)

	mustHandle(t, dispatcher, ocpp16j.ActionSecurityEventNotification,
		`{"type":"InvalidCentralSystemCertificate",`+
			`"timestamp":"2026-12-21T12:00:00Z"}`, emptyConf)
	mustHandle(t, dispatcher, ocpp16j.ActionLogStatusNotification,
		`{"status":"Uploading","requestId":1}`, emptyConf)
	mustHandle(t, dispatcher, ocpp16j.ActionSignedFirmwareStatusNotification,
		`{"status":"InvalidSignature","requestId":1}`, emptyConf)

	checkEvents(t, store,
		"ChargePointSecurityEventReported",
		"ChargePointLogStatusReported",
		"ChargePointSignedFirmwareStatusReported")
}

// The CSMS answers a SignCertificate.req. When it gives no answer, or there
// is no CSMS, the Central System cannot get the certificate signed and
// answers Rejected (OCPP 1.6 Security Whitepaper, A02.FR.12). Nothing is
// saved.
func TestHandleCall_SignCertificate(t *testing.T) {
	t.Parallel()

	const rejected = `[3,"19223201",{"status":"Rejected"}]`

	for name, test := range map[string]struct {
		decider *fakeDecider
		want    string
	}{
		"answer": {answering(), `[3,"19223201",{"status":"Accepted"}]`},
		"no answer": {
			&fakeDecider{err: errNoAnswer, block: false}, rejected,
		},
		"no Decider": {nil, rejected},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			store := memstore.New()

			got, err := handle(t, newDispatcher(store, test.decider),
				ocpp16j.ActionSignCertificate, `{"csr":"PEM"}`)
			if got != test.want {
				t.Errorf(mismatch, got, test.want)
			}

			if failed := test.decider != nil && test.decider.err != nil; failed !=
				(err != nil) {
				t.Errorf("err = %v, want it only from the Decider", err)
			}

			checkEvents(t, store)
		})
	}
}
