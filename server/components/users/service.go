package users

import (
	"context"
	"net/http"
	usersv1 "users_service_go/gen/users/v1"
	"users_service_go/server/components/jwts"
	"users_service_go/server/database"
	"users_service_go/server/internal/auth"
	"users_service_go/server/internal/errs"
	"users_service_go/server/internal/logger"
	"users_service_go/server/internal/utils"
	"users_service_go/server/schemas"
)

func GetAll_Service(token string, input *usersv1.GetAllUsersRequest) (*usersv1.GetAllUsersResponse, error) {
	_, err := auth.VerifyingAdminUser(token, auth.OPEnum_Read, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return nil, err
	}

	result, err := GetAll_Repository(input)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return nil, api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in GET /users")
			return nil, api_error
		}
	}
	return result, nil
}

func GetCurrentUser_Service(ctx context.Context, token string, input *usersv1.GetCurrentUserRequest) (*usersv1.GetCurrentUserResponse, error) {
	claims, err := auth.VerifyingNormalUser(token, auth.OPEnum_Read, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return nil, err
	}

	result, err := GetOne_Repository(ctx, claims.User.ID.String())
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return nil, api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in GET /users/me")
			return nil, api_error
		}
	}

	return &usersv1.GetCurrentUserResponse{Id: result.ID.String(), Username: result.Username, Roles: utils.EnumSliceToStringSlice(result.Roles)}, nil
}

func GetOneById_Service(ctx context.Context, token string, input *usersv1.GetUserByIdRequest) (*usersv1.GetUserByIdResponse, error) {
	_, err := auth.VerifyingAdminUser(token, auth.OPEnum_Read, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return nil, err
	}

	result, err := GetOne_Repository(ctx, input.Id)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return nil, api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in GET /users/{id}")
			return nil, api_error
		}
	}
	return &usersv1.GetUserByIdResponse{Id: result.ID.String(), Username: result.Username, Roles: utils.EnumSliceToStringSlice(result.Roles)}, nil
}

func Signup_Service(ctx context.Context, input *usersv1.SignupRequest) (res_body *usersv1.SignupResponse, err error) {
	user, err := Signup_Repository(ctx, input)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return nil, api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in POST /users/signup")
			return nil, api_error
		}
	}

	var claims_userField schemas.Claims_UserField
	claims_userField.ID = user.ID
	claims_userField.Username = user.Username
	claims_userField.Roles = user.Roles
	access_token, refresh_token, err := jwts.NewTokens_Service(ctx, claims_userField, nil)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return nil, api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in POST /users/signup")
			return nil, api_error
		}
	}

	return &usersv1.SignupResponse{
		User:         &usersv1.User{Id: user.ID.String(), Username: user.Username, Roles: utils.EnumSliceToStringSlice(user.Roles)},
		AccessToken:  *access_token,
		RefreshToken: *refresh_token,
	}, nil
}

func Login_Service(ctx context.Context, input *usersv1.LoginRequest) (res_body *usersv1.LoginResponse, err error) {
	user, err := GetOneForLogin_Repository(ctx, input)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return nil, api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in POST /users/login")
			return nil, api_error
		}
	}

	err = auth.VerifyPassword(input.Password, user.Password)
	if err != nil {
		err := &errs.AuthError{}
		err.CausedIn = errs.CausedIn_Service
		err.Reason = errs.AuthError_ReasonEnum_InvalidPass
		return nil, err
	}

	var claims_userField schemas.Claims_UserField
	claims_userField.ID = user.ID
	claims_userField.Username = user.Username
	claims_userField.Roles = user.Roles
	access_token, refresh_token, err := jwts.NewTokens_Service(ctx, claims_userField, nil)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return nil, api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in POST /users/login")
			return nil, api_error
		}
	}

	return &usersv1.LoginResponse{
		User:         &usersv1.User{Id: user.ID.String(), Username: user.Username, Roles: utils.EnumSliceToStringSlice(user.Roles)},
		AccessToken:  *access_token,
		RefreshToken: *refresh_token,
	}, nil
}

func UpdateCurrentUser_Service(ctx context.Context, token string, input *usersv1.UpdateCurrentUserRequest) error {
	claims, err := auth.VerifyingNormalUser(token, auth.OPEnum_Write, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return err
	}

	err = UpdateCurrentUser_Repository(ctx, claims.User.ID.String(), input)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in PUT /users/me")
			return api_error
		}
	}
	return nil
}

func UpdateUserById_Service(ctx context.Context, token string, input *usersv1.UpdateUserByIdRequest) error {
	_, err := auth.VerifyingAdminUser(token, auth.OPEnum_Write, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return err
	}

	err = UpdateUserById_Repository(ctx, input)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in PUT /users/{id}")
			return api_error
		}
	}

	return nil
}

func BanUserById_Service(ctx context.Context, token string, input *usersv1.BanUserByIdRequest) error {
	_, err := auth.VerifyingAdminUser(token, auth.OPEnum_Write, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return err
	}

	err = BanUserByID_Repository(ctx, input.Id)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in PUT /users/{id}/ban")
			return api_error
		}
	}
	return nil
}

func DeleteCurrentUser_Service(ctx context.Context, token string, input *usersv1.DeleteCurrentUserRequest) error {
	claims, err := auth.VerifyingNormalUser(token, auth.OPEnum_Write, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return err
	}

	err = jwts.DeleteUserJWTs_Repository(ctx, claims.User.ID.String())
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in PUT /users/me")
			return api_error
		}
	}

	err = DeleteOne_Repository(ctx, claims.User.ID.String())
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in DELETE /users/me")
			return api_error
		}
	}
	return nil
}

func DeleteUserByID_Service(ctx context.Context, token string, input *usersv1.DeleteUserByIdRequest) error {
	_, err := auth.VerifyingAdminUser(token, auth.OPEnum_Write, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return err
	}

	err = jwts.DeleteUserJWTs_Repository(ctx, input.Id)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in PUT /users/{id}")
			return api_error
		}
	}

	err = DeleteOne_Repository(ctx, input.Id)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in DELETE /users/{id}")
			return api_error
		}
	}
	return nil
}
