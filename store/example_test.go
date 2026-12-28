//go:build !functional && !integration

package store_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/memstore"
	"github.com/evcorehq/ocpp16/store"
)

// Load a Charge Point, or start a new one if the store does not know it.
func ExampleChargePoints() {
	ctx := context.Background()

	var chargePoints store.ChargePoints = memstore.New()

	chargePoint, err := chargePoints.ChargePoint(ctx, "CP001")
	if errors.Is(err, store.ErrNotFound) {
		fmt.Println("first contact")

		chargePoint, err = chargepoint.New("CP001"), nil
	}

	if err != nil {
		fmt.Println(err)

		return
	}

	// The Charge Point and its events are saved in one atomic step.
	err = chargePoints.SaveChargePoint(ctx, chargePoint)
	if err != nil {
		fmt.Println(err)

		return
	}

	chargePoint, err = chargePoints.ChargePoint(ctx, "CP001")
	fmt.Println(chargePoint.Identity(), err)
	// Output:
	// first contact
	// CP001 <nil>
}
