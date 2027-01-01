//go:build !unit && !integration

package dispatch_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp16/memstore"
	"github.com/evcorehq/ocpp16j"
)

// A Charge Point that did not get the MeterValues.conf sends "this message
// again" (section 3.7.1). It is one report, so its transaction keeps it once.
// A report that differs in any part is another one.
func TestHandleCall_MeterValuesResent(t *testing.T) {
	t.Parallel()

	const (
		twice    = 2
		recorded = "TransactionMeterValuesRecorded"
	)

	for name, test := range map[string]struct {
		next string
		want int
	}{
		"again":         {next: meterPayload, want: once},
		"another value": {next: replaced("1234.5", "1235"), want: twice},
		"another time":  {next: replaced("12:10:00", "12:11:00"), want: twice},
		"another unit": {
			next: replaced(`"1234.5"`, `"1234.5","unit":"kWh"`), want: twice,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			store := memstore.New()
			dispatcher := newDispatcher(store, answering())

			_, err := handle(t, dispatcher, ocpp16j.ActionStartTransaction,
				startPayload)
			if err != nil {
				t.Fatal(err)
			}

			mustHandle(t, dispatcher, ocpp16j.ActionMeterValues, meterPayload,
				emptyConf)
			mustHandle(t, dispatcher, ocpp16j.ActionMeterValues, test.next,
				emptyConf)

			checkEvents(t, store, append(
				[]string{transactionStarted},
				slices.Repeat([]string{recorded}, test.want)...,
			)...)

			checkMeterValues(t, store, test.want)
		})
	}
}

// checkMeterValues checks how many meter values the one transaction has.
func checkMeterValues(t *testing.T, store *memstore.Store, want int) {
	t.Helper()

	kept := onlyTransaction(t, store).MeterValues()
	if len(kept) != want {
		t.Errorf("%d meter values, want %d", len(kept), want)
	}
}

// replaced returns meterPayload with another part.
func replaced(part, other string) string {
	return strings.ReplaceAll(meterPayload, part, other)
}
