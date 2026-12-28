//go:build !functional && !integration

package decider_test

import (
	"fmt"
	"time"

	port "github.com/evcorehq/ocpp16/decider"
	"github.com/evcorehq/ocpp16/grpc/decider"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

// The engine connects to the CSMS's Decider service and uses the Client as
// its Decider port. Each call then gets a deadline from the caller, below
// the Charge Point's own timeout (ADR 0017 in evcorehq/ocpp).
func ExampleNewClient() {
	conn, err := grpc.NewClient(
		"csms.example:50051",
		grpc.WithTransportCredentials(
			credentials.NewClientTLSFromCert(nil, ""), // the host's authorities
		),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	defer func() { _ = conn.Close() }()

	var csms port.Decider = decider.NewClient(conn, time.Now)

	fmt.Printf("%T\n", csms)
	// Output: *decider.Client
}
