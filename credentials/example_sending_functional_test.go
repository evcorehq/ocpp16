//go:build !unit && !integration

package credentials_test

import (
	"context"
	"fmt"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/credentials"
	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocppsecurity"
)

// profileStore prints each change of a security profile that it opens.
type profileStore struct {
	credentials.Store
}

func (profileStore) ProposeSecurityProfile(
	_ context.Context,
	_ chargepoint.Identity,
	messageId string,
	profile ocppsecurity.Profile,
) error {
	fmt.Println("propose profile", profile, "in", messageId)

	return nil
}

// Open a change before its CALL goes out.
func ExampleSending() {
	message, err := ocpp16j.Parse([]byte(
		`[2,"19223201","ChangeConfiguration",` +
			`{"key":"SecurityProfile","value":"2"}]`,
	))
	if err != nil {
		fmt.Println(err)

		return
	}

	call, ok := message.(ocpp16j.Call)
	if !ok {
		return
	}

	sending := credentials.Sending(profileStore{Store: nil})

	err = sending(context.Background(), "CP001", call)
	fmt.Println(err)
	// Output:
	// propose profile 2 in 19223201
	// <nil>
}
