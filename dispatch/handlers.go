package dispatch

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/decider"
	"github.com/evcorehq/ocpp16/events"
	"github.com/evcorehq/ocpp16/store"
	"github.com/evcorehq/ocpp16/transaction"
	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/authorize"
	"github.com/evcorehq/ocpp16messages/bootnotification"
	"github.com/evcorehq/ocpp16messages/datatransfer"
	"github.com/evcorehq/ocpp16messages/heartbeat"
	"github.com/evcorehq/ocpp16messages/metervalues"
	"github.com/evcorehq/ocpp16messages/starttransaction"
	"github.com/evcorehq/ocpp16messages/statusnotification"
	"github.com/evcorehq/ocpp16messages/stoptransaction"
	types "github.com/evcorehq/ocpp16types"
)

// handleAuthorize answers an Authorize.req with the answer of the Decider
// (OCPP 1.6, section 4.1). The engine stores no idTag, so there is no
// fallback: without an answer it sends CALLERROR InternalError.
func handleAuthorize(
	ctx context.Context,
	dispatcher *Dispatcher,
	identity chargepoint.Identity,
	payload json.RawMessage,
) (json.RawMessage, error) {
	request, err := ocpp16j.DecodePayload[authorize.Req](payload)
	if err != nil {
		return nil, fmt.Errorf("dispatch: Authorize.req: %w", err)
	}

	conf, err := decide(ctx, dispatcher,
		func(ctx context.Context, csms decider.Decider) (
			authorize.Conf, error,
		) {
			return csms.Authorize(ctx, identity, request)
		},
	)
	if err != nil {
		return nil, fmt.Errorf("dispatch: Authorize: %w", err)
	}

	return encode(conf)
}

// handleBootNotification records a BootNotification.req and answers it with
// the status and interval of the Decider (OCPP 1.6, section 4.2), or status
// Pending with [BootRetryInterval] when the Decider gives no answer.
func handleBootNotification(
	ctx context.Context,
	dispatcher *Dispatcher,
	identity chargepoint.Identity,
	payload json.RawMessage,
) (json.RawMessage, error) {
	request, err := ocpp16j.DecodePayload[bootnotification.Req](payload)
	if err != nil {
		return nil, fmt.Errorf("dispatch: BootNotification.req: %w", err)
	}

	conf, fault := dispatcher.bootAnswer(ctx, identity, request)
	if conf == nil {
		return nil, fault
	}

	chargePoint, err := dispatcher.chargePoint(ctx, identity)
	if err != nil {
		return nil, err
	}

	chargePoint, booted, err := chargePoint.Boot(request, *conf)
	if err != nil {
		return nil, fmt.Errorf("dispatch: BootNotification: %w", err)
	}

	err = dispatcher.saveChargePoint(ctx, chargePoint, booted)
	if err != nil {
		return nil, err
	}

	encoded, err := encode(*conf)
	if err != nil {
		return nil, err
	}

	return encoded, fault
}

// bootAnswer returns the BootNotification.conf with the status and the interval
// of the Decider, or with Pending and [BootRetryInterval] and the fault of the
// Decider. It returns no BootNotification.conf when the Central System cannot
// build one.
func (d *Dispatcher) bootAnswer(
	ctx context.Context,
	identity chargepoint.Identity,
	request bootnotification.Req,
) (*bootnotification.Conf, error) {
	answer, err := decide(ctx, d,
		func(ctx context.Context, csms decider.Decider) (
			bootnotification.Conf, error,
		) {
			return csms.BootNotification(ctx, identity, request)
		},
	)
	if err == nil && !answer.Status().IsValid() {
		err = fmt.Errorf("%w: %w", errNoAnswer,
			chargepoint.ErrInvalidRegistrationStatus)
	}

	if err == nil {
		return d.bootConf(answer.Status(), answer.Interval())
	}

	interval, invalid := types.NewInteger(BootRetryInterval)
	if invalid != nil {
		return nil, fmt.Errorf(
			"dispatch: BootNotification interval: %w", invalid,
		)
	}

	conf, invalid := d.bootConf(types.RegistrationStatusPending, interval)
	if invalid != nil {
		return nil, invalid
	}

	return conf, faultOf(ocpp16j.ActionBootNotification, err)
}

