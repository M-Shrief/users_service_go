package main

import (
	"context"
	"log"
	"net/http"

	pingv1 "users_service_go/gen/ping/v1"
	"users_service_go/gen/ping/v1/pingv1connect"

	"connectrpc.com/connect"
)

// An example of the client making request to the gRPC server.

func main() {
	ping_client := pingv1connect.NewPingServiceClient(
		http.DefaultClient,
		"http://localhost:8080",
		connect.WithGRPC(), // comment this line to use connect protocol, but leave it to use gRPC.
	)
	ping_res, err := ping_client.Ping(
		context.Background(),
		&pingv1.PingRequest{Message: "Ping"},
	)
	if err != nil {
		log.Println(err)
		return
	}
	log.Println(ping_res.Message)
}
