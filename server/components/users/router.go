package users

import (
	"context"
	"fmt"
	"net/http"
	usersv1 "users_service_go/gen/users/v1"
	"users_service_go/server/internal/errs"
	"users_service_go/server/internal/logger"

	"connectrpc.com/connect"
)

type UserServer struct{}

func (s *UserServer) GetAllUsers(ctx context.Context, req *usersv1.GetAllUsersRequest) (*usersv1.GetAllUsersResponse, error) {
	// Extract CallInfo from context
	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header couldn't be extracted"))
	}
	// Extract a specific header value
	auth_header := callInfo.RequestHeader().Get("Authorization")
	if auth_header == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header is missing"))
	}

	result, err := GetAll_Service(auth_header[7:], req)
	if err != nil {
		if auth_error, ok := err.(*errs.AuthError); ok {
			return nil, connect.NewError(connect.CodeUnauthenticated, auth_error)
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusBadRequest:
				return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
			default:
				return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in GET /users")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
		}
	}

	return result, nil
}

func (s *UserServer) GetCurrentUser(ctx context.Context, req *usersv1.GetCurrentUserRequest) (*usersv1.GetCurrentUserResponse, error) {
	// Extract CallInfo from context
	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header couldn't be extracted"))
	}
	// Extract a specific header value
	auth_header := callInfo.RequestHeader().Get("Authorization")
	if auth_header == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header is missing"))
	}

	result, err := GetCurrentUser_Service(ctx, auth_header[7:], req)
	if err != nil {
		if auth_error, ok := err.(*errs.AuthError); ok {
			return nil, connect.NewError(connect.CodeUnauthenticated, auth_error)
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusNotFound:
				return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("User's not Found"))
			case http.StatusBadRequest:
				return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
			default:
				return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in GET /users/me")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
		}
	}

	return result, nil

}

func (s *UserServer) GetUserById(ctx context.Context, req *usersv1.GetUserByIdRequest) (*usersv1.GetUserByIdResponse, error) {
	// Extract CallInfo from context
	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header couldn't be extracted"))
	}
	// Extract a specific header value
	auth_header := callInfo.RequestHeader().Get("Authorization")
	if auth_header == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header is missing"))
	}

	result, err := GetOneById_Service(ctx, auth_header[7:], req)
	if err != nil {
		if auth_error, ok := err.(*errs.AuthError); ok {
			return nil, connect.NewError(connect.CodeUnauthenticated, auth_error)
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusNotFound:
				return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("User's not Found"))
			case http.StatusBadRequest:
				return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
			default:
				return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in GET /users/me")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
		}
	}

	return result, nil
}

func (s *UserServer) Signup(ctx context.Context, req *usersv1.SignupRequest) (*usersv1.SignupResponse, error) {
	result, err := Signup_Service(ctx, req)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusConflict:
				return nil, connect.NewError(connect.CodeAlreadyExists, api_error)
			case http.StatusBadRequest:
				return nil, connect.NewError(connect.CodeInvalidArgument, api_error)
			default:
				return nil, connect.NewError(connect.CodeInvalidArgument, api_error)
			}
		} else {
			logger.Error().Err(err).Msg("Unknown error in Users' Signup")
			return nil, connect.NewError(connect.CodeUnknown, fmt.Errorf("Bad Request signing up user."))
		}
	}

	return result, nil
}

func (s *UserServer) Login(ctx context.Context, req *usersv1.LoginRequest) (*usersv1.LoginResponse, error) {
	result, err := Login_Service(ctx, req)
	if err != nil {
		if auth_error, ok := err.(*errs.APIError); ok {
			return nil, connect.NewError(connect.CodeUnauthenticated, auth_error)
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusNotFound:
				return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("User is not found"))
			case http.StatusBadRequest:
				if api_error.Message == "" {
					api_error.Message = "Bad request, try again later"
				}
				return nil, connect.NewError(connect.CodeInvalidArgument, api_error)
			default:
				return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in POST /users/login")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
		}
	}

	return result, nil
}

