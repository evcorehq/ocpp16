//go:build !functional && !integration

package chargepoint_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16j"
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
func bootResponse(
	t *testing.T, status types.RegistrationStatus,
) bootnotification.Conf {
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
		Status:      status,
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

	response := bootResponse(t, types.RegistrationStatusAccepted)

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

// A message counts as asked for until the next BootNotification.conf, and only
// in status Pending (section 4.2).
func TestChargePoint_Trigger(t *testing.T) {
	t.Parallel()

	const asked = ocpp16j.ActionHeartbeat

	pending := bootedWith(t, types.RegistrationStatusPending)
	triggered := pending.Trigger(asked).Trigger(asked)

	if got := triggered.Triggered(); !slices.Equal(
		got, []ocpp16j.Action{asked},
	) {
		t.Errorf("Triggered() = %v, want [%s]", got, asked)
	}

	if !triggered.MaySend(asked) || pending.MaySend(asked) {
		t.Error("only the Charge Point that was asked may send")
	}

	rejected := bootedWith(t, types.RegistrationStatusRejected)
	if rejected.Trigger(asked).MaySend(asked) {
		t.Error("a rejected Charge Point may send")
	}
}

// bootedWith returns a Charge Point that got the status.
func bootedWith(
	t *testing.T, status types.RegistrationStatus,
) chargepoint.ChargePoint {
	t.Helper()

	booted, _, err := chargepoint.New(identity).Boot(
		bootRequest(t), bootResponse(t, status),
	)
	if err != nil {
		t.Fatal(err)
	}

	return booted
}
