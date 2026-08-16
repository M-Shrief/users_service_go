package users

import (
	"net/http"
	"users_service_go/gen/users/v1/usersv1connect"

	"connectrpc.com/connect"
	"connectrpc.com/validate"
)

func Register(mux *http.ServeMux) {
	user_s := &UserServer{}
	users_path, users_handler := usersv1connect.NewUsersServiceHandler(
		user_s,
		connect.WithInterceptors(validate.NewInterceptor()),
	)
	mux.Handle(users_path, users_handler)
}
