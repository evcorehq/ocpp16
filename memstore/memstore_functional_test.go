//go:build !unit && !integration

package memstore_test

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/events"
	"github.com/evcorehq/ocpp16/memstore"
	"github.com/evcorehq/ocpp16/store"
	"github.com/evcorehq/ocpp16/transaction"
	"github.com/evcorehq/ocpp16messages/starttransaction"
	types "github.com/evcorehq/ocpp16types"
)

const (
	identity      chargepoint.Identity = "CP001"
	connectorId   int                  = 1
	meterStart    int                  = 0
	transactionId int                  = 7
	otherId       int                  = 8
)

type namedEvent string

const (
	firstEvent  namedEvent = "first"
	secondEvent namedEvent = "second"
)

func (e namedEvent) EventName() string {
	return string(e)
}

func integer(t *testing.T, value int) types.Integer {
	t.Helper()

	result, err := types.NewInteger(value)
	if err != nil {
		t.Fatal(err)
	}

	return result
}

func started(t *testing.T, value int) transaction.Transaction {
	t.Helper()

	tag, err := types.NewCiString20Type("TAG001")
	if err != nil {
		t.Fatal(err)
	}

	timestamp, err := types.NewDateTime("2026-12-20T10:00:00Z")
	if err != nil {
		t.Fatal(err)
	}

	request, err := starttransaction.NewReq(starttransaction.ReqFields{
		ConnectorId:   integer(t, connectorId),
		IdTag:         types.NewIdToken(tag),
		MeterStart:    integer(t, meterStart),
		ReservationId: nil,
		Timestamp:     timestamp,
	})
	if err != nil {
		t.Fatal(err)
	}

	result, _ := transaction.Start(
		identity,
		integer(t, value),
		request,
	)

	return result
}

func TestChargePoint_NotFound(t *testing.T) {
	t.Parallel()

	_, err := memstore.New().ChargePoint(t.Context(), identity)
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("ChargePoint() error = %v, want ErrNotFound", err)
	}
}

func TestSaveChargePoint(t *testing.T) {
	t.Parallel()

	memory := memstore.New()

	err := memory.SaveChargePoint(
		t.Context(),
		chargepoint.New(identity),
		firstEvent,
	)
	if err != nil {
		t.Fatal(err)
	}

	loaded, err := memory.ChargePoint(t.Context(), identity)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.Identity() != identity {
		t.Errorf("Identity() = %q", loaded.Identity())
	}
}

func TestTransaction_NotFound(t *testing.T) {
	t.Parallel()

	_, err := memstore.New().
		Transaction(t.Context(), identity, integer(t, transactionId))
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("Transaction() error = %v, want ErrNotFound", err)
	}
}

func TestSaveTransaction(t *testing.T) {
	t.Parallel()

	memory := memstore.New()

	err := memory.SaveTransaction(t.Context(), started(t, transactionId))
	if err != nil {
		t.Fatal(err)
	}

	loaded, err := memory.Transaction(
		t.Context(),
		identity,
		integer(t, transactionId),
	)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.TransactionId().Value() != int32(transactionId) {
		t.Errorf("TransactionId() = %d", loaded.TransactionId().Value())
	}

	_, err = memory.Transaction(t.Context(), "CP002", integer(t, transactionId))
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("Transaction() of another Charge Point error = %v", err)
	}
}

func TestEvents(t *testing.T) {
	t.Parallel()

	memory := memstore.New()

	err := memory.SaveChargePoint(
		t.Context(),
		chargepoint.New(identity),
		firstEvent,
	)
	if err != nil {
		t.Fatal(err)
	}

	err = memory.SaveTransaction(
		t.Context(),
		started(t, transactionId),
		secondEvent,
	)
	if err != nil {
		t.Fatal(err)
	}

	saved := memory.Events()
	if !slices.Equal(saved, []events.Event{
		firstEvent,
		secondEvent,
	}) {
		t.Fatalf("Events() = %v", saved)
	}

	clear(saved)

	if !slices.Contains(memory.Events(), events.Event(firstEvent)) {
		t.Error("Events() returned the outbox itself, not a copy")
	}
}

func TestStore_Concurrent(t *testing.T) {
	t.Parallel()

	const writers = 16

	memory := memstore.New()
	key := integer(t, transactionId)
	saved := started(t, transactionId)

	var group sync.WaitGroup
	for index := range writers {
		group.Go(func() {
			name := chargepoint.Identity(fmt.Sprintf("CP%03d", index))

			_ = memory.SaveChargePoint(
				t.Context(),
				chargepoint.New(name),
				namedEvent(name),
			)
			_, _ = memory.ChargePoint(t.Context(), name)
			_ = memory.SaveTransaction(t.Context(), saved)
			_, _ = memory.Transaction(t.Context(), identity, key)
			_ = memory.Events()
		})
	}

	group.Wait()

	if got := len(memory.Events()); got != writers {
		t.Errorf("len(Events()) = %d, want %d", got, writers)
	}
}

// Identities are compared without regard to case (evcorehq/ocpp, migration
// 0001_station).
func TestStore_IdentityIgnoresCase(t *testing.T) {
	t.Parallel()

	memory := memstore.New()

	err := memory.SaveChargePoint(t.Context(), chargepoint.New("CP001"))
	if err != nil {
		t.Fatal(err)
	}

	loaded, err := memory.ChargePoint(t.Context(), "cp001")
	if err != nil {
		t.Fatalf("ChargePoint(cp001) error = %v", err)
	}

	if loaded.Identity() != "CP001" {
		t.Errorf(
			"Identity() = %q, want the identity as saved",
			loaded.Identity(),
		)
	}

	err = memory.SaveTransaction(t.Context(), started(t, otherId))
	if err != nil {
		t.Fatal(err)
	}

	_, err = memory.Transaction(t.Context(), "cp001", integer(t, otherId))
	if err != nil {
		t.Errorf("Transaction(cp001) error = %v", err)
	}
}