func (s *UserServer) UpdateCurrentUser(ctx context.Context, req *usersv1.UpdateCurrentUserRequest) (*usersv1.UpdateCurrentUserResponse, error) {
	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header couldn't be extracted"))
	}
	auth_header := callInfo.RequestHeader().Get("Authorization")
	if auth_header == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header is missing"))
	}

	err := UpdateCurrentUser_Service(ctx, auth_header[7:], req)
	if err != nil {
		if auth_error, ok := err.(*errs.AuthError); ok {
			return nil, connect.NewError(connect.CodeUnauthenticated, auth_error)
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusConflict:
				return nil, connect.NewError(connect.CodeAlreadyExists, api_error)
			case http.StatusNotFound:
				return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("User's not Found"))
			case http.StatusBadRequest:
				if api_error.Message == "" {
					api_error.Message = "Bad request, try again later"
				}
				return nil, connect.NewError(connect.CodeInvalidArgument, api_error)
			default:
				return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in PUT /users/me")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
		}
	}

	return &usersv1.UpdateCurrentUserResponse{}, nil
}

func (s *UserServer) UpdateUserById(ctx context.Context, req *usersv1.UpdateUserByIdRequest) (*usersv1.UpdateUserByIdResponse, error) {
	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header couldn't be extracted"))
	}
	auth_header := callInfo.RequestHeader().Get("Authorization")
	if auth_header == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header is missing"))
	}

	err := UpdateUserById_Service(ctx, auth_header[7:], req)
	if err != nil {
		if auth_error, ok := err.(*errs.AuthError); ok {
			return nil, connect.NewError(connect.CodeUnauthenticated, auth_error)
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusConflict:
				return nil, connect.NewError(connect.CodeAlreadyExists, api_error)
			case http.StatusNotFound:
				return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("User's not Found"))
			case http.StatusBadRequest:
				if api_error.Message == "" {
					api_error.Message = "Bad request, try again later"
				}
				return nil, connect.NewError(connect.CodeInvalidArgument, api_error)
			default:
				return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in PUT /users/{id}")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
		}
	}

	return &usersv1.UpdateUserByIdResponse{}, nil
}

func (s *UserServer) BanUserById(ctx context.Context, req *usersv1.BanUserByIdRequest) (*usersv1.BanUserByIdResponse, error) {
	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header couldn't be extracted"))
	}
	auth_header := callInfo.RequestHeader().Get("Authorization")
	if auth_header == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header is missing"))
	}

	err := BanUserById_Service(ctx, auth_header[7:], req)
	if err != nil {
		if auth_error, ok := err.(*errs.AuthError); ok {
			return nil, connect.NewError(connect.CodeUnauthenticated, auth_error)
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusBadRequest:
				return nil, connect.NewError(connect.CodeInvalidArgument, api_error)
			default:
				return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in PUT /users/{id}/ban")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
		}
	}

	return &usersv1.BanUserByIdResponse{}, nil
}

func (s *UserServer) DeleteCurrentUser(ctx context.Context, req *usersv1.DeleteCurrentUserRequest) (*usersv1.DeleteCurrentUserResponse, error) {
	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header couldn't be extracted"))
	}
	auth_header := callInfo.RequestHeader().Get("Authorization")
	if auth_header == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header is missing"))
	}

	err := DeleteCurrentUser_Service(ctx, auth_header[7:], req)
	if err != nil {
		if auth_error, ok := err.(*errs.AuthError); ok {
			return nil, connect.NewError(connect.CodeUnauthenticated, auth_error)
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusConflict:
				return nil, connect.NewError(connect.CodeAlreadyExists, api_error)
			case http.StatusBadRequest:
				return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
			default:
				return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in DELETE /users/me")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
		}
	}

	return &usersv1.DeleteCurrentUserResponse{}, nil
}

func (s *UserServer) DeleteUserById(ctx context.Context, req *usersv1.DeleteUserByIdRequest) (*usersv1.DeleteUserByIdResponse, error) {
	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header couldn't be extracted"))
	}
	auth_header := callInfo.RequestHeader().Get("Authorization")
	if auth_header == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header is missing"))
	}

	err := DeleteUserByID_Service(ctx, auth_header[7:], req)
	if err != nil {
		if auth_error, ok := err.(*errs.AuthError); ok {
			return nil, connect.NewError(connect.CodeUnauthenticated, auth_error)
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusConflict:
				return nil, connect.NewError(connect.CodeAlreadyExists, api_error)
			case http.StatusBadRequest:
				return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
			default:
				return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in DELETE /users/{id}")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
		}
	}

	return &usersv1.DeleteUserByIdResponse{}, nil
}
