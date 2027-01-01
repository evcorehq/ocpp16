//go:build !functional && !integration

package chargepoint_test

import (
	"errors"
	"strconv"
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

// heartbeat returns the message Heartbeat.req, which names no connector.
func heartbeat() chargepoint.Message {
	return chargepoint.Message{
		Action: ocpp16j.ActionHeartbeat, ConnectorId: nil,
	}
}

// told returns the instruction to send a Heartbeat.req.
func told(once bool) chargepoint.Instruction {
	return chargepoint.Instruction{
		MessageId: callId, Message: heartbeat(),
		Once: once, Accepted: false, Done: nil,
	}
}

// Only an instruction that the Charge Point accepted lets it send a message,
// and only in status Pending (sections 4.2 and 5.17).
func TestChargePoint_Trigger(t *testing.T) {
	t.Parallel()

	asked := heartbeat()

	pending := bootedWith(t, types.RegistrationStatusPending)
	rejected := bootedWith(t, types.RegistrationStatusRejected)
	noted := pending.Trigger(told(true))
	refused, _ := noted.Refuse(callId)
	instructed, _ := noted.Accept(callId)
	other, _ := noted.Accept("another")

	for name, test := range map[string]struct {
		chargePoint chargepoint.ChargePoint
		want        bool
	}{
		"not asked":      {pending, false},
		"not answered":   {noted, false},
		"refused":        {refused, false},
		"instructed":     {instructed, true},
		"another answer": {other, false},
		"rejected":       {rejected.Trigger(told(true)), false},
		"pending again": {
			reboot(t, instructed, types.RegistrationStatusPending), true,
		},
		"rejected later": {
			reboot(t, instructed, types.RegistrationStatusRejected), false,
		},
	} {
		if got := test.chargePoint.MaySend(asked); got != test.want {
			t.Errorf("%s: got %t, want %t", name, got, test.want)
		}
	}
}

// An instruction for one message ends with that message.
func TestChargePoint_Sent(t *testing.T) {
	t.Parallel()

	asked := heartbeat()

	for _, once := range []bool{true, false} {
		instructed, _ := bootedWith(t, types.RegistrationStatusPending).
			Trigger(told(once)).Accept(callId)

		sent, changed := instructed.Sent(asked)
		if changed != once || sent.MaySend(asked) == once {
			t.Errorf("once %t: changed %t, may send %t", once, changed,
				sent.MaySend(asked))
		}
	}
}

// Outside Pending the Charge Point needs no instruction, so one is over with
// its first message. It does not count in a later Pending (OCPP-J 1.6, errata
// v1.0, item 3.8).
func TestChargePoint_Sent_beforePending(t *testing.T) {
	t.Parallel()

	station, _ := chargepoint.New(identity).Trigger(told(false)).Accept(callId)

	station, changed := station.Sent(heartbeat())
	if !changed {
		t.Error("the instruction is not over")
	}

	station = reboot(t, station, types.RegistrationStatusPending)
	if station.MaySend(heartbeat()) {
		t.Error("a pending Charge Point may send the message again")
	}
}

// A trigger for one connector does not cover another one (section 5.17).
func TestChargePoint_MaySend_connector(t *testing.T) {
	t.Parallel()

	const one, two = int32(1), int32(2)

	status := func(connectorId *int32) chargepoint.Message {
		return chargepoint.Message{
			Action:      ocpp16j.ActionStatusNotification,
			ConnectorId: connectorId,
		}
	}

	pending := bootedWith(t, types.RegistrationStatusPending)

	for name, test := range map[string]struct {
		asked, sent *int32
		want        bool
	}{
		"the connector":     {new(one), new(one), true},
		"another connector": {new(one), new(two), false},
		"every connector":   {nil, new(two), true},
		"no connector":      {new(one), nil, true},
	} {
		instructed, _ := pending.Trigger(chargepoint.Instruction{
			MessageId: callId, Message: status(test.asked),
			Once: true, Accepted: false, Done: nil,
		}).Accept(callId)

		if got := instructed.MaySend(status(test.sent)); got != test.want {
			t.Errorf("%s: got %t, want %t", name, got, test.want)
		}

		_, changed := instructed.Sent(status(test.sent))
		if changed != test.want {
			t.Errorf("%s: ended %t, want %t", name, changed, test.want)
		}
	}
}

// A trigger for every connector lets each of them send one message while the
// Charge Point is Pending (section 5.17). Connector 0 is the main meter and
// counts as one of them.
func TestChargePoint_Sent_everyConnector(t *testing.T) {
	t.Parallel()

	const main, one = int32(0), int32(1)

	meter := func(connectorId int32) chargepoint.Message {
		return chargepoint.Message{
			Action:      ocpp16j.ActionMeterValues,
			ConnectorId: &connectorId,
		}
	}

	before, _ := bootedWith(t, types.RegistrationStatusPending).Trigger(
		chargepoint.Instruction{
			MessageId: callId,
			Message: chargepoint.Message{
				Action: ocpp16j.ActionMeterValues, ConnectorId: nil,
			},
			Once: false, Accepted: false, Done: nil,
		},
	).Accept(callId)

	station, changed := before.Sent(meter(main))
	if !changed || station.MaySend(meter(main)) {
		t.Error("connector 0 may send again")
	}

	if !before.MaySend(meter(main)) {
		t.Error("the message changed the Charge Point before it")
	}

	for _, kept := range station.Triggered() {
		copy(kept.Done, []int32{one})
	}

	station = reboot(t, station, types.RegistrationStatusPending)
	if station.MaySend(meter(main)) || !station.MaySend(meter(one)) {
		t.Errorf("after a boot, the instructions are %+v", station.Triggered())
	}
}

// A message ID can come again on a new connection. The answer then belongs to
// the new CALL.
func TestChargePoint_Trigger_sameMessageId(t *testing.T) {
	t.Parallel()

	firmware := told(true)
	firmware.Action = ocpp16j.ActionFirmwareStatusNotification

	instructed, _ := bootedWith(t, types.RegistrationStatusPending).
		Trigger(told(true)).Trigger(firmware).Accept(callId)

	if instructed.MaySend(heartbeat()) ||
		!instructed.MaySend(firmware.Message) {
		t.Errorf("the instructions are %+v", instructed.Triggered())
	}
}

// A Charge Point that never answers does not fill the store.
func TestChargePoint_Trigger_bounded(t *testing.T) {
	t.Parallel()

	const calls, most = 100, 64

	pending := bootedWith(t, types.RegistrationStatusPending)

	for call := range calls {
		instruction := told(true)
		instruction.MessageId = strconv.Itoa(call)
		pending = pending.Trigger(instruction)
	}

	if got := len(pending.Triggered()); got != most {
		t.Errorf("got %d instructions, want %d", got, most)
	}
}

// A new instruction finds room when the Charge Point accepted all the others.
func TestChargePoint_Trigger_full(t *testing.T) {
	t.Parallel()

	const calls = 100

	station := bootedWith(t, types.RegistrationStatusPending)

	for call := range calls {
		instruction := told(false)
		instruction.MessageId = strconv.Itoa(call)

		var taken bool

		station, taken = station.Trigger(instruction).
			Accept(instruction.MessageId)
		if !taken {
			t.Fatalf("instruction %d is lost", call)
		}
	}
}

// A caller cannot change an instruction that the Charge Point keeps.
func TestChargePoint_Triggered_isCopy(t *testing.T) {
	t.Parallel()

	const asked, other = 1, 2

	instruction := told(true)
	instruction.ConnectorId = new(int32(asked))

	station := bootedWith(t, types.RegistrationStatusPending).
		Trigger(instruction)

	*instruction.ConnectorId = other
	for _, kept := range station.Triggered() {
		*kept.ConnectorId = other
	}

	for _, kept := range station.Triggered() {
		if *kept.ConnectorId != asked {
			t.Errorf("the connector is %d, want %d", *kept.ConnectorId, asked)
		}
	}
}

// bootedWith returns a Charge Point that got the status.
func bootedWith(
	t *testing.T, status types.RegistrationStatus,
) chargepoint.ChargePoint {
	t.Helper()

	return reboot(t, chargepoint.New(identity), status)
}

// callId is the message ID of a CALL of the Central System.
const callId = "m1"

// reboot returns the Charge Point after another BootNotification.
func reboot(
	t *testing.T,
	chargePoint chargepoint.ChargePoint,
	status types.RegistrationStatus,
) chargepoint.ChargePoint {
	t.Helper()

	booted, _, err := chargePoint.Boot(bootRequest(t), bootResponse(t, status))
	if err != nil {
		t.Fatal(err)
	}

	return booted
}
