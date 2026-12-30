//go:build !unit && !integration

package memstore_test

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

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
	transactionId                      = 7
	otherId                            = 8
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

	info, err := types.NewIdTagInfo(types.IdTagInfoFields{
		ExpiryDate:  nil,
		ParentIdTag: nil,
		Status:      types.AuthorizationStatusAccepted,
	})
	if err != nil {
		t.Fatal(err)
	}

	response, err := starttransaction.NewConf(starttransaction.ConfFields{
		IdTagInfo:     info,
		TransactionId: integer(t, value),
	})
	if err != nil {
		t.Fatal(err)
	}

	result, _ := transaction.Start(identity, request, response)

	return result
}

// The time of receipt of every record.
const (
	receivedSeconds = 1_797_840_000
	noNanoseconds   = 0
)

func record(event events.Event) events.Record {
	return events.Record{
		Event: event, ReceivedAt: time.Unix(receivedSeconds, noNanoseconds),
	}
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
		record(firstEvent),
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
		record(firstEvent),
	)
	if err != nil {
		t.Fatal(err)
	}

	err = memory.SaveTransaction(
		t.Context(),
		started(t, transactionId),
		record(secondEvent),
	)
	if err != nil {
		t.Fatal(err)
	}

	saved := memory.Events()
	if !slices.Equal(saved, []events.Record{
		record(firstEvent),
		record(secondEvent),
	}) {
		t.Fatalf("Events() = %v", saved)
	}

	clear(saved)

	if !slices.Contains(memory.Events(), record(firstEvent)) {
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
				record(namedEvent(name)),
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

// Section 4.8: the Central System gives each transaction a transactionId;
// section 6.46 recommends unique positive numbers.
func TestNextTransactionId(t *testing.T) {
	t.Parallel()

	const calls = 3

	memory := memstore.New()

	var want int32

	for range calls {
		want++

		next, err := memory.NextTransactionId(t.Context())
		if err != nil {
			t.Fatalf("NextTransactionId() error = %v", err)
		}

		if next.Value() != want {
			t.Errorf("NextTransactionId() = %d, want %d", next.Value(), want)
		}
	}
}

// Many goroutines never get the same transactionId.
func TestNextTransactionId_Concurrent(t *testing.T) {
	t.Parallel()

	const callers = 32

	memory := memstore.New()
	ids := make(chan int32, callers)

	var group sync.WaitGroup
	for range callers {
		group.Go(func() {
			next, err := memory.NextTransactionId(t.Context())
			if err != nil {
				t.Error(err)

				return
			}

			ids <- next.Value()
		})
	}

	group.Wait()
	close(ids)

	if unique := uniqueIDs(t, ids); unique != callers {
		t.Errorf("got %d unique ids, want %d", unique, callers)
	}
}

// uniqueIDs reads every id and fails the test for each one seen twice. It
// returns the number of distinct ids.
func uniqueIDs(t *testing.T, ids <-chan int32) int {
	t.Helper()

	seen := make(map[int32]bool)

	for id := range ids {
		if seen[id] {
			t.Errorf("NextTransactionId() gave %d twice", id)
		}

		seen[id] = true
	}

	return len(seen)
}

// pageOf returns the ids of a page of one transaction.
func pageOf(
	t *testing.T, memory *memstore.Store, before *types.Integer,
) []int32 {
	t.Helper()

	const oneTransaction = 1

	page, err := memory.Transactions(
		t.Context(), identity, before, oneTransaction,
	)
	if err != nil {
		t.Fatal(err)
	}

	ids := make([]int32, len(page))
	for index, found := range page {
		ids[index] = found.TransactionId().Value()
	}

	return ids
}

// A limit that a caller did not check gives no transaction, and no panic.
func TestTransactions_negativeLimit(t *testing.T) {
	t.Parallel()

	const negative = -1

	memory := memstore.New()

	err := memory.SaveTransaction(t.Context(), started(t, transactionId))
	if err != nil {
		t.Fatal(err)
	}

	page, err := memory.Transactions(t.Context(), identity, nil, negative)
	if err != nil || page == nil || len(page) != len([]int32{}) {
		t.Errorf("got %v, %v, want no transactions", page, err)
	}
}

// The highest transactionId comes first, and a page starts below the last
// one of the page before.
func TestTransactions(t *testing.T) {
	t.Parallel()

	memory := memstore.New()
	lower, higher := integer(t, transactionId), integer(t, otherId)

	err := errors.Join(
		memory.SaveTransaction(t.Context(), started(t, transactionId)),
		memory.SaveTransaction(t.Context(), started(t, otherId)),
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		before *types.Integer
		want   []int32
	}{
		{before: nil, want: []int32{otherId}},
		{before: &higher, want: []int32{transactionId}},
		{before: &lower, want: []int32{}},
	} {
		got := pageOf(t, memory, test.before)
		if !slices.Equal(got, test.want) {
			t.Errorf("before %v: %v, want %v", test.before, got, test.want)
		}
	}
}
