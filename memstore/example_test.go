//go:build !functional && !integration

package memstore_test

import (
	"context"
	"fmt"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/memstore"
)

// Save a Charge Point and load it again.
func ExampleStore() {
	ctx := context.Background()
	memory := memstore.New()

	err := memory.SaveChargePoint(ctx, chargepoint.New("CP001"))
	if err != nil {
		fmt.Println(err)

		return
	}

	loaded, err := memory.ChargePoint(ctx, "CP001")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(loaded.Identity())
	// Output:
	// CP001
}
