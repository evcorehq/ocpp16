//go:build !unit && !integration

package decider_test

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
	types "github.com/evcorehq/ocpp16types"
)

// allowList accepts the idTags of one list. A real Decider implements every
// method. This one embeds the interface, because the example calls only
// Authorize.
type allowList struct {
	decider.Decider

	idTags map[string]bool
}

// Authorize answers Accepted for an idTag of the list, and Invalid for any
// other (OCPP 1.6, section 7.2).
func (list allowList) Authorize(
	_ context.Context,
	_ chargepoint.Identity,
	request authorize.Req,
) (authorize.Conf, error) {
	status := types.AuthorizationStatusInvalid
	if list.idTags[request.IdTag().String()] {
		status = types.AuthorizationStatusAccepted
	}

	info, err := types.NewIdTagInfo(types.IdTagInfoFields{
		Status: status, ExpiryDate: nil, ParentIdTag: nil,
	})
	if err != nil {
		return authorize.Conf{}, err
	}

	return authorize.NewConf(authorize.ConfFields{IdTagInfo: info})
}

// Give the business answers of a Central System, here from a list of idTags.
func ExampleDecider() {
	dispatcher := dispatch.New(dispatch.Config{
		Store: memstore.New(),
		Decider: allowList{
			Decider: nil, idTags: map[string]bool{"RFID-ABC123": true},
		},
		Now: nil,
	})

	for _, frame := range []string{
		`[2,"1","Authorize",{"idTag":"RFID-ABC123"}]`,
		`[2,"2","Authorize",{"idTag":"RFID-UNKNOWN"}]`,
	} {
		message, err := ocpp16j.Parse([]byte(frame))
		if err != nil {
			fmt.Println(err)

			return
		}

		call, isCall := message.(ocpp16j.Call)
		if !isCall {
			return
		}

		answer, err := dispatcher.HandleCall(
			context.Background(), "CP001", call,
		)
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
	}
	// Output:
	// [3,"1",{"idTagInfo":{"status":"Accepted"}}]
	// [3,"2",{"idTagInfo":{"status":"Invalid"}}]
}
