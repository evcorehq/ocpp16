package dispatch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/decider"
	"github.com/evcorehq/ocpp16/events"
	"github.com/evcorehq/ocpp16/store"
	"github.com/evcorehq/ocpp16/transaction"
	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/authorize"
	"github.com/evcorehq/ocpp16messages/bootnotification"
	"github.com/evcorehq/ocpp16messages/datatransfer"
	"github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification"
	"github.com/evcorehq/ocpp16messages/firmwarestatusnotification"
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

	conf, answered := decide(ctx, dispatcher,
		func(ctx context.Context, csms decider.Decider) (
			authorize.Conf, error,
		) {
			return csms.Authorize(ctx, identity, request)
		},
	)
	if !answered {
		return nil, fmt.Errorf("dispatch: Authorize: %w", errNoAnswer)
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

	status, interval, err := dispatcher.bootAnswer(ctx, identity, request)
	if err != nil {
		return nil, err
	}

	now, err := dispatcher.currentTime()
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

	chargePoint, err := dispatcher.chargePoint(ctx, identity)
	if err != nil {
		return nil, err
	}

	chargePoint, booted, err := chargePoint.Boot(request, conf)
	if err != nil {
		return nil, fmt.Errorf("dispatch: BootNotification: %w", err)
	}

	err = dispatcher.saveChargePoint(ctx, chargePoint, booted)
	if err != nil {
		return nil, err
	}

	return encode(conf)
}

// bootAnswer returns the status and the interval of the BootNotification.conf:
// those of the Decider, or Pending and [BootRetryInterval].
func (d *Dispatcher) bootAnswer(
	ctx context.Context,
	identity chargepoint.Identity,
	request bootnotification.Req,
) (types.RegistrationStatus, types.Integer, error) {
	conf, answered := decide(ctx, d,
		func(ctx context.Context, csms decider.Decider) (
			bootnotification.Conf, error,
		) {
			return csms.BootNotification(ctx, identity, request)
		},
	)
	if answered && conf.Status().IsValid() {
		return conf.Status(), conf.Interval(), nil
	}

	interval, err := types.NewInteger(BootRetryInterval)
	if err != nil {
		return "", types.Integer{}, fmt.Errorf(
			"dispatch: BootNotification interval: %w", err,
		)
	}

	return types.RegistrationStatusPending, interval, nil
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
// ADR 0017: CALLERROR InternalError.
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

	return encode(conf)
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

	conf, answered := decide(ctx, d,
		func(ctx context.Context, csms decider.Decider) (
			datatransfer.Conf, error,
		) {
			return csms.DataTransfer(ctx, identity, request)
		},
	)
	if !answered {
		return datatransfer.Conf{}, fmt.Errorf(
			"dispatch: DataTransfer: %w", errNoAnswer,
		)
	}

	return conf, nil
}

// handleDiagnosticsStatus records a DiagnosticsStatusNotification.req, the
// progress of a diagnostics upload (OCPP 1.6, section 4.4). The answer has
// no fields (section 6.18).
func handleDiagnosticsStatus(
	ctx context.Context,
	dispatcher *Dispatcher,
	identity chargepoint.Identity,
	payload json.RawMessage,
) (json.RawMessage, error) {
	request, err := ocpp16j.DecodePayload[diagnosticsstatusnotification.Req](
		payload,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"dispatch: DiagnosticsStatusNotification.req: %w", err,
		)
	}

	err = dispatcher.recordReport(ctx, identity,
		chargepoint.DiagnosticsStatusReported{
			Identity: identity, Request: request,
		},
	)
	if err != nil {
		return nil, err
	}

	return encode(diagnosticsstatusnotification.NewConf())
}

// handleFirmwareStatus records a FirmwareStatusNotification.req, the
// progress of a firmware update (OCPP 1.6, section 4.5). The answer has no
// fields (section 6.20).
func handleFirmwareStatus(
	ctx context.Context,
	dispatcher *Dispatcher,
	identity chargepoint.Identity,
	payload json.RawMessage,
) (json.RawMessage, error) {
	request, err := ocpp16j.DecodePayload[firmwarestatusnotification.Req](
		payload,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"dispatch: FirmwareStatusNotification.req: %w", err,
		)
	}

	err = dispatcher.recordReport(ctx, identity,
		chargepoint.FirmwareStatusReported{
			Identity: identity, Request: request,
		},
	)
	if err != nil {
		return nil, err
	}

	return encode(firmwarestatusnotification.NewConf())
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

