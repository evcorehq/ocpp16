//go:build !functional && !integration

package chargepoint_test

import (
	"slices"
	"testing"
	"time"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/events"
	"github.com/evcorehq/ocpp16messages/datatransfer"
	"github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification"
	"github.com/evcorehq/ocpp16messages/firmwarestatusnotification"
	"github.com/evcorehq/ocpp16messages/metervalues"
	"github.com/evcorehq/ocpp16messages/statusnotification"
	types "github.com/evcorehq/ocpp16types"
)

const (
	earlier  = "2026-12-21T10:00:00Z"
	later    = "2026-12-21T10:05:00Z"
	received = "2026-12-21T10:10:00Z"

	mainController = 0
	connector      = 1
	otherConnector = 2

	statusReported  = "ChargePointStatusReported"
	eventNameFormat = "EventName() = %q"
	oneEvent        = 1
)

// receivedAt is the time the Central System receives a test request.
func receivedAt(t *testing.T) time.Time {
	t.Helper()

	return dateTime(t, received).Value()
}

// checkOneEvent fails the test unless the change gave exactly one event,
// named wantName.
func checkOneEvent(t *testing.T, got []events.Event, wantName string) {
	t.Helper()

	if len(got) != oneEvent {
		t.Fatalf("events = %v, want one %s", got, wantName)
	}

	for _, event := range got {
		if event.EventName() != wantName {
			t.Errorf(eventNameFormat, event.EventName())
		}
	}
}

func integer(t *testing.T, value int) types.Integer {
	t.Helper()

	result, err := types.NewInteger(value)
	if err != nil {
		t.Fatal(err)
	}

	return result
}

func dateTime(t *testing.T, value string) types.DateTime {
	t.Helper()

	result, err := types.NewDateTime(value)
	if err != nil {
		t.Fatal(err)
	}

	return result
}

// statusRequest builds a StatusNotification.req (section 6.47). An empty
// timestamp leaves the optional field out.
func statusRequest(
	t *testing.T,
	connectorId int,
	status types.ChargePointStatus,
	timestamp string,
) statusnotification.Req {
	t.Helper()

	var reportedAt *types.DateTime

	if timestamp != "" {
		value := dateTime(t, timestamp)
		reportedAt = &value
	}

	request, err := statusnotification.NewReq(statusnotification.ReqFields{
		ConnectorId:     integer(t, connectorId),
		ErrorCode:       types.ChargePointErrorCodeNoError,
		Info:            nil,
		Status:          status,
		Timestamp:       reportedAt,
		VendorId:        nil,
		VendorErrorCode: nil,
	})
	if err != nil {
		t.Fatal(err)
	}

	return request
}

// meterRequest builds a MeterValues.req (section 6.31) with one MeterValue
// per timestamp, each with one Raw sampled value.
func meterRequest(
	t *testing.T,
	connectorId int,
	timestamps ...string,
) metervalues.Req {
	t.Helper()

	sampled, err := types.NewSampledValue(types.SampledValueFields{
		Value:     "1500",
		Context:   nil,
		Format:    nil,
		Measurand: nil,
		Phase:     nil,
		Location:  nil,
		Unit:      nil,
	})
	if err != nil {
		t.Fatal(err)
	}

	values := make([]types.MeterValue, len(timestamps))

	for index, timestamp := range timestamps {
		value, err := types.NewMeterValue(types.MeterValueFields{
			Timestamp:    dateTime(t, timestamp),
			SampledValue: []types.SampledValue{sampled},
		})
		if err != nil {
			t.Fatal(err)
		}

		values[index] = value
	}

	request, err := metervalues.NewReq(metervalues.ReqFields{
		ConnectorId:   integer(t, connectorId),
		TransactionId: nil,
		MeterValue:    values,
	})
	if err != nil {
		t.Fatal(err)
	}

	return request
}

// Section 4.9: the Charge Point keeps the last report of each connector.
func TestReportStatus(t *testing.T) {
	t.Parallel()

	chargePoint, reported := chargepoint.New(identity).ReportStatus(
		statusRequest(t, connector, types.ChargePointStatusPreparing, earlier),
		receivedAt(t),
	)

	checkOneEvent(t, reported, statusReported)

	for _, event := range reported {
		statusEvent, isStatus := event.(chargepoint.StatusReported)
		if !isStatus || statusEvent.Identity != identity ||
			!statusEvent.ReceivedAt.Equal(receivedAt(t)) {
			t.Errorf("event = %+v", event)
		}
	}

	report, found := chargePoint.Status(integer(t, connector))
	if !found {
		t.Fatal("Status(1) reports no status")
	}

	if report.Request.Status() != types.ChargePointStatusPreparing {
		t.Errorf("Status(1) = %q, want Preparing", report.Request.Status())
	}

	if _, ok := chargePoint.Status(integer(t, mainController)); ok {
		t.Error("Status(0) reports a status that was never sent")
	}
}

