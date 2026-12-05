package router

import (
	"context"
	"log"
	"net/http"
	pingv1 "users_service_go/gen/ping/v1"
	"users_service_go/gen/ping/v1/pingv1connect"
	"users_service_go/server/components/jwts"
	"users_service_go/server/components/users"

	"connectrpc.com/connect"
	"connectrpc.com/validate"
)

func Init() {
	mux := http.NewServeMux()

	RegisterRoutes(mux)

	p := new(http.Protocols)
	p.SetHTTP1(true)
	// Use h2c so we can serve HTTP/2 without TLS.
	p.SetUnencryptedHTTP2(true)
	s := http.Server{
		Addr:      "localhost:3001",
		Handler:   mux,
		Protocols: p,
	}
	err := s.ListenAndServe()
	if err != nil {
		log.Fatalf("Error starting the server: %v", err)
	}

}

func RegisterRoutes(mux *http.ServeMux) {
	RegistedIndexRoutes(mux)

	users.Register(mux)
	jwts.Register(mux)
}

type PingServer struct{}

func (s *PingServer) Ping(
	_ context.Context,
	req *pingv1.PingRequest,
) (*pingv1.PingResponse, error) {
	res := &pingv1.PingResponse{
		Message: "Pong",
	}
	return res, nil
}

func RegistedIndexRoutes(mux *http.ServeMux) {

	ping_s := &PingServer{}
	ping_path, ping_handler := pingv1connect.NewPingServiceHandler(
		ping_s,
		// Validation via Protovalidate is almost always recommended
		connect.WithInterceptors(validate.NewInterceptor()),
	)
	mux.Handle(ping_path, ping_handler)

}
