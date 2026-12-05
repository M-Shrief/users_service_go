package jwts

import (
	"context"
	"fmt"
	"net/http"
	jwtsv1 "users_service_go/gen/jwts/v1"
	usersv1 "users_service_go/gen/users/v1"
	"users_service_go/server/internal/errs"
	"users_service_go/server/internal/logger"
	"users_service_go/server/internal/utils"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type JWTsServer struct{}

func (s *JWTsServer) Refresh(ctx context.Context, input *jwtsv1.RefreshRequest) (*jwtsv1.RefreshResponse, error) {
	// Extract CallInfo from context
	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("refresh_token header in request metadata couldn't be extracted"))
	}
	// Extract a specific header value
	RefreshToken := callInfo.RequestHeader().Get("refresh_token")
	if RefreshToken == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("refresh_token header is missing"))
	}

	access_token, refresh_token, err := Refresh_Service(ctx, RefreshToken)
	if err != nil {
		if auth_error, ok := err.(*errs.AuthError); ok {
			return nil, connect.NewError(connect.CodeUnauthenticated, auth_error)
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusNotFound:
				return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("JWT is not found"))
			case http.StatusBadRequest:
				return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
			default:
				return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in GET /jwts/{id}")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
		}
	}

	return &jwtsv1.RefreshResponse{AccessToken: *access_token, RefreshToken: *refresh_token}, nil

}

func (s *JWTsServer) GetAllJWTs(ctx context.Context, input *jwtsv1.GetAllJWTsRequest) (*jwtsv1.GetAllJWTsResponse, error) {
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

	data, total_count, err := GetAll_Service(auth_header[7:], int(input.Limit), int(input.Offset), nil, nil)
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
			logger.Error().Err(api_error).Msg("Error in GET /jwts")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
		}
	}

	return &jwtsv1.GetAllJWTsResponse{
		Data:       data,
		TotalCount: total_count,
		Offset:     input.Offset,
		Limit:      input.Offset,
	}, nil
}

func (s *JWTsServer) GetAllJWTsByFamily(ctx context.Context, input *jwtsv1.GetAllJWTsByFamilyRequest) (*jwtsv1.GetAllJWTsByFamilyResponse, error) {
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

	family_id, _ := uuid.Parse(input.FamilyId)
	data, total_count, err := GetAll_Service(auth_header[7:], int(input.Limit), int(input.Offset), &family_id, nil)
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
			logger.Error().Err(api_error).Msg("Error in GET /jwts")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
		}
	}

	return &jwtsv1.GetAllJWTsByFamilyResponse{
		Data:       data,
		TotalCount: total_count,
		Offset:     input.Offset,
		Limit:      input.Offset,
	}, nil
}

func (s *JWTsServer) GetAllJWTsByUser(ctx context.Context, input *jwtsv1.GetAllJWTsByUserRequest) (*jwtsv1.GetAllJWTsByUserResponse, error) {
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

	user_id, _ := uuid.Parse(input.UserId)
	data, total_count, err := GetAll_Service(auth_header[7:], int(input.Limit), int(input.Offset), nil, &user_id)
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
			logger.Error().Err(api_error).Msg("Error in GET /jwts")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
		}
	}

	return &jwtsv1.GetAllJWTsByUserResponse{
		Data:       data,
		TotalCount: total_count,
		Offset:     input.Offset,
		Limit:      input.Offset,
	}, nil
}

func (s *JWTsServer) GetJWTById(ctx context.Context, input *jwtsv1.GetJWTByIdRequest) (*jwtsv1.GetJWTByIdResponse, error) {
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

	data, err := GetOneByID_Service(ctx, auth_header[7:], input)
	if err != nil {
		if auth_error, ok := err.(*errs.AuthError); ok {
			return nil, connect.NewError(connect.CodeUnauthenticated, auth_error)
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusNotFound:
				return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("JWT is not found"))
			case http.StatusBadRequest:
				return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
			default:
				return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in GET /jwts/{id}")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
		}
	}

	return &jwtsv1.GetJWTByIdResponse{
		Jti:       data.JTI.String(),
		FamilyId:  data.FamilyID.String(),
		TokenType: string(data.TokenType),
		Used:      data.Used,
		IsBanned:  data.IsBanned,
		Exp:       timestamppb.New(data.Exp),
		Iat:       timestamppb.New(data.Iat),
		UserId:    data.UserID.String(),
		User: &usersv1.User{
			Id:       data.User.ID.String(),
			Username: data.User.Username,
			Roles:    utils.EnumSliceToStringSlice(data.User.Roles),
		},
	}, nil
}

func (s *JWTsServer) UpdateJWTById(ctx context.Context, input *jwtsv1.UpdateJWTByIdRequest) (*jwtsv1.UpdateJWTByIdResponse, error) {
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

	err := UpdateOneByID_Service(ctx, auth_header[7:], input)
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
			logger.Error().Err(api_error).Msg("Error in PUT /jwts/{id}")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
		}
	}

	return &jwtsv1.UpdateJWTByIdResponse{}, nil
}

func (s *JWTsServer) BanJWTById(ctx context.Context, input *jwtsv1.BanJWTByIdRequest) (*jwtsv1.BanJWTByIdResponse, error) {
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

	new_input := &jwtsv1.UpdateJWTByIdRequest{}
	is_banned := true
	new_input.IsBanned = &is_banned
	new_input.Jti = input.Jti

	err := UpdateOneByID_Service(ctx, auth_header[7:], new_input)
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
			logger.Error().Err(api_error).Msg("Error in PUT /jwts/{id}")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
		}
	}

	return &jwtsv1.BanJWTByIdResponse{}, nil
}

func (s *JWTsServer) BanJWTsByFamily(ctx context.Context, input *jwtsv1.BanJWTsByFamilyRequest) (*jwtsv1.BanJWTsByFamilyResponse, error) {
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

	family_id, _ := uuid.Parse(input.FamilyId)
	err := BanJWTsWithFilters_Service(ctx, auth_header[7:], &family_id, nil)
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
			logger.Error().Err(api_error).Msg("Error in PUT /jwts/family/{id}/ban")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
		}
	}

	return &jwtsv1.BanJWTsByFamilyResponse{}, nil
}

func (s *JWTsServer) BanJWTsByUser(ctx context.Context, input *jwtsv1.BanJWTsByUserRequest) (*jwtsv1.BanJWTsByUserResponse, error) {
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

	user_id, _ := uuid.Parse(input.UserId)
	err := BanJWTsWithFilters_Service(ctx, auth_header[7:], nil, &user_id)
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
			logger.Error().Err(api_error).Msg("Error in PUT /jwts/user/{id}/ban")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
		}
	}

	return &jwtsv1.BanJWTsByUserResponse{}, nil
}

func (s *JWTsServer) DeleteJWTById(ctx context.Context, input *jwtsv1.DeleteJWTByIdRequest) (*jwtsv1.DeleteJWTByIdResponse, error) {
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

	err := DeleteOneByID_Service(ctx, auth_header[7:], input)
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
			logger.Error().Err(api_error).Msg("Error in DELETE /jwts/{id}")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
		}
	}

	return &jwtsv1.DeleteJWTByIdResponse{}, nil
}

func (s *JWTsServer) Cleanup(ctx context.Context, input *jwtsv1.CleanupRequest) (*jwtsv1.CleanupResponse, error) {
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

	err := Cleanup_Service(ctx, auth_header[7:])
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
			logger.Error().Err(api_error).Msg("Error in DELETE /jwts/cleanup")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Bad request, try again later"))
		}
	}

	return &jwtsv1.CleanupResponse{}, nil
}
