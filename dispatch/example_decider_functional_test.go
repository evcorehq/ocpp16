//go:build !unit && !integration

package dispatch_test

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpp16/chargepoint"
	"github.com/evcorehq/ocpp16/decider"
	"github.com/evcorehq/ocpp16/dispatch"
	"github.com/evcorehq/ocpp16/memstore"
	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/authorize"
)

// smallBusiness accepts one idTag. A real Central System implements every
// method of the Decider.
type smallBusiness struct {
	decider.Decider
}

func (smallBusiness) Authorize(
	_ context.Context,
	_ chargepoint.Identity,
	request authorize.Req,
) (authorize.Conf, error) {
	answer := `{"idTagInfo":{"status":"Invalid"}}`
	if request.IdTag().String() == "TAG001" {
		answer = `{"idTagInfo":{"status":"Accepted"}}`
	}

	conf, err := ocpp16j.DecodePayload[authorize.Conf](json.RawMessage(answer))
	if err != nil {
		return authorize.Conf{}, fmt.Errorf("authorize: %w", err)
	}

	return conf, nil
}

// The business decides who may charge, and the Dispatcher does the rest.
func ExampleNew() {
	dispatcher := dispatch.New(dispatch.Config{
		Store: memstore.New(), Decider: smallBusiness{Decider: nil},
	})

	message, err := ocpp16j.Parse(
		[]byte(`[2,"19223201","Authorize",{"idTag":"TAG001"}]`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	call, ok := message.(ocpp16j.Call)
	if !ok {
		return
	}

	answer, err := dispatcher.HandleCall(context.Background(), "CP001", call)
	if err != nil {
		fmt.Println(err)

		return
	}

	frame, err := answer.MarshalJSON()
	fmt.Println(string(frame), err)
	// Output:
	// [3,"19223201",{"idTagInfo":{"status":"Accepted"}}] <nil>
}
