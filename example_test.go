//go:build !functional && !integration

package ocpp16_test

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpp16/dispatch"
	"github.com/evcorehq/ocpp16/memstore"
	"github.com/evcorehq/ocpp16j"
)

// Example runs the engine for one message, without a network: a Charge Point
// reports the status of a connector, the Dispatcher saves it with its event and
// answers.
func Example() {
	ctx := context.Background()
	store := memstore.New()

	// StatusNotification needs no business answer, so no Decider. When Now
	// is nil, the Dispatcher uses the clock of the computer.
	dispatcher := dispatch.New(dispatch.Config{
		Store: store, Decider: nil, Now: nil,
	})

	message, err := ocpp16j.Parse([]byte(
		`[2,"19223201","StatusNotification",{"connectorId":1,` +
			`"errorCode":"NoError","status":"Available"}]`,
	))
	if err != nil {
		fmt.Println(err)

		return
	}

	call, isCall := message.(ocpp16j.Call)
	if !isCall {
		return
	}

	answer, err := dispatcher.HandleCall(ctx, "CP001", call)
	if err != nil {
		fmt.Println(err)

		return
	}

	text, err := json.Marshal(answer)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(text))

	for _, record := range store.Events() {
		fmt.Println(record.Event.EventName())
	}
	// Output:
	// [3,"19223201",{}]
	// ChargePointStatusReported
}
