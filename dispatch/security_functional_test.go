//go:build !unit && !integration

package dispatch_test

import (
	"errors"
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

	const (
		security = `{"type":"InvalidCentralSystemCertificate",` +
			`"timestamp":"2026-12-21T12:00:00Z"}`
		upload = `{"status":"Uploading","requestId":1}`
		update = `{"status":"InvalidSignature","requestId":1}`
	)

	mustHandle(t, dispatcher, ocpp16j.ActionSecurityEventNotification,
		security, emptyConf)
	mustHandle(t, dispatcher, ocpp16j.ActionLogStatusNotification,
		upload, emptyConf)
	mustHandle(t, dispatcher, ocpp16j.ActionSignedFirmwareStatusNotification,
		update, emptyConf)

	checkEvents(t, store,
		"ChargePointSecurityEventReported",
		"ChargePointLogStatusReported",
		"ChargePointSignedFirmwareStatusReported")
	checkReports(t, store, security, upload, update)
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
		fault   error
	}{
		"answer": {
			answering(), `[3,"19223201",{"status":"Accepted"}]`, nil,
		},
		"no answer": {
			&fakeDecider{err: errNoAnswer, block: false}, rejected,
			errNoAnswer,
		},
		"no Decider": {nil, rejected, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			store := memstore.New()

			got, err := handle(t, newDispatcher(store, test.decider),
				ocpp16j.ActionSignCertificate, `{"csr":"PEM"}`)
			if got != test.want || !errors.Is(err, test.fault) {
				t.Errorf("got %s and %v, want %s and %v",
					got, err, test.want, test.fault)
			}

			checkEvents(t, store)
		})
	}
}