// bootConf returns the BootNotification.conf with the current time.
func (d *Dispatcher) bootConf(
	status types.RegistrationStatus,
	interval types.Integer,
) (*bootnotification.Conf, error) {
	now, err := d.currentTime()
	if err != nil {
		return nil, err
	}

	conf, err := bootnotification.NewConf(bootnotification.ConfFields{
		CurrentTime: now,
		Interval:    interval,
		Status:      status,
	})
	if err != nil {
		return nil, fmt.Errorf("dispatch: BootNotification.conf: %w", err)
	}

	return &conf, nil
}

// handleDataTransfer answers a DataTransfer.req (OCPP 1.6, section 4.3) and
// records the request and the answer, untouched, as a
// [chargepoint.DataTransferred] event.
//
// The answer comes from the Decider, which answers UnknownVendorId itself
// for a vendorId it has no handler for. Without a Decider the Central
// System implements no vendorId, so it answers UnknownVendorId: "If the
// recipient of the request has no implementation for the specific vendorId
// it SHALL return a status 'UnknownVendor' and the data element SHALL not
// be present" (section 4.3; the enum value is UnknownVendorId, section
// 7.23). A Decider that is set but gives no answer gets the fallback of
// ADR 0017: CALLERROR InternalError. So does a Decider that answers
// UnknownVendorId with data, which the same section forbids.
func handleDataTransfer(
	ctx context.Context,
	dispatcher *Dispatcher,
	identity chargepoint.Identity,
	payload json.RawMessage,
) (json.RawMessage, error) {
	request, err := ocpp16j.DecodePayload[datatransfer.Req](payload)
	if err != nil {
		return nil, fmt.Errorf("dispatch: DataTransfer.req: %w", err)
	}

	conf, err := dispatcher.dataTransferAnswer(ctx, identity, request)
	if err != nil {
		return nil, err
	}

	encoded, err := encode(conf)
	if err != nil {
		return nil, err
	}

	err = dispatcher.recordReport(ctx, identity,
		chargepoint.DataTransferred{
			Identity: identity,
			Request:  request,
			Response: conf,
		},
	)
	if err != nil {
		return nil, err
	}

	return encoded, nil
}

// dataTransferAnswer returns the DataTransfer.conf: the answer of the
// Decider, or UnknownVendorId when no Decider is set.
func (d *Dispatcher) dataTransferAnswer(
	ctx context.Context,
	identity chargepoint.Identity,
	request datatransfer.Req,
) (datatransfer.Conf, error) {
	if d.decider == nil {
		conf, err := datatransfer.NewConf(datatransfer.ConfFields{
			Status: types.DataTransferStatusUnknownVendorId,
			Data:   nil,
		})
		if err != nil {
			return datatransfer.Conf{}, fmt.Errorf(
				"dispatch: DataTransfer.conf: %w", err,
			)
		}

		return conf, nil
	}

	conf, err := decide(ctx, d,
		func(ctx context.Context, csms decider.Decider) (
			datatransfer.Conf, error,
		) {
			return csms.DataTransfer(ctx, identity, request)
		},
	)
	if err == nil && conf.Data() != nil &&
		conf.Status() == types.DataTransferStatusUnknownVendorId {
		err = fmt.Errorf("%w: %w", errNoAnswer, errUnknownVendorData)
	}

	if err != nil {
		return datatransfer.Conf{}, fmt.Errorf(
			"dispatch: DataTransfer: %w", err,
		)
	}

	return conf, nil
}

// handleHeartbeat answers a Heartbeat.req with the current time of the
// Central System (OCPP 1.6, section 4.6).
func handleHeartbeat(
	_ context.Context,
	dispatcher *Dispatcher,
	_ chargepoint.Identity,
	payload json.RawMessage,
) (json.RawMessage, error) {
	_, err := ocpp16j.DecodePayload[heartbeat.Req](payload)
	if err != nil {
		return nil, fmt.Errorf("dispatch: Heartbeat.req: %w", err)
	}

	now, err := dispatcher.currentTime()
	if err != nil {
		return nil, err
	}

	return encode(heartbeat.NewConf(heartbeat.ConfFields{CurrentTime: now}))
}