// Section 4.9 and 6.47: a report older than the kept one does not
// overwrite it. It still gives its event, because the Charge Point reported
// it: a fault that was reported late must not get lost.
func TestReportStatus_OlderKeepsState(t *testing.T) {
	t.Parallel()

	chargePoint, _ := chargepoint.New(identity).ReportStatus(
		statusRequest(t, connector, types.ChargePointStatusCharging, later),
		receivedAt(t),
	)

	unchanged, reported := chargePoint.ReportStatus(
		statusRequest(t, connector, types.ChargePointStatusPreparing, earlier),
		receivedAt(t).Add(time.Minute),
	)

	checkOneEvent(t, reported, statusReported)

	report, _ := unchanged.Status(integer(t, connector))
	if report.Request.Status() != types.ChargePointStatusCharging {
		t.Errorf("Status(1) = %q, want Charging", report.Request.Status())
	}
}

// Section 4.9: a newer report replaces the kept one; one of the same time
// replaces it too, because it arrived later.
func TestReportStatus_NewerOrSameTimeReplaces(t *testing.T) {
	t.Parallel()

	chargePoint, _ := chargepoint.New(identity).ReportStatus(
		statusRequest(t, connector, types.ChargePointStatusPreparing, earlier),
		receivedAt(t),
	)

	chargePoint, _ = chargePoint.ReportStatus(
		statusRequest(t, connector, types.ChargePointStatusCharging, later),
		receivedAt(t),
	)

	chargePoint, reported := chargePoint.ReportStatus(
		statusRequest(t, connector, types.ChargePointStatusSuspendedEV, later),
		receivedAt(t),
	)

	checkOneEvent(t, reported, statusReported)

	report, _ := chargePoint.Status(integer(t, connector))
	if report.Request.Status() != types.ChargePointStatusSuspendedEV {
		t.Errorf("Status(1) = %q, want SuspendedEV", report.Request.Status())
	}
}

// Section 6.47: without a timestamp, the time of receipt is assumed.
func TestStatusReport_ReportedAt(t *testing.T) {
	t.Parallel()

	withTimestamp := chargepoint.StatusReport{
		Request: statusRequest(
			t, mainController, types.ChargePointStatusAvailable, earlier,
		),
		ReceivedAt: receivedAt(t),
	}

	got := withTimestamp.ReportedAt()
	if !got.Equal(dateTime(t, earlier).Value()) {
		t.Errorf("ReportedAt() = %v, want the timestamp", got)
	}

	withoutTimestamp := chargepoint.StatusReport{
		Request: statusRequest(
			t, mainController, types.ChargePointStatusAvailable, "",
		),
		ReceivedAt: receivedAt(t),
	}

	got = withoutTimestamp.ReportedAt()
	if !got.Equal(receivedAt(t)) {
		t.Errorf("ReportedAt() = %v, want the time of receipt", got)
	}
}

// Section 6.47: connectorId 0 is the main controller, kept apart from the
// connectors.
func TestReportStatus_PerConnector(t *testing.T) {
	t.Parallel()

	chargePoint, _ := chargepoint.New(identity).ReportStatus(
		statusRequest(
			t, mainController, types.ChargePointStatusUnavailable, later,
		),
		receivedAt(t),
	)

	chargePoint, _ = chargePoint.ReportStatus(
		statusRequest(t, connector, types.ChargePointStatusAvailable, earlier),
		receivedAt(t),
	)

	main, _ := chargePoint.Status(integer(t, mainController))
	connector, _ := chargePoint.Status(integer(t, connector))

	if main.Request.Status() != types.ChargePointStatusUnavailable ||
		connector.Request.Status() != types.ChargePointStatusAvailable {
		t.Errorf(
			"Status(0) = %q, Status(1) = %q",
			main.Request.Status(),
			connector.Request.Status(),
		)
	}
}

// A ChargePoint is a value: a change never reaches an older copy.
func TestReportStatus_KeepsOldCopy(t *testing.T) {
	t.Parallel()

	first, _ := chargepoint.New(identity).ReportStatus(
		statusRequest(t, connector, types.ChargePointStatusPreparing, earlier),
		receivedAt(t),
	)

	_, _ = first.ReportStatus(
		statusRequest(t, connector, types.ChargePointStatusCharging, later),
		receivedAt(t),
	)

	report, _ := first.Status(integer(t, connector))
	if report.Request.Status() != types.ChargePointStatusPreparing {
		t.Errorf(
			"old copy Status(1) = %q, want Preparing",
			report.Request.Status(),
		)
	}
}

