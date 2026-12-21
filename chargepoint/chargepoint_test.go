//go:build !functional && !integration

package chargepoint_test

import (
	"errors"
	"testing"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16messages/bootnotification"
	types "github.com/evcorehq/ocpp16types"
)

const identity chargepoint.Identity = "CP001"

func bootRequest(t *testing.T) bootnotification.Req {
	t.Helper()

	vendor, err := types.NewCiString20Type("VendorX")
	if err != nil {
		t.Fatal(err)
	}

	model, err := types.NewCiString20Type("ModelY")
	if err != nil {
		t.Fatal(err)
	}

	return bootnotification.NewReq(bootnotification.ReqFields{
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
}

// bootResponse builds a BootNotification.conf (section 6.4) with status
// Accepted and a heartbeat interval of 300 seconds.
func bootResponse(t *testing.T) bootnotification.Conf {
	t.Helper()

	const heartbeatSeconds = 300

	currentTime, err := types.NewDateTime("2026-12-21T10:00:00Z")
	if err != nil {
		t.Fatal(err)
	}

	interval, err := types.NewInteger(heartbeatSeconds)
	if err != nil {
		t.Fatal(err)
	}

	response, err := bootnotification.NewConf(bootnotification.ConfFields{
		CurrentTime: currentTime,
		Interval:    interval,
		Status:      types.RegistrationStatusAccepted,
	})
	if err != nil {
		t.Fatal(err)
	}

	return response
}

func TestNew(t *testing.T) {
	t.Parallel()

	chargePoint := chargepoint.New(identity)

	if chargePoint.Identity() != identity {
		t.Errorf("Identity() = %q, want %q", chargePoint.Identity(), identity)
	}

	if chargePoint.RegistrationStatus() != "" {
		t.Errorf(
			"RegistrationStatus() = %q, want empty",
			chargePoint.RegistrationStatus(),
		)
	}

	if _, ok := chargePoint.LastBoot(); ok {
		t.Error("LastBoot() reports a boot before the first one")
	}
}

func TestBoot(t *testing.T) {
	t.Parallel()

	request := bootRequest(t)

	response := bootResponse(t)

	booted, event, err := chargepoint.New(identity).Boot(request, response)
	if err != nil {
		t.Fatalf("Boot() error = %v", err)
	}

	if booted.RegistrationStatus() != types.RegistrationStatusAccepted {
		t.Errorf(
			"RegistrationStatus() = %q, want Accepted",
			booted.RegistrationStatus(),
		)
	}

	last, ok := booted.LastBoot()
	if !ok {
		t.Fatal("LastBoot() reports no boot")
	}

	if last.ChargePointVendor() != request.ChargePointVendor() {
		t.Errorf("LastBoot() vendor = %q", last.ChargePointVendor())
	}

	if event.Identity != identity ||
		event.Response.Interval() != response.Interval() {
		t.Errorf("event = %+v", event)
	}

	if event.EventName() != "ChargePointBooted" {
		t.Errorf("EventName() = %q", event.EventName())
	}
}

func TestBoot_InvalidStatus(t *testing.T) {
	t.Parallel()

	chargePoint := chargepoint.New(identity)

	unchanged, _, err := chargePoint.Boot(
		bootRequest(t),
		bootnotification.Conf{},
	)
	if !errors.Is(err, chargepoint.ErrInvalidRegistrationStatus) {
		t.Fatalf("Boot() error = %v, want ErrInvalidRegistrationStatus", err)
	}

	if _, ok := unchanged.LastBoot(); ok {
		t.Error("Boot() changed the Charge Point on an error")
	}
}
