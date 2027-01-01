package store

import (
	"context"
	"errors"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/events"
	"github.com/evcorehq/ocpp16/transaction"
	types "github.com/evcorehq/ocpp16types"
)

// ErrNotFound is returned when the store holds no aggregate for a key.
var ErrNotFound = errors.New("store: not found")

// ChargePoints loads and saves Charge Point aggregates.
type ChargePoints interface {
	// ChargePoint returns the Charge Point with the identity, or an error
	// that wraps [ErrNotFound].
	ChargePoint(
		ctx context.Context,
		identity chargepoint.Identity,
	) (chargepoint.ChargePoint, error)
	// SaveChargePoint saves the Charge Point and its events in one atomic
	// step. It keeps what [chargepoint.ChargePoint.Triggered] returns too: a
	// pending Charge Point may send those messages.
	SaveChargePoint(
		ctx context.Context,
		chargePoint chargepoint.ChargePoint,
		saved ...events.Record,
	) error
}

// Transactions loads and saves transaction aggregates, and gives each new
// transaction its transactionId.
type Transactions interface {
	// NextTransactionId returns a transactionId that the Central System has
	// never given before, for the StartTransaction.conf of a new
	// transaction (OCPP 1.6, section 4.8). One sequence serves every Charge
	// Point, so a transactionId names one transaction of the Central
	// System. The ids are positive: section 6.46 recommends "unique
	// positive numbers". It returns an error when no id is left.
	NextTransactionId(ctx context.Context) (types.Integer, error)
	// Transaction returns the transaction of the Charge Point with the
	// transactionId, or an error that wraps [ErrNotFound].
	Transaction(
		ctx context.Context,
		chargePoint chargepoint.Identity,
		transactionId types.Integer,
	) (transaction.Transaction, error)
	// Transactions returns the transactions of the Charge Point, the highest
	// transactionId first, and no more than limit. It starts below the
	// transactionId before, or with the highest one when before is nil. It may
	// leave out the meter values.
	Transactions(
		ctx context.Context,
		chargePoint chargepoint.Identity,
		before *types.Integer,
		limit int,
	) ([]transaction.Transaction, error)
	// SaveTransaction saves the transaction and its events in one atomic
	// step.
	SaveTransaction(
		ctx context.Context,
		savedTransaction transaction.Transaction,
		saved ...events.Record,
	) error
}