// handleMeterValues records a MeterValues.req (OCPP 1.6, section 4.7): on
// its transaction when the Central System knows the transactionId, and on
// the Charge Point otherwise, such as for transactionId -1 (errata v4.0,
// item 3.18). The Central System never refuses meter values. The answer has
// no fields (section 6.32).
func handleMeterValues(
	ctx context.Context,
	dispatcher *Dispatcher,
	identity chargepoint.Identity,
	payload json.RawMessage,
) (json.RawMessage, error) {
	request, err := ocpp16j.DecodePayload[metervalues.Req](payload)
	if err != nil {
		return nil, fmt.Errorf("dispatch: MeterValues.req: %w", err)
	}

	recorded, err := dispatcher.recordOnTransaction(ctx, identity, request)
	if err != nil {
		return nil, err
	}

	if !recorded {
		chargePoint, err := dispatcher.chargePoint(ctx, identity)
		if err != nil {
			return nil, err
		}

		chargePoint, saved := chargePoint.RecordMeterValues(request)

		err = dispatcher.saveChargePoint(ctx, chargePoint, saved...)
		if err != nil {
			return nil, err
		}
	}

	return encode(metervalues.NewConf())
}

// recordOnTransaction records the MeterValues.req on its transaction, and
// returns false when the request names no transaction that the Central
// System knows.
//
// A Charge Point that did not get the MeterValues.conf "SHOULD send this
// message again" (section 3.7.1). That is the same report, so it changes
// nothing.
func (d *Dispatcher) recordOnTransaction(
	ctx context.Context,
	identity chargepoint.Identity,
	request metervalues.Req,
) (bool, error) {
	transactionId := request.TransactionId()
	if transactionId == nil {
		return false, nil
	}

	running, err := d.store.Transaction(ctx, identity, *transactionId)
	if errors.Is(err, store.ErrNotFound) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("dispatch: load transaction: %w", err)
	}

	if endsWith(running.MeterValues(), request.MeterValue()) {
		return true, nil
	}

	running, recorded, err := running.RecordMeterValues(request)
	if err != nil {
		return false, fmt.Errorf("dispatch: MeterValues: %w", err)
	}

	err = d.saveTransaction(ctx, running, recorded)
	if err != nil {
		return false, err
	}

	return true, nil
}

// endsWith reports whether the last values of kept are values. A Charge Point
// sends its transaction messages in order (section 3.7), so a message that
// comes again follows its first copy.
func endsWith(kept, values []types.MeterValue) bool {
	if len(kept) < len(values) {
		return false
	}

	return slices.EqualFunc(
		kept[len(kept)-len(values):], values,
		func(last, again types.MeterValue) bool {
			return last.Timestamp().Value().Equal(again.Timestamp().Value()) &&
				reflect.DeepEqual(last.SampledValue(), again.SampledValue())
		},
	)
}

// handleStartTransaction starts a transaction (OCPP 1.6, section 4.8). The
// idTagInfo comes from the Decider and the transactionId from the store.
// Without an answer of the Decider it sends CALLERROR InternalError, so
// that the Charge Point retries (section 3.7.1; ADR 0017).
//
// A Charge Point that did not get the StartTransaction.conf sends the same
// request again. It then gets the same answer, and no second transaction
// starts.
func handleStartTransaction(
	ctx context.Context,
	dispatcher *Dispatcher,
	identity chargepoint.Identity,
	payload json.RawMessage,
) (json.RawMessage, error) {
	request, err := ocpp16j.DecodePayload[starttransaction.Req](payload)
	if err != nil {
		return nil, fmt.Errorf("dispatch: StartTransaction.req: %w", err)
	}

	running, err := dispatcher.startedBy(ctx, identity, request)
	if err != nil {
		return nil, err
	}

	if running != nil {
		return encode(running.StartResponse())
	}

	idTagInfo, err := decide(ctx, dispatcher,
		func(ctx context.Context, csms decider.Decider) (
			types.IdTagInfo, error,
		) {
			return csms.StartTransaction(ctx, identity, request)
		},
	)
	if err != nil {
		return nil, fmt.Errorf("dispatch: StartTransaction: %w", err)
	}

	transactionId, err := dispatcher.store.NextTransactionId(ctx)
	if err != nil {
		return nil, fmt.Errorf("dispatch: next transactionId: %w", err)
	}

	conf, err := starttransaction.NewConf(starttransaction.ConfFields{
		IdTagInfo:     idTagInfo,
		TransactionId: transactionId,
	})
	if err != nil {
		return nil, fmt.Errorf("dispatch: StartTransaction.conf: %w", err)
	}

	started, event := transaction.Start(identity, request, conf)

	err = dispatcher.saveTransaction(ctx, started, event)
	if err != nil {
		return nil, err
	}

	return encode(conf)
}

