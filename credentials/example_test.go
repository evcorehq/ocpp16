//go:build !functional && !integration

package credentials_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16/credentials"
)

// Follow the credential changes of every command. The Sender sends the CALLs.
func ExampleNewCaller() {
	var (
		sender credentials.Sender // the connections of the Charge Points
		store  credentials.Store  // the database
	)

	caller := credentials.NewCaller(sender, store)

	fmt.Printf("%T\n", caller) // give it to the Command server
	// Output:
	// *credentials.Caller
}
