//go:build !functional && !integration

package chargepoint_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/bootnotification"
	"github.com/evcorehq/ocpp16messages/statusnotification"
	types "github.com/evcorehq/ocpp16types"
)

// A Charge Point sends BootNotification.req, and the Central System
// accepts it with a heartbeat interval of 300 seconds.
func ExampleChargePoint_Boot() {
	const heartbeatSeconds = 300

	vendor, err := types.NewCiString20Type("VendorX")
	if err != nil {
		fmt.Println(err)

		return
	}

	model, err := types.NewCiString20Type("ModelY")
	if err != nil {
		fmt.Println(err)

		return
	}

	request := bootnotification.NewReq(bootnotification.ReqFields{
		ChargeBoxSerialNumber:   nil,
		ChargePointModel:        model,
		ChargePointSerialNumber: nil,
		ChargePointVendor:       vendor,
		FirmwareVersion:         nil,
		Iccid:                   nil,
		Imsi:                    nil,
		MeterSerialNumber:       nil,
		MeterType:               nil,
	})

	currentTime, err := types.NewDateTime("2026-12-21T10:00:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	interval, err := types.NewInteger(heartbeatSeconds)
	if err != nil {
		fmt.Println(err)

		return
	}

	response, err := bootnotification.NewConf(bootnotification.ConfFields{
		CurrentTime: currentTime,
		Interval:    interval,
		Status:      types.RegistrationStatusAccepted,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	chargePoint, event, err := chargepoint.New("CP001").Boot(request, response)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(chargePoint.RegistrationStatus())
	fmt.Println(event.EventName(), event.Response.Interval())
	// Output:
	// Accepted
	// ChargePointBooted 300
}

// A connector reports Preparing and then Charging. The Charge Point set its
// clock back in between, so the second report has an older timestamp. It still
// counts, because reports arrive in order (section 4.9).
func ExampleChargePoint_ReportStatus() {
	const connector = 1

	connectorId, err := types.NewInteger(connector)
	if err != nil {
		fmt.Println(err)

		return
	}

	before, err := types.NewDateTime("2026-12-21T10:05:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	after, err := types.NewDateTime("2026-12-21T10:00:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	preparing, err := statusnotification.NewReq(statusnotification.ReqFields{
		ConnectorId:     connectorId,
		ErrorCode:       types.ChargePointErrorCodeNoError,
		Info:            nil,
		Status:          types.ChargePointStatusPreparing,
		Timestamp:       &before,
		VendorId:        nil,
		VendorErrorCode: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	charging, err := statusnotification.NewReq(statusnotification.ReqFields{
		ConnectorId:     connectorId,
		ErrorCode:       types.ChargePointErrorCodeNoError,
		Info:            nil,
		Status:          types.ChargePointStatusCharging,
		Timestamp:       &after,
		VendorId:        nil,
		VendorErrorCode: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	received, err := types.NewDateTime("2026-12-21T10:06:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	receivedAt := received.Value()

	chargePoint, reported := chargepoint.New("CP001").
		ReportStatus(preparing, receivedAt)
	fmt.Println(len(reported))

	chargePoint, reported = chargePoint.ReportStatus(charging, receivedAt)
	fmt.Println(len(reported))

	report, _ := chargePoint.Status(connectorId)
	fmt.Println(report.Request.Status())
	// Output:
	// 1
	// 1
	// Charging
}

// In status Pending a Charge Point may send only what the Central System asked
// for, next to a BootNotification.req (section 4.2).
func ExampleChargePoint_MaySend() {
	request, err := ocpp16j.DecodePayload[bootnotification.Req]([]byte(
		`{"chargePointVendor":"VendorX","chargePointModel":"ModelY"}`,
	))
	if err != nil {
		fmt.Println(err)

		return
	}

	response, err := ocpp16j.DecodePayload[bootnotification.Conf]([]byte(
		`{"currentTime":"2026-12-21T10:00:00Z","interval":60,` +
			`"status":"Pending"}`,
	))
	if err != nil {
		fmt.Println(err)

		return
	}

	pending, _, err := chargepoint.New("CP001").Boot(request, response)
	if err != nil {
		fmt.Println(err)

		return
	}

	heartbeat := chargepoint.Message{Action: ocpp16j.ActionHeartbeat}
	fmt.Println(pending.MaySend(heartbeat))

	// The Central System sends a TriggerMessage.req, and the Charge Point
	// accepts it.
	asked := pending.Trigger(chargepoint.Instruction{
		MessageId: "19223201", Message: heartbeat, Once: true,
	})
	asked, _ = asked.Accept("19223201")
	fmt.Println(asked.MaySend(heartbeat))
	// Output:
	// false
	// true
}
