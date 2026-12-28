//go:build !functional && !integration

package events_test

import (
	"fmt"
	"time"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/events"
	"github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification"
	types "github.com/evcorehq/ocpp16types"
)

// Read a Record of the outbox. Each domain event is a type of its aggregate, so
// a type switch gives its values.
func ExampleRecord() {
	request, err := diagnosticsstatusnotification.NewReq(
		diagnosticsstatusnotification.ReqFields{
			Status: types.DiagnosticsStatusUploaded,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	receivedAt, err := time.Parse(time.RFC3339, "2026-12-28T10:00:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	record := events.Record{
		Event: chargepoint.DiagnosticsStatusReported{
			Identity: "CP001",
			Request:  request,
		},
		ReceivedAt: receivedAt,
	}

	fmt.Println(record.Event.EventName())

	reported, isStatus := record.Event.(chargepoint.DiagnosticsStatusReported)
	if isStatus {
		fmt.Println(reported.Identity, reported.Request.Status())
	}
	// Output:
	// ChargePointDiagnosticsStatusReported
	// CP001 Uploaded
}
