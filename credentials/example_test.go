//go:build !functional && !integration

package credentials_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16/credentials"
	"github.com/evcorehq/ocpp16/session"
)

// Follow the credential changes of every command. The Runner sends the
// CALLs and shows each answer to Answered.
func ExampleNewCaller() {
	var (
		config session.Config    // the store, the sender and the handler
		store  credentials.Store // the database of the core
	)

	config.Answered = credentials.Answered(store)
	caller := credentials.NewCaller(session.New(config), store)

	fmt.Printf("%T\n", caller) // give it to the Command server
	// Output:
	// *credentials.Caller
}
