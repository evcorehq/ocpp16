package chargepoint

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/evcorehq/ocpp16/events"
	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/bootnotification"
	"github.com/evcorehq/ocpp16messages/metervalues"
	"github.com/evcorehq/ocpp16messages/statusnotification"
	types "github.com/evcorehq/ocpp16types"
)

// ErrInvalidRegistrationStatus is returned when a registration status is not
// one of the values of OCPP 1.6, section 7.38.
var ErrInvalidRegistrationStatus = errors.New(
	"chargepoint: invalid registration status",
)

// Identity is the identity of a Charge Point: the last segment of the URL
// path of its connection (OCPP-J 1.6, section 3.1.1).
//
// The transport reads and checks it. This package only uses it as the key
// of the aggregate. A store compares identities without regard to case,
// like the station registry of the core (evcorehq/ocpp, migration
// 0001_station): "CP001" and "cp001" are the same Charge Point.
type Identity string

// ChargePoint is the Charge Point aggregate.
//
// The zero value is not a valid ChargePoint. Use [New].
//
// A ChargePoint is a value. Its methods never change the receiver: each one
// returns the new state, so a caller that drops the result keeps the old
// state. A ChargePoint is not comparable with ==; compare its accessors.
type ChargePoint struct {
	identity           Identity
	registrationStatus types.RegistrationStatus
	boot               *bootnotification.Req
	statuses           map[types.Integer]StatusReport
	meterValues        map[types.Integer]types.MeterValue
	triggered          []ocpp16j.Action
}

// New returns a Charge Point that has not sent a BootNotification yet.
func New(identity Identity) ChargePoint {
	return ChargePoint{
		identity:           identity,
		registrationStatus: "",
		boot:               nil,
		statuses:           nil,
		meterValues:        nil,
		triggered:          nil,
	}
}

// Identity returns the identity of the Charge Point.
func (c ChargePoint) Identity() Identity {
	return c.identity
}

// RegistrationStatus returns the status that the Central System gave in its
// last BootNotification.conf. It is empty before the first BootNotification.
func (c ChargePoint) RegistrationStatus() types.RegistrationStatus {
	return c.registrationStatus
}

// LastBoot returns the last BootNotification.req of the Charge Point, and
// false before the first one.
func (c ChargePoint) LastBoot() (bootnotification.Req, bool) {
	if c.boot == nil {
		return bootnotification.Req{}, false
	}

	return *c.boot, true
}

// Boot records a BootNotification.req and the BootNotification.conf that
// the Central System answers with (OCPP 1.6, section 4.2). The status of
// the response comes from the CSMS through the Decider, or from the spec
// fallback.
//
// Boot returns the new state and its event, which carries the whole
// response (status, currentTime and interval). It returns
// [ErrInvalidRegistrationStatus] and leaves the Charge Point unchanged when
// the status of the response is not one of section 7.38, as in the zero
// value bootnotification.Conf{}.
func (c ChargePoint) Boot(
	request bootnotification.Req,
	response bootnotification.Conf,
) (ChargePoint, Booted, error) {
	status := response.Status()
	if !status.IsValid() {
		return c, Booted{}, fmt.Errorf(
			"%w: %q",
			ErrInvalidRegistrationStatus,
			status.String(),
		)
	}

	c.registrationStatus = status
	c.boot = &request
	c.triggered = nil

	return c, Booted{
		Identity: c.identity,
		Request:  request,
		Response: response,
	}, nil
}

// Trigger returns the Charge Point after the Central System asked it for a
// message: action is the Action of the message that a TriggerMessage.req or an
// ExtendedTriggerMessage.req asks for. It matters only while the registration
// status is Pending; otherwise Trigger returns c unchanged.
func (c ChargePoint) Trigger(action ocpp16j.Action) ChargePoint {
	if c.registrationStatus != types.RegistrationStatusPending ||
		slices.Contains(c.triggered, action) {
		return c
	}

	c.triggered = append(slices.Clone(c.triggered), action)

	return c
}

// Triggered returns the Actions that the Central System asked for since the
// Charge Point got the status Pending.
func (c ChargePoint) Triggered() []ocpp16j.Action {
	return slices.Clone(c.triggered)
}

// MaySend reports whether the Charge Point may send a CALL with the Action. A
// Charge Point with the status Pending "SHALL NOT send request messages to the
// Central System unless it has been instructed by the Central System to do so
// with a TriggerMessage.req request", and one with the status Rejected sends
// none (OCPP 1.6, section 4.2). A BootNotification.req is always allowed.
//
// A Charge Point that this Central System has never answered may send: it can
// run since before the Central System knew it, and it sends a
// BootNotification.req only when it starts. A message counts as asked for until
// the next BootNotification.conf.
func (c ChargePoint) MaySend(action ocpp16j.Action) bool {
	return c.registrationStatus == "" ||
		c.registrationStatus == types.RegistrationStatusAccepted ||
		action == ocpp16j.ActionBootNotification ||
		slices.Contains(c.triggered, action)
}

