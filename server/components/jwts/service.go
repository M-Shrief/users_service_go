package jwts

import (
	"context"
	"net/http"
	jwtsv1 "users_service_go/gen/jwts/v1"
	"users_service_go/server/database"
	"users_service_go/server/internal/auth"
	"users_service_go/server/internal/errs"
	"users_service_go/server/internal/logger"
	"users_service_go/server/schemas"

	"github.com/google/uuid"
)

func NewTokens_Service(ctx context.Context, user schemas.Claims_UserField, family_id *uuid.UUID) (new_access_token *string, new_refresh_token *string, err error) {
	access_model, refresh_model, err := NewTokens_Repository(ctx, user, family_id)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return nil, nil, api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in Creating new Tokens")
			return nil, nil, api_error
		}

	}

	access_claims := auth.NewClaims(user, *access_model)
	access_token, err := auth.CreateJWT(access_claims)
	if err != nil {
		api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
		logger.Error().Err(api_error).Msg("Error in Creating new Tokens")
		return nil, nil, api_error
	}
	refresh_claims := auth.NewClaims(user, *refresh_model)
	refresh_token, err := auth.CreateJWT(refresh_claims)
	if err != nil {
		api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
		logger.Error().Err(api_error).Msg("Error in Creating new Tokens")
		return nil, nil, api_error
	}

	return &access_token, &refresh_token, nil
}

func Refresh_Service(ctx context.Context, token string) (new_access_token *string, new_refresh_token *string, err error) {
	claims, err := auth.VerifyJWT(token, database.TokenTypeEnum_Refresh)
	if err != nil {
		return nil, nil, err
	}

	token_model, err := GetOneByID_Repository(ctx, claims.JTI)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return nil, nil, api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in getting token by id")
			return nil, nil, api_error
		}
	}
	if token_model.IsBanned {
		err := &errs.AuthError{}
		err.CausedIn = errs.CausedIn_Service
		err.Reason = errs.AuthError_ReasonEnum_BANNED
		return nil, nil, err
	} else if token_model.Used {
		err = BanJWTsWithFilters_Repository(ctx, &token_model.FamilyID, nil)
		if err != nil {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			return nil, nil, api_error
		}

		err := &errs.AuthError{}
		err.CausedIn = errs.CausedIn_Service
		err.Reason = errs.AuthError_ReasonEnum_USED
		return nil, nil, err

	} else {
		var claims_user_field schemas.Claims_UserField
		claims_user_field.ID = token_model.User.ID
		claims_user_field.Username = token_model.User.Username
		claims_user_field.Roles = token_model.User.Roles
		access_token, refresh_token, err := NewTokens_Service(ctx, claims_user_field, &token_model.FamilyID)
		if err != nil {
			return nil, nil, err

		}

		update_input := &jwtsv1.UpdateJWTByIdRequest{}
		used := true
		update_input.Used = &used
		update_input.Jti = claims.JTI.String()
		err = UpdateOneByID_Repository(ctx, update_input)
		if err != nil {
			api_error := &errs.APIError{Status: http.StatusInternalServerError, CausedIn: "service", Err: err}
			return nil, nil, api_error
		}

		return access_token, refresh_token, nil

	}
}

func GetAll_Service(token string, limit int, offset int, family_id *uuid.UUID, user_id *uuid.UUID) ([]*jwtsv1.JWT, int64, error) {
	_, err := auth.VerifyingAdminUser(token, auth.OPEnum_Read, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return nil, 0, err
	}

	data, total_count, err := GetAll_Repository(limit, offset, family_id, user_id)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return nil, 0, api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in GET /jwts")
			return nil, 0, api_error
		}
	}
	return data, total_count, nil
}

func GetOneByID_Service(ctx context.Context, token string, input *jwtsv1.GetJWTByIdRequest) (*OneJWT, error) {
	_, err := auth.VerifyingAdminUser(token, auth.OPEnum_Read, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return nil, err
	}

	id, err := uuid.Parse(input.Jti)
	result, err := GetOneByID_Repository(ctx, id)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return nil, api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in GET /jwts/{id}")
			return nil, api_error
		}
	}
	return result, nil
}

func UpdateOneByID_Service(ctx context.Context, token string, input *jwtsv1.UpdateJWTByIdRequest) error {
	_, err := auth.VerifyingAdminUser(token, auth.OPEnum_Write, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return err
	}

	err = UpdateOneByID_Repository(ctx, input)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in PUT /jwts/{id}")
			return api_error
		}
	}
	return nil
}

func BanJWTsWithFilters_Service(ctx context.Context, token string, family_id *uuid.UUID, user_id *uuid.UUID) error {
	_, err := auth.VerifyingAdminUser(token, auth.OPEnum_Write, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return err
	}

	err = BanJWTsWithFilters_Repository(ctx, family_id, user_id)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in banning JWTs with filters")
			return api_error
		}
	}
	return nil
}

func DeleteOneByID_Service(ctx context.Context, token string, input *jwtsv1.DeleteJWTByIdRequest) error {
	_, err := auth.VerifyingAdminUser(token, auth.OPEnum_Write, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return err
	}

	err = DeleteOne_Repository(ctx, input.Jti)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in DELETE /jwts/{id}")
			return api_error
		}
	}
	return nil
}

func Cleanup_Service(ctx context.Context, token string) error {
	_, err := auth.VerifyingAdminUser(token, auth.OPEnum_Write, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return err
	}

	err = Cleanup_Repository(ctx)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in DELETE /jwts/cleanup")
			return api_error
		}
	}
	return nil
}
