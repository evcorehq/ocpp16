//go:build !unit && !integration

package credentials_test

import (
	"context"
	"fmt"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/credentials"
	"github.com/evcorehq/ocpp16j"
)

// printStore prints each change that it accepts. A real store keeps the
// changes in a database.
type printStore struct {
	credentials.Store
}

func (printStore) Accept(
	_ context.Context,
	_ chargepoint.Identity,
	messageId string,
) error {
	fmt.Println("accept", messageId)

	return nil
}

// End a change with the answer of the Charge Point.
func ExampleAnswered() {
	identity := chargepoint.Identity("CP001")

	answer, err := ocpp16j.Parse([]byte(`[3,"19223201",{"status":"Accepted"}]`))
	if err != nil {
		fmt.Println(err)

		return
	}

	answered := credentials.Answered(printStore{Store: nil})

	err = answered(
		context.Background(), identity,
		ocpp16j.ActionChangeConfiguration, "19223201", answer,
	)
	fmt.Println(err)
	// Output:
	// accept 19223201
	// <nil>
}