// ReportStatus records a StatusNotification.req (OCPP 1.6, section 4.9)
// that the Central System received at receivedAt, and returns the new
// state and its event.
//
// The Charge Point keeps the last report of each connectorId, as reported:
// connectorId 0 is the Charge Point main controller (section 6.47). A
// report older than the one it keeps for that connectorId does not
// overwrite it. [StatusReport.ReportedAt] gives the time of each report. A
// report of the same time replaces the one it keeps, because it arrived later.
//
// ReportStatus always returns the event, also for an older report: a Charge
// Point that was offline reports late, and its report can hold a fault that no
// other message has. The timestamp of the request says when it happened.
//
// When one report has a timestamp and the other has none, the comparison sets
// the Charge Point's clock against the Central System's clock. If the Charge
// Point's clock runs ahead, a newer report without a timestamp can look older,
// and the Charge Point keeps the other one. Section 6.47 gives no better rule.
func (c ChargePoint) ReportStatus(
	request statusnotification.Req,
	receivedAt time.Time,
) (ChargePoint, []events.Event) {
	report := StatusReport{Request: request, ReceivedAt: receivedAt}
	connectorId := request.ConnectorId()

	kept, ok := c.statuses[connectorId]
	if !ok || !report.ReportedAt().Before(kept.ReportedAt()) {
		c.statuses = withEntry(c.statuses, connectorId, report)
	}

	return c, []events.Event{StatusReported{
		Identity:   c.identity,
		Request:    request,
		ReceivedAt: receivedAt,
	}}
}

// Status returns the last status report of the connector, and false when
// the Charge Point has reported none for it. connectorId 0 is the Charge
// Point main controller.
func (c ChargePoint) Status(connectorId types.Integer) (StatusReport, bool) {
	report, ok := c.statuses[connectorId]

	return report, ok
}

// RecordMeterValues records a MeterValues.req (OCPP 1.6, section 4.7) that
// belongs to no transaction the Central System knows: it has no
// transactionId, or a transactionId the Central System never gave, such as
// -1 (errata v4.0, item 3.18).
//
// The Charge Point keeps the newest MeterValue of each connectorId, as
// reported; connectorId 0 is the main meter (section 6.31). A MeterValue
// older than the one it keeps does not overwrite it. RecordMeterValues
// always returns one event with the whole request, because every sample is
// data the Charge Point reported.
func (c ChargePoint) RecordMeterValues(
	request metervalues.Req,
) (ChargePoint, []events.Event) {
	connectorId := request.ConnectorId()
	recorded := []events.Event{MeterValuesRecorded{
		Identity: c.identity,
		Request:  request,
	}}

	newest, found := newestMeterValue(request.MeterValue())
	if !found {
		return c, recorded
	}

	kept, found := c.meterValues[connectorId]
	if found && newest.Timestamp().Value().Before(kept.Timestamp().Value()) {
		return c, recorded
	}

	c.meterValues = withEntry(c.meterValues, connectorId, newest)

	return c, recorded
}

// LastMeterValue returns the newest MeterValue that the Charge Point
// reported for the connector outside a transaction, and false when it has
// reported none. connectorId 0 is the main meter.
func (c ChargePoint) LastMeterValue(
	connectorId types.Integer,
) (types.MeterValue, bool) {
	value, ok := c.meterValues[connectorId]

	return value, ok
}

// Connectors returns each connectorId that the Charge Point has reported a
// status or a meter value for, in ascending order. connectorId 0 is the
// Charge Point main controller, or its main meter. With
// [ChargePoint.Status] and [ChargePoint.LastMeterValue] it gives the whole
// state of the connectors, which a store needs to save it.
func (c ChargePoint) Connectors() []types.Integer {
	reported := slices.AppendSeq(
		slices.Collect(maps.Keys(c.statuses)), maps.Keys(c.meterValues),
	)
	slices.SortFunc(reported, func(a, b types.Integer) int {
		return cmp.Compare(a.Value(), b.Value())
	})

	return slices.Compact(reported)
}

func newestMeterValue(values []types.MeterValue) (types.MeterValue, bool) {
	var (
		newest types.MeterValue
		found  bool
	)

	for _, value := range values {
		if !found || !value.Timestamp().Value().Before(
			newest.Timestamp().Value(),
		) {
			newest = value
			found = true
		}
	}

	return newest, found
}

// withEntry returns a copy of entries with key set to value, so a
// ChargePoint never shares a changed map with an older copy of itself.
func withEntry[V any](
	entries map[types.Integer]V,
	key types.Integer,
	value V,
) map[types.Integer]V {
	changed := maps.Clone(entries)
	if changed == nil {
		changed = make(map[types.Integer]V)
	}

	changed[key] = value

	return changed
}
