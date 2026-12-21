//go:build !functional && !integration

package outbound_test

import (
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpp16/outbound"
	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/reset"
	types "github.com/evcorehq/ocpp16types"
)

// The Central System asks a Charge Point for a hard reset (OCPP 1.6,
// section 5.14) and reads its answer.
func Example() {
	request, err := reset.NewReq(reset.ReqFields{Type: types.ResetTypeHard})
	if err != nil {
		fmt.Println(err)

		return
	}

	uniqueId, err := ocpp16j.NewUniqueId("19223201")
	if err != nil {
		fmt.Println(err)

		return
	}

	call, err := outbound.NewCall(uniqueId, request)
	if err != nil {
		fmt.Println(err)

		return
	}

	text, err := json.Marshal(call)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(text))

	// The Charge Point answers [3,"19223201",{"status":"Accepted"}]. The
	// CALLRESULT has no Action, so the caller names the one it sent.
	conf, err := outbound.DecodeConf(
		call.Action(),
		json.RawMessage(`{"status":"Accepted"}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	if answer, ok := conf.(reset.Conf); ok {
		fmt.Println(answer.Status())
	}
	// Output:
	// [2,"19223201","Reset",{"type":"Hard"}]
	// Accepted
}
