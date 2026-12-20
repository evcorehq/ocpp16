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
	// step.
	SaveChargePoint(
		ctx context.Context,
		chargePoint chargepoint.ChargePoint,
		saved ...events.Event,
	) error
}

// Transactions loads and saves transaction aggregates.
type Transactions interface {
	// Transaction returns the transaction of the Charge Point with the
	// transactionId, or an error that wraps [ErrNotFound].
	Transaction(
		ctx context.Context,
		chargePoint chargepoint.Identity,
		transactionId types.Integer,
	) (transaction.Transaction, error)
	// SaveTransaction saves the transaction and its events in one atomic
	// step.
	SaveTransaction(
		ctx context.Context,
		savedTransaction transaction.Transaction,
		saved ...events.Event,
	) error
}
