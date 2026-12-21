package memstore

import (
	"context"
	"fmt"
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

// identityKey is the key of a Charge Point: its identity in lower case, so
// the store compares identities without regard to case, like the station
// registry of the core (evcorehq/ocpp, migration 0001_station).
type identityKey string

func keyOf(identity chargepoint.Identity) identityKey {
	return identityKey(strings.ToLower(string(identity)))
}

type transactionKey struct {
	chargePoint   identityKey
	transactionId int32
}

// Store is an in-memory store. Use [New].
type Store struct {
	mu           sync.Mutex
	chargePoints map[identityKey]chargepoint.ChargePoint
	transactions map[transactionKey]transaction.Transaction
	outbox       []events.Event
}

// New returns an empty store.
func New() *Store {
	return &Store{
		mu:           sync.Mutex{},
		chargePoints: make(map[identityKey]chargepoint.ChargePoint),
		transactions: make(map[transactionKey]transaction.Transaction),
		outbox:       nil,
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
	saved ...events.Event,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.chargePoints[keyOf(chargePoint.Identity())] = chargePoint
	s.outbox = append(s.outbox, saved...)

	return nil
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

// SaveTransaction saves the transaction and adds its events to the outbox.
func (s *Store) SaveTransaction(
	_ context.Context,
	saved transaction.Transaction,
	savedEvents ...events.Event,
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
func (s *Store) Events() []events.Event {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.outbox)
}
