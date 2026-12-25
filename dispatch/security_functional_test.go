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
