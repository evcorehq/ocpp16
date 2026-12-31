//go:build !functional && !integration

package dispatch_test

import (
	"context"
	"encoding/json"
	"errors"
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

// Ask before you send a CALL to a Charge Point. The Central System has not yet
// accepted this one, so it may not start a transaction (OCPP 1.6, section 4.2).
func ExampleDispatcher_Sending() {
	// Without a Decider, a BootNotification.req gets status Pending.
	dispatcher := dispatch.New(dispatch.Config{
		Store: memstore.New(), Decider: nil, Now: nil,
	})

	for _, frame := range []string{
		`[2,"1","BootNotification",` +
			`{"chargePointVendor":"V","chargePointModel":"M"}]`,
		`[2,"2","RemoteStartTransaction",{"idTag":"A1"}]`,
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

		if call.Action() == ocpp16j.ActionBootNotification {
			_, err = dispatcher.HandleCall(
				context.Background(), "CP001", call,
			)
		} else {
			err = dispatcher.Sending(context.Background(), "CP001", call)
		}

		// Any other error is a fault of the store.
		fmt.Println(errors.Is(err, dispatch.ErrNotAccepted))
	}
	// Output:
	// false
	// true
}

// The CALL could not go out, so no answer can belong to it.
func ExampleDispatcher_Discard() {
	const identity = "CP001"

	ctx := context.Background()
	dispatcher := dispatch.New(dispatch.Config{
		Store: memstore.New(), Decider: nil, Now: nil,
	})

	message, err := ocpp16j.Parse([]byte(
		`[2,"19223203","TriggerMessage",{"requestedMessage":"Heartbeat"}]`,
	))
	if err != nil {
		fmt.Println(err)

		return
	}

	trigger, isCall := message.(ocpp16j.Call)
	if !isCall {
		return
	}

	err = dispatcher.Sending(ctx, identity, trigger)
	if err != nil {
		fmt.Println(err)

		return
	}

	// The Charge Point is offline, so nothing of the CALL went out. When that is
	// not sure, do not call Discard: the answer can still come.
	err = dispatcher.Discard(ctx, identity, trigger.UniqueId().String())
	fmt.Println(err)
	// Output: <nil>
}
