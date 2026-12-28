//go:build !functional && !integration

package dispatch_test

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/evcorehq/ocpp16/dispatch"
	"github.com/evcorehq/ocpp16/memstore"
	"github.com/evcorehq/ocpp16j"
)

// A Charge Point sends a Heartbeat.req, and the Central System answers with
// its current time (OCPP 1.6, section 4.6). An Action that the receiver does
// not know gets CALLERROR NotImplemented (OCPP-J 1.6, Table 7).
func ExampleDispatcher_HandleCall() {
	now, err := time.Parse(time.RFC3339, "2026-12-21T12:00:00Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	// An embedder also sets a Decider. Heartbeat needs none.
	dispatcher := dispatch.New(dispatch.Config{
		Store:   memstore.New(),
		Decider: nil,
		Now:     func() time.Time { return now },
	})

	for _, frame := range []string{
		`[2,"19223201","Heartbeat",{}]`,
		`[2,"19223202","FooBar",{}]`,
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
		}

		text, err := json.Marshal(answer)
		if err != nil {
			fmt.Println(err)

			return
		}

		fmt.Println(string(text))
	}
	// Output:
	// [3,"19223201",{"currentTime":"2026-12-21T12:00:00Z"}]
	// [4,"19223202","NotImplemented","Requested Action is not known by receiver",{}]
}
