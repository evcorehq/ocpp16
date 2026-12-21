//go:build !functional && !integration

package transaction_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16/transaction"
	"github.com/evcorehq/ocpp16messages/starttransaction"
	types "github.com/evcorehq/ocpp16types"
)

// A Charge Point sends StartTransaction.req. The Central System answers
// with a transactionId, which a real Central System takes from
// store.Transactions.NextTransactionId.
func ExampleStart() {
	const first, meter = 1, 0

	// The first connector, and the first transactionId of the store.
	one, err := types.NewInteger(first)
	if err != nil {
		fmt.Println(err)

		return
	}

	meterStart, err := types.NewInteger(meter)
	if err != nil {
		fmt.Println(err)

		return
	}

	tag, err := types.NewCiString20Type("TAG001")
	if err != nil {
		fmt.Println(err)

		return
	}

	timestamp, err := types.NewDateTime("2026-12-21T10:00:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := starttransaction.NewReq(starttransaction.ReqFields{
		ConnectorId:   one,
		IdTag:         types.NewIdToken(tag),
		MeterStart:    meterStart,
		ReservationId: nil,
		Timestamp:     timestamp,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	info, err := types.NewIdTagInfo(types.IdTagInfoFields{
		ExpiryDate:  nil,
		ParentIdTag: nil,
		Status:      types.AuthorizationStatusAccepted,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	response, err := starttransaction.NewConf(starttransaction.ConfFields{
		IdTagInfo:     info,
		TransactionId: one,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	started, event := transaction.Start("CP001", request, response)

	fmt.Println(started.TransactionId(), event.EventName())
	// Output:
	// 1 TransactionStarted
}

// Read the number of a Raw sampled value as a decimal.
func ExampleValue() {
	sampled, err := types.NewSampledValue(types.SampledValueFields{
		Value:     "15.25",
		Context:   nil,
		Format:    nil,
		Measurand: nil,
		Phase:     nil,
		Location:  nil,
		Unit:      nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	value, err := transaction.Value(sampled)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(value)
	// Output:
	// 15.25
}