// handleStartTransaction starts a transaction (OCPP 1.6, section 4.8). The
// idTagInfo comes from the Decider and the transactionId from the store.
// Without an answer of the Decider it sends CALLERROR InternalError, so
// that the Charge Point retries (section 3.7.1; ADR 0017).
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

	idTagInfo, answered := decide(ctx, dispatcher,
		func(ctx context.Context, csms decider.Decider) (
			types.IdTagInfo, error,
		) {
			return csms.StartTransaction(ctx, identity, request)
		},
	)
	if !answered {
		return nil, fmt.Errorf("dispatch: StartTransaction: %w", errNoAnswer)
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

// handleStatusNotification records a StatusNotification.req (OCPP 1.6,
// section 4.9). A report older than the stored one changes nothing and is
// not saved. The answer has no fields (section 6.48).
//
// The time of receipt is the Dispatcher's clock. A frame that the gateway
// held while the core was away arrives later than the Charge Point sent it,
// which moves the time of a report without timestamp (section 6.47). Known
// gap until the gateway contract carries the time it received the frame.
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

	chargePoint, reported := chargePoint.ReportStatus(request, dispatcher.now())
	if reported != nil {
		err = dispatcher.saveChargePoint(ctx, chargePoint, reported...)
		if err != nil {
			return nil, err
		}
	}

	return encode(statusnotification.NewConf())
}

// handleStopTransaction records a StopTransaction.req (OCPP 1.6, section
// 4.10). A request with an idTag gets the idTagInfo of the Decider, and
// CALLERROR InternalError without an answer, so that the Charge Point
// retries (section 3.7.1).
//
// Proposal: a transactionId that the Central System does not know, or a
// transaction that has already stopped, still gets a StopTransaction.conf,
// so that the Charge Point drops the message from its queue. CitrineOS
// v2.1.0 answers both.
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

	conf, err := dispatcher.stopAnswer(ctx, identity, request)
	if err != nil {
		return nil, err
	}

	err = dispatcher.stopTransaction(ctx, identity, request, conf)
	if err != nil {
		return nil, err
	}

	return encode(conf)
}

// stopAnswer returns the StopTransaction.conf: with the idTagInfo of the
// Decider when the request has an idTag, and without one otherwise.
func (d *Dispatcher) stopAnswer(
	ctx context.Context,
	identity chargepoint.Identity,
	request stoptransaction.Req,
) (stoptransaction.Conf, error) {
	var idTagInfo *types.IdTagInfo

	if request.IdTag() != nil {
		info, answered := decide(ctx, d,
			func(ctx context.Context, csms decider.Decider) (
				types.IdTagInfo, error,
			) {
				return csms.StopTransaction(ctx, identity, request)
			},
		)
		if !answered {
			return stoptransaction.Conf{}, fmt.Errorf(
				"dispatch: StopTransaction: %w", errNoAnswer,
			)
		}

		idTagInfo = &info
	}

	conf, err := stoptransaction.NewConf(stoptransaction.ConfFields{
		IdTagInfo: idTagInfo,
	})
	if err != nil {
		return stoptransaction.Conf{}, fmt.Errorf(
			"dispatch: StopTransaction.conf: %w", err,
		)
	}

	return conf, nil
}

// stopTransaction records the StopTransaction.req and its conf on the
// transaction, when the Central System knows the transaction and it still
// runs.
func (d *Dispatcher) stopTransaction(
	ctx context.Context,
	identity chargepoint.Identity,
	request stoptransaction.Req,
	conf stoptransaction.Conf,
) error {
	running, err := d.store.Transaction(ctx, identity, request.TransactionId())
	if errors.Is(err, store.ErrNotFound) {
		return nil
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

	err = d.saveTransaction(ctx, stopped, event)
	if err != nil {
		return err
	}

	return nil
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

// record returns the event with the time of receipt: the Dispatcher's clock.
func (d *Dispatcher) record(event events.Event) events.Record {
	return events.Record{Event: event, ReceivedAt: d.now()}
}

// encode returns the Payload of a confirmation.
func encode[C ocpp16j.Payload](conf C) (json.RawMessage, error) {
	payload, err := ocpp16j.EncodePayload(conf)
	if err != nil {
		return nil, fmt.Errorf("dispatch: encode confirmation: %w", err)
	}

	return payload, nil
}
