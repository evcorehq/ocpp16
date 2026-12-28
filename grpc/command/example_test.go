//go:build !functional && !integration

package command_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16/grpc/command"
	pb "github.com/evcorehq/ocppapi/ocpp16/command"
	"google.golang.org/grpc"
)

// The core serves the CommandService of OCPP 1.6 on its API listener. The
// Caller it passes sends each Call on the Charge Point's open session and
// returns the answer.
func ExampleNewServer() {
	// Put the sessions of the core here. A nil Caller serves no command.
	var caller command.Caller

	server := grpc.NewServer()
	pb.RegisterCommandServiceServer(server, command.NewServer(caller))

	name := pb.CommandService_ServiceDesc.ServiceName
	_, served := server.GetServiceInfo()[name]
	fmt.Println(served)
	// Output: true
}
