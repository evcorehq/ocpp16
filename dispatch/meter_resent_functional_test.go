//go:build !unit && !integration

package dispatch_test

import (
	"context"
	"testing"

	"github.com/evcorehq/ocpp16/memstore"
	"github.com/evcorehq/ocpp16j"
	types "github.com/evcorehq/ocpp16types"
)

// A Charge Point that did not get the MeterValues.conf sends "this message
// again" (section 3.7.1). It is one report, so its transaction keeps it once.
func TestHandleCall_MeterValuesResent(t *testing.T) {
	t.Parallel()

	const one = 1

	store := memstore.New()
	dispatcher := newDispatcher(store, answering())

	_, err := handle(t, dispatcher, ocpp16j.ActionStartTransaction,
		startPayload)
	if err != nil {
		t.Fatal(err)
	}

	mustHandle(t, dispatcher, ocpp16j.ActionMeterValues, meterPayload,
		emptyConf)
	mustHandle(t, dispatcher, ocpp16j.ActionMeterValues, meterPayload,
		emptyConf)

	transactionId, err := types.NewInteger(one)
	if err != nil {
		t.Fatal(err)
	}

	running, err := store.Transaction(
		context.Background(), chargePointId, transactionId,
	)
	if err != nil {
		t.Fatal(err)
	}

	if got := len(running.MeterValues()); got != one {
		t.Errorf("the transaction has %d meter values, want 1", got)
	}

	checkEvents(t, store, transactionStarted, "TransactionMeterValuesRecorded")
}
