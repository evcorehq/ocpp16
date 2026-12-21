package transaction

import (
	"errors"
	"fmt"
	"slices"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16messages/metervalues"
	"github.com/evcorehq/ocpp16messages/starttransaction"
	"github.com/evcorehq/ocpp16messages/stoptransaction"
	types "github.com/evcorehq/ocpp16types"
)

var (
	// ErrStopped is returned when a transaction that has stopped gets a
	// second StopTransaction.req.
	ErrStopped = errors.New("transaction: already stopped")
	// ErrTransactionIdMismatch is returned when a StopTransaction.req or a
	// MeterValues.req names another transactionId, or none.
	ErrTransactionIdMismatch = errors.New(
		"transaction: transactionId does not match",
	)
)

// Transaction is the transaction aggregate.
//
// The zero value is not a valid Transaction. Use [Start].
//
// A Transaction is a value. Its methods never change the receiver: each
// one returns the new state.
type Transaction struct {
	chargePoint chargepoint.Identity
	start       starttransaction.Req
	response    starttransaction.Conf
	meterValues []types.MeterValue
	stop        *stoptransaction.Req
}

// Start returns a new transaction from a StartTransaction.req of a Charge
// Point and the StartTransaction.conf that the Central System answers with
// (OCPP 1.6, section 4.8), and its event.
//
// The Central System gives the transactionId in the response. Get a new one
// from the store (store.Transactions.NextTransactionId) before you build the
// response. The response also holds the idTagInfo that the CSMS gave, which
// the transaction keeps as reported protocol state, never as an
// authorization list.
func Start(
	chargePoint chargepoint.Identity,
	request starttransaction.Req,
	response starttransaction.Conf,
) (Transaction, Started) {
	started := Transaction{
		chargePoint: chargePoint,
		start:       request,
		response:    response,
		meterValues: nil,
		stop:        nil,
	}

	return started, Started{
		ChargePoint:   chargePoint,
		TransactionId: response.TransactionId(),
		Request:       request,
		Response:      response,
	}
}

// ChargePoint returns the identity of the Charge Point of the transaction.
func (t Transaction) ChargePoint() chargepoint.Identity {
	return t.chargePoint
}

// TransactionId returns the transactionId that the Central System gave in
// StartTransaction.conf.
func (t Transaction) TransactionId() types.Integer {
	return t.response.TransactionId()
}

// StartRequest returns the StartTransaction.req of the transaction.
func (t Transaction) StartRequest() starttransaction.Req {
	return t.start
}

// StartResponse returns the StartTransaction.conf of the transaction.
func (t Transaction) StartResponse() starttransaction.Conf {
	return t.response
}

// MeterValues returns a copy of the MeterValue items of every
// MeterValues.req of the transaction, in the order the Central System
// received them. The transactionData of StopTransaction.req is in
// [Transaction.StopRequest].
func (t Transaction) MeterValues() []types.MeterValue {
	return slices.Clone(t.meterValues)
}

// StopRequest returns the StopTransaction.req of the transaction, and false
// while the transaction runs.
func (t Transaction) StopRequest() (stoptransaction.Req, bool) {
	if t.stop == nil {
		return stoptransaction.Req{}, false
	}

	return *t.stop, true
}

// RecordMeterValues records a MeterValues.req of the transaction (OCPP
// 1.6, section 4.7) and returns the new state and its event.
//
// It keeps every MeterValue as reported, also after the transaction
// stopped: a Charge Point can deliver queued meter values late (section
// 3.7.1). The Central System never rejects them (section 4.7).
//
// It returns [ErrTransactionIdMismatch], and the transaction unchanged,
// when the request names another transactionId or none.
func (t Transaction) RecordMeterValues(
	request metervalues.Req,
) (Transaction, MeterValuesRecorded, error) {
	named := request.TransactionId()
	if named == nil || named.Value() != t.TransactionId().Value() {
		return t, MeterValuesRecorded{}, fmt.Errorf(
			"%w: want %d",
			ErrTransactionIdMismatch,
			t.TransactionId().Value(),
		)
	}

	t.meterValues = slices.Concat(t.meterValues, request.MeterValue())

	return t, MeterValuesRecorded{
		ChargePoint:   t.chargePoint,
		TransactionId: t.TransactionId(),
		Request:       request,
	}, nil
}

// Stop records a StopTransaction.req and the StopTransaction.conf that the
// Central System answers with (OCPP 1.6, section 4.10), and returns the new
// state and its event. The event carries the response, with the optional
// idTagInfo that the CSMS gave.
//
// It returns [ErrTransactionIdMismatch] when the request names another
// transactionId, and [ErrStopped] when the transaction has already stopped.
// On an error the transaction is unchanged.
func (t Transaction) Stop(
	request stoptransaction.Req,
	response stoptransaction.Conf,
) (Transaction, Stopped, error) {
	if request.TransactionId().Value() != t.TransactionId().Value() {
		return t, Stopped{}, fmt.Errorf(
			"%w: got %d, want %d",
			ErrTransactionIdMismatch,
			request.TransactionId().Value(),
			t.TransactionId().Value(),
		)
	}

	if t.stop != nil {
		return t, Stopped{}, ErrStopped
	}

	t.stop = &request

	return t, Stopped{
		ChargePoint: t.chargePoint,
		Request:     request,
		Response:    response,
	}, nil
}
