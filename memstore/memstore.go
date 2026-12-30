package memstore

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/events"
	"github.com/evcorehq/ocpp16/store"
	"github.com/evcorehq/ocpp16/transaction"
	types "github.com/evcorehq/ocpp16types"
)

// Compile-time interface verification.
var (
	_ store.ChargePoints = (*Store)(nil)
	_ store.Transactions = (*Store)(nil)
)

// errNoTransactionId is returned when every positive transactionId has been
// given.
var errNoTransactionId = errors.New("memstore: no transactionId left")

const (
	// noTransactionId is the last transactionId of a new store: none.
	noTransactionId int32 = 0
	// idStep is the step between two transactionIds.
	idStep = 1
	// noItems is the smallest limit of a page.
	noItems = 0
)

// identityKey is the key of a Charge Point: its identity in lower case, so
// the store compares identities without regard to case, like the station
// registry of the core (evcorehq/ocpp, migration 0001_station).
type identityKey string

// keyOf uses Go's Unicode lower case. PostgreSQL lower() follows the
// database collation and can differ outside ASCII, so a PostgreSQL adapter
// of the store port must use the same rule as this one (for example a C or
// UTF-8 collation that agrees with Go) or keep identities to ASCII.
func keyOf(identity chargepoint.Identity) identityKey {
	return identityKey(strings.ToLower(string(identity)))
}

type transactionKey struct {
	chargePoint   identityKey
	transactionId int32
}

// Store is an in-memory store. Use [New].
type Store struct {
	mu                sync.Mutex
	chargePoints      map[identityKey]chargepoint.ChargePoint
	transactions      map[transactionKey]transaction.Transaction
	lastTransactionId int32
	outbox            []events.Record
}

// New returns an empty store.
func New() *Store {
	return &Store{
		mu:                sync.Mutex{},
		chargePoints:      make(map[identityKey]chargepoint.ChargePoint),
		transactions:      make(map[transactionKey]transaction.Transaction),
		lastTransactionId: noTransactionId,
		outbox:            nil,
	}
}

// ChargePoint returns the Charge Point with the identity, or an error that
// wraps [store.ErrNotFound].
func (s *Store) ChargePoint(
	_ context.Context,
	identity chargepoint.Identity,
) (chargepoint.ChargePoint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	chargePoint, ok := s.chargePoints[keyOf(identity)]
	if !ok {
		return chargepoint.ChargePoint{}, fmt.Errorf(
			"charge point %q: %w",
			identity,
			store.ErrNotFound,
		)
	}

	return chargePoint, nil
}

// SaveChargePoint saves the Charge Point and adds its events to the outbox.
func (s *Store) SaveChargePoint(
	_ context.Context,
	chargePoint chargepoint.ChargePoint,
	saved ...events.Record,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.chargePoints[keyOf(chargePoint.Identity())] = chargePoint
	s.outbox = append(s.outbox, saved...)

	return nil
}

// NextTransactionId returns the next transactionId: 1 for the first
// transaction of the store, then 2, 3 and on. It returns an error when the
// ids reach the maximum of an OCPP 1.6 integer (2147483647).
func (s *Store) NextTransactionId(
	_ context.Context,
) (types.Integer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.lastTransactionId == math.MaxInt32 {
		return types.Integer{}, errNoTransactionId
	}

	next, err := types.NewInteger(int(s.lastTransactionId) + idStep)
	if err != nil {
		// Unreachable: the id is below math.MaxInt32, so it fits.
		return types.Integer{}, fmt.Errorf("memstore: %w", err)
	}

	s.lastTransactionId = next.Value()

	return next, nil
}

// Transaction returns the transaction of the Charge Point with the
// transactionId, or an error that wraps [store.ErrNotFound].
func (s *Store) Transaction(
	_ context.Context,
	chargePoint chargepoint.Identity,
	transactionId types.Integer,
) (transaction.Transaction, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	found, ok := s.transactions[transactionKey{
		chargePoint:   keyOf(chargePoint),
		transactionId: transactionId.Value(),
	}]
	if !ok {
		return transaction.Transaction{}, fmt.Errorf(
			"transaction %d of charge point %q: %w",
			transactionId.Value(),
			chargePoint,
			store.ErrNotFound,
		)
	}

	return found, nil
}

// Transactions returns the transactions of the Charge Point, the highest
// transactionId first, and no more than limit. It starts below the
// transactionId before, or with the highest one when before is nil. A negative
// limit gives none.
func (s *Store) Transactions(
	_ context.Context,
	chargePoint chargepoint.Identity,
	before *types.Integer,
	limit int,
) ([]transaction.Transaction, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var found []transaction.Transaction

	for key, saved := range s.transactions {
		if key.chargePoint == keyOf(chargePoint) &&
			(before == nil || key.transactionId < before.Value()) {
			found = append(found, saved)
		}
	}

	slices.SortFunc(found, func(a, b transaction.Transaction) int {
		return cmp.Compare(b.TransactionId().Value(), a.TransactionId().Value())
	})

	return found[:min(max(limit, noItems), len(found))], nil
}

// SaveTransaction saves the transaction and adds its events to the outbox.
func (s *Store) SaveTransaction(
	_ context.Context,
	saved transaction.Transaction,
	savedEvents ...events.Record,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.transactions[transactionKey{
		chargePoint:   keyOf(saved.ChargePoint()),
		transactionId: saved.TransactionId().Value(),
	}] = saved
	s.outbox = append(s.outbox, savedEvents...)

	return nil
}

// Events returns a copy of the outbox: every saved event, in order.
func (s *Store) Events() []events.Record {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.outbox)
}