// Section 4.7: the newest MeterValue of the connector is kept; an older one
// does not overwrite it, but every request gives its event.
func TestRecordMeterValues(t *testing.T) {
	t.Parallel()

	chargePoint, recorded := chargepoint.New(identity).RecordMeterValues(
		meterRequest(t, mainController, earlier, later),
	)

	checkOneEvent(t, recorded, "ChargePointMeterValuesRecorded")

	kept, ok := chargePoint.LastMeterValue(integer(t, mainController))
	if !ok {
		t.Fatal("LastMeterValue(0) reports none")
	}

	if kept.Timestamp() != dateTime(t, later) {
		t.Errorf(
			"LastMeterValue(0) timestamp = %v, want %s",
			kept.Timestamp(),
			later,
		)
	}

	unchanged, recorded := chargePoint.RecordMeterValues(
		meterRequest(t, mainController, earlier),
	)

	checkOneEvent(t, recorded, "ChargePointMeterValuesRecorded")

	kept, _ = unchanged.LastMeterValue(integer(t, mainController))
	if kept.Timestamp() != dateTime(t, later) {
		t.Errorf("older MeterValue overwrote the newest: %v", kept.Timestamp())
	}

	if _, ok := unchanged.LastMeterValue(integer(t, connector)); ok {
		t.Error("LastMeterValue(1) reports a value that was never sent")
	}
}

// Section 4.3: the event carries the request and the response untouched.
func TestDataTransferred(t *testing.T) {
	t.Parallel()

	vendor, err := types.NewCiString255Type("com.example")
	if err != nil {
		t.Fatal(err)
	}

	data := `{"any":"vendor data"}`
	request := datatransfer.NewReq(datatransfer.ReqFields{
		VendorId:  vendor,
		MessageId: nil,
		Data:      &data,
	})

	response, err := datatransfer.NewConf(datatransfer.ConfFields{
		Status: types.DataTransferStatusAccepted,
		Data:   nil,
	})
	if err != nil {
		t.Fatal(err)
	}

	var event events.Event = chargepoint.DataTransferred{
		Identity: identity,
		Request:  request,
		Response: response,
	}

	if event.EventName() != "ChargePointDataTransferred" {
		t.Errorf(eventNameFormat, event.EventName())
	}

	transferred, ok := event.(chargepoint.DataTransferred)
	if !ok {
		t.Fatalf("event = %T, want DataTransferred", event)
	}

	if got := transferred.Request.Data(); got == nil || *got != data {
		t.Errorf("Request.Data() = %v, want %q", got, data)
	}
}

// Sections 4.4 and 4.5: the event carries the status that the Charge Point
// reported.
func TestStatusReportedEvents(t *testing.T) {
	t.Parallel()

	upload, err := diagnosticsstatusnotification.NewReq(
		diagnosticsstatusnotification.ReqFields{
			Status: types.DiagnosticsStatusUploaded,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	update, err := firmwarestatusnotification.NewReq(
		firmwarestatusnotification.ReqFields{
			Status: types.FirmwareStatusInstalled,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	checkOneEvent(t, []events.Event{chargepoint.DiagnosticsStatusReported{
		Identity: identity, Request: upload,
	}}, "ChargePointDiagnosticsStatusReported")
	checkOneEvent(t, []events.Event{chargepoint.FirmwareStatusReported{
		Identity: identity, Request: update,
	}}, "ChargePointFirmwareStatusReported")
}

// Connectors names each connector once, in ascending order, whichever
// message reported it.
func TestConnectors(t *testing.T) {
	t.Parallel()

	chargePoint := chargepoint.New(identity)
	if got := chargePoint.Connectors(); len(got) != mainController {
		t.Errorf("Connectors() of a new Charge Point = %v", got)
	}

	for _, connectorId := range []int{otherConnector, connector} {
		chargePoint, _ = chargePoint.ReportStatus(
			statusRequest(
				t, connectorId, types.ChargePointStatusAvailable, earlier,
			),
			receivedAt(t),
		)
	}

	for _, connectorId := range []int{connector, mainController} {
		chargePoint, _ = chargePoint.RecordMeterValues(
			meterRequest(t, connectorId, earlier),
		)
	}

	want := []types.Integer{
		integer(t, mainController),
		integer(t, connector),
		integer(t, otherConnector),
	}
	if got := chargePoint.Connectors(); !slices.Equal(got, want) {
		t.Errorf("Connectors() = %v, want %v", got, want)
	}
}
