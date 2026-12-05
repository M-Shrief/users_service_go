package jwts

import (
	"net/http"
	"users_service_go/gen/jwts/v1/jwtsv1connect"

	"connectrpc.com/connect"
	"connectrpc.com/validate"
)

func Register(mux *http.ServeMux) {
	jwts_s := &JWTsServer{}
	jwts_path, jwts_handler := jwtsv1connect.NewJWTsServiceHandler(
		jwts_s,
		connect.WithInterceptors(validate.NewInterceptor()),
	)
	mux.Handle(jwts_path, jwts_handler)
}