// startedBy returns the running transaction that the same request started, or
// nil. A Charge Point sends its transaction messages in chronological order
// (section 3.7), so that is its last transaction.
func (d *Dispatcher) startedBy(
	ctx context.Context,
	identity chargepoint.Identity,
	request starttransaction.Req,
) (*transaction.Transaction, error) {
	const justTheLast = 1

	found, err := d.store.Transactions(ctx, identity, nil, justTheLast)
	if err != nil {
		return nil, fmt.Errorf("dispatch: load last transaction: %w", err)
	}

	for _, last := range found {
		_, hasStopped := last.StopRequest()
		if !hasStopped && isSameStart(last.StartRequest(), request) {
			return &last, nil
		}
	}

	return nil, nil //nolint:nilnil // No error and no such transaction.
}

// isSameStart reports whether two requests have the same fields.
func isSameStart(one, other starttransaction.Req) bool {
	first, firstErr := ocpp16j.EncodePayload(one)
	second, secondErr := ocpp16j.EncodePayload(other)

	return firstErr == nil && secondErr == nil && bytes.Equal(first, second)
}

// handleStatusNotification records a StatusNotification.req (OCPP 1.6,
// section 4.9). The answer has no fields (section 6.48).
func handleStatusNotification(
	ctx context.Context,
	dispatcher *Dispatcher,
	identity chargepoint.Identity,
	payload json.RawMessage,
) (json.RawMessage, error) {
	request, err := ocpp16j.DecodePayload[statusnotification.Req](payload)
	if err != nil {
		return nil, fmt.Errorf("dispatch: StatusNotification.req: %w", err)
	}

	chargePoint, err := dispatcher.chargePoint(ctx, identity)
	if err != nil {
		return nil, err
	}

	chargePoint, reported := chargePoint.ReportStatus(
		request, dispatcher.receivedAt(),
	)

	err = dispatcher.saveChargePoint(ctx, chargePoint, reported...)
	if err != nil {
		return nil, err
	}

	return encode(statusnotification.NewConf())
}

// handleStopTransaction records a StopTransaction.req (OCPP 1.6, section
// 4.10). A request with an idTag gets the idTagInfo of the Decider.
//
// Without an answer of the Decider, the conf has no idTagInfo: "the Central
// System SHALL respond with a StopTransaction.conf", and it "MAY send
// information about the idTag". The stop is a fact that the Central System
// cannot prevent. A CALLERROR would lose it, because a Charge Point may skip
// the message after TransactionMessageAttempts failures (section 3.7.1).
//
// A transactionId that the Central System does not know, such as -1, gets a
// StopTransaction.conf too, so that the Charge Point is not blocked (errata
// v4.0, item 3.18). So does a transaction that has already stopped, because
// the Charge Point sends a request again when it lost the conf.
func handleStopTransaction(
	ctx context.Context,
	dispatcher *Dispatcher,
	identity chargepoint.Identity,
	payload json.RawMessage,
) (json.RawMessage, error) {
	request, err := ocpp16j.DecodePayload[stoptransaction.Req](payload)
	if err != nil {
		return nil, fmt.Errorf("dispatch: StopTransaction.req: %w", err)
	}

	conf, fault := dispatcher.stopAnswer(ctx, identity, request)

	err = dispatcher.stopTransaction(ctx, identity, request, conf)
	if err != nil {
		return nil, errors.Join(err, fault)
	}

	encoded, err := encode(conf)
	if err != nil {
		return nil, err
	}

	return encoded, fault
}

