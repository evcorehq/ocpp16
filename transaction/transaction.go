package transaction

import (
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16messages/starttransaction"
	"github.com/evcorehq/ocpp16messages/stoptransaction"
	types "github.com/evcorehq/ocpp16types"
)

var (
	// ErrStopped is returned when a transaction that has stopped gets a
	// second StopTransaction.req.
	ErrStopped = errors.New("transaction: already stopped")
	// ErrTransactionIdMismatch is returned when a StopTransaction.req
	// names another transactionId.
	ErrTransactionIdMismatch = errors.New(
		"transaction: transactionId does not match",
	)
)

// Transaction is the transaction aggregate.
//
// The zero value is not a valid Transaction. Use [Start].
type Transaction struct {
	chargePoint   chargepoint.Identity
	transactionId types.Integer
	start         starttransaction.Req
	stop          *stoptransaction.Req
}

// Started is the event of a StartTransaction.req that the Central System
// accepted with a transactionId (OCPP 1.6, section 4.8).
type Started struct {
	// ChargePoint is the identity of the Charge Point.
	ChargePoint chargepoint.Identity
	// TransactionId is the transactionId of StartTransaction.conf.
	TransactionId types.Integer
	// Request is the StartTransaction.req of the Charge Point.
	Request starttransaction.Req
}

// EventName returns "TransactionStarted".
func (Started) EventName() string {
	return "TransactionStarted"
}

// Stopped is the event of a StopTransaction.req (OCPP 1.6, section 4.10).
type Stopped struct {
	// ChargePoint is the identity of the Charge Point.
	ChargePoint chargepoint.Identity
	// Request is the StopTransaction.req of the Charge Point.
	Request stoptransaction.Req
}

// EventName returns "TransactionStopped".
func (Stopped) EventName() string {
	return "TransactionStopped"
}

// Start returns a new transaction from a StartTransaction.req of a Charge
// Point and the transactionId that the Central System gives it in
// StartTransaction.conf (OCPP 1.6, section 4.8), and its event.
func Start(
	chargePoint chargepoint.Identity,
	transactionId types.Integer,
	request starttransaction.Req,
) (Transaction, Started) {
	started := Transaction{
		chargePoint:   chargePoint,
		transactionId: transactionId,
		start:         request,
		stop:          nil,
	}

	return started, Started{
		ChargePoint:   chargePoint,
		TransactionId: transactionId,
		Request:       request,
	}
}

// ChargePoint returns the identity of the Charge Point of the transaction.
func (t Transaction) ChargePoint() chargepoint.Identity {
	return t.chargePoint
}

// TransactionId returns the transactionId that the Central System gave.
func (t Transaction) TransactionId() types.Integer {
	return t.transactionId
}

// StartRequest returns the StartTransaction.req of the transaction.
func (t Transaction) StartRequest() starttransaction.Req {
	return t.start
}

// StopRequest returns the StopTransaction.req of the transaction, and false
// while the transaction runs.
func (t Transaction) StopRequest() (stoptransaction.Req, bool) {
	if t.stop == nil {
		return stoptransaction.Req{}, false
	}

	return *t.stop, true
}

// Stop records a StopTransaction.req (OCPP 1.6, section 4.10) and returns
// the new state and its event.
//
// It returns [ErrTransactionIdMismatch] when the request names another
// transactionId, and [ErrStopped] when the transaction has already stopped.
// On an error the transaction is unchanged.
func (t Transaction) Stop(
	request stoptransaction.Req,
) (Transaction, Stopped, error) {
	if request.TransactionId().Value() != t.transactionId.Value() {
		return t, Stopped{}, fmt.Errorf(
			"%w: got %d, want %d",
			ErrTransactionIdMismatch,
			request.TransactionId().Value(),
			t.transactionId.Value(),
		)
	}

	if t.stop != nil {
		return t, Stopped{}, ErrStopped
	}

	t.stop = &request

	return t, Stopped{ChargePoint: t.chargePoint, Request: request}, nil
}
