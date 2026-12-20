//go:build !functional && !integration

package chargepoint_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16messages/bootnotification"
	types "github.com/evcorehq/ocpp16types"
)

// A Charge Point sends BootNotification.req, and the Central System
// accepts it.
func ExampleChargePoint_Boot() {
	vendor, err := types.NewCiString20Type("VendorX")
	if err != nil {
		fmt.Println(err)

		return
	}

	model, err := types.NewCiString20Type("ModelY")
	if err != nil {
		fmt.Println(err)

		return
	}

	request := bootnotification.NewReq(bootnotification.ReqFields{
		ChargeBoxSerialNumber:   nil,
		ChargePointModel:        model,
		ChargePointSerialNumber: nil,
		ChargePointVendor:       vendor,
		FirmwareVersion:         nil,
		Iccid:                   nil,
		Imsi:                    nil,
		MeterSerialNumber:       nil,
		MeterType:               nil,
	})

	chargePoint, event, err := chargepoint.New("CP001").Boot(
		request,
		types.RegistrationStatusAccepted,
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(chargePoint.RegistrationStatus())
	fmt.Println(event.EventName())
	// Output:
	// Accepted
	// ChargePointBooted
}