// stopAnswer returns the StopTransaction.conf: with the idTagInfo of the
// Decider when the request has an idTag and the Decider answers, and without
// one otherwise. The error is the fault of the Decider, and the conf is right
// then too.
func (d *Dispatcher) stopAnswer(
	ctx context.Context,
	identity chargepoint.Identity,
	request stoptransaction.Req,
) (stoptransaction.Conf, error) {
	var withoutInfo stoptransaction.Conf

	if request.IdTag() == nil {
		return withoutInfo, nil
	}

	info, err := decide(ctx, d,
		func(ctx context.Context, csms decider.Decider) (
			types.IdTagInfo, error,
		) {
			return csms.StopTransaction(ctx, identity, request)
		},
	)
	if err != nil {
		return withoutInfo, faultOf(ocpp16j.ActionStopTransaction, err)
	}

	conf, err := stoptransaction.NewConf(stoptransaction.ConfFields{
		IdTagInfo: &info,
	})
	if err != nil {
		return withoutInfo, faultOf(ocpp16j.ActionStopTransaction, err)
	}

	return conf, nil
}

// stopTransaction records the StopTransaction.req and its conf on the
// transaction, when it still runs. When the Central System does not know the
// transaction, the event is all that keeps the meterStop.
func (d *Dispatcher) stopTransaction(
	ctx context.Context,
	identity chargepoint.Identity,
	request stoptransaction.Req,
	conf stoptransaction.Conf,
) error {
	running, err := d.store.Transaction(ctx, identity, request.TransactionId())
	if errors.Is(err, store.ErrNotFound) {
		return d.recordReport(ctx, identity, transaction.Stopped{
			ChargePoint: identity, Request: request, Response: conf,
		})
	}

	if err != nil {
		return fmt.Errorf("dispatch: load transaction: %w", err)
	}

	stopped, event, err := running.Stop(request, conf)
	if errors.Is(err, transaction.ErrStopped) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("dispatch: StopTransaction: %w", err)
	}

	return d.saveTransaction(ctx, stopped, event)
}

// recordReport saves an event that changes no state of the Charge Point.
func (d *Dispatcher) recordReport(
	ctx context.Context,
	identity chargepoint.Identity,
	report events.Event,
) error {
	chargePoint, err := d.chargePoint(ctx, identity)
	if err != nil {
		return err
	}

	return d.saveChargePoint(ctx, chargePoint, report)
}

// chargePoint loads the Charge Point, or returns a new one when the store
// holds none.
func (d *Dispatcher) chargePoint(
	ctx context.Context,
	identity chargepoint.Identity,
) (chargepoint.ChargePoint, error) {
	loaded, err := d.store.ChargePoint(ctx, identity)
	if errors.Is(err, store.ErrNotFound) {
		return chargepoint.New(identity), nil
	}

	if err != nil {
		return chargepoint.ChargePoint{}, fmt.Errorf(
			"dispatch: load charge point: %w", err,
		)
	}

	return loaded, nil
}

// saveChargePoint saves the Charge Point with its events.
func (d *Dispatcher) saveChargePoint(
	ctx context.Context,
	chargePoint chargepoint.ChargePoint,
	saved ...events.Event,
) error {
	records := make([]events.Record, len(saved))
	for index, event := range saved {
		records[index] = d.record(event)
	}

	err := d.store.SaveChargePoint(ctx, chargePoint, records...)
	if err != nil {
		return fmt.Errorf("dispatch: save charge point: %w", err)
	}

	return nil
}

// saveTransaction saves the transaction with its event.
func (d *Dispatcher) saveTransaction(
	ctx context.Context,
	saved transaction.Transaction,
	event events.Event,
) error {
	err := d.store.SaveTransaction(ctx, saved, d.record(event))
	if err != nil {
		return fmt.Errorf("dispatch: save transaction: %w", err)
	}

	return nil
}

// record returns the event with the time of receipt.
func (d *Dispatcher) record(event events.Event) events.Record {
	return events.Record{Event: event, ReceivedAt: d.receivedAt()}
}

// encode returns the Payload of a confirmation. One that breaks a rule of the
// spec is no answer of the Decider, and not a fault of the Charge Point.
func encode[C ocpp16j.Payload](conf C) (json.RawMessage, error) {
	payload, err := ocpp16j.EncodePayload(conf)
	if err != nil {
		return nil, fmt.Errorf(
			"dispatch: encode confirmation: %w: %w", errNoAnswer, err,
		)
	}

	return payload, nil
}
