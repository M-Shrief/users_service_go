package auth

import (
	"net/http"
	"users_service_go/server/database"
	"users_service_go/server/internal/errs"
	"users_service_go/server/internal/logger"
	"users_service_go/server/schemas"

	"github.com/google/uuid"
)

func CheckAdminPermissions(user_permissions []string, op OPEnum) bool {
	authorized_list := []string{
		CreatePermission(database.RoleEnum_Management, op),
		CreatePermission(database.RoleEnum_DBA, op),
		CreatePermission(database.RoleEnum_Analytics, op),
	}

	is_adminstrator := CheckIfPermitted(authorized_list, user_permissions, op)
	return is_adminstrator
}

func CheckItemOwnership(item_owner_id *uuid.UUID, claims schemas.Claims) bool {
	if item_owner_id == nil {
		return false
	}
	if item_owner_id.String() != claims.User.ID.String() {
		return false
	}
	return true
}

func VerifyingAdminUser(token string, op OPEnum, caused_in errs.CausedIn, token_type database.TokenTypeEnum) (*schemas.Claims, error) {
	claims, err := VerifyJWT(token, token_type)
	if err != nil {
		if err, ok := err.(*errs.AuthError); ok {
			err.CausedIn = caused_in
			return nil, err
		} else {
			api_error := &errs.APIError{Status: http.StatusInternalServerError, CausedIn: "service"}
			logger.Error().Err(api_error).Msg("internal error verifying adming user")
			return nil, api_error
		}
	}

	is_adminstrator := CheckAdminPermissions(*claims.Permissions, op)
	if is_adminstrator == false {
		err := &errs.AuthError{}
		err.CausedIn = caused_in
		err.Reason = errs.AuthError_ReasonEnum_PERM
		return nil, err
	}

	return claims, nil
}

func VerifyingNormalUser(token string, op OPEnum, caused_in errs.CausedIn, token_type database.TokenTypeEnum) (*schemas.Claims, error) {
	claims, err := VerifyJWT(token, token_type)
	if err != nil {
		if err, ok := err.(*errs.AuthError); ok {
			err.CausedIn = caused_in
			return nil, err
		} else {
			api_error := &errs.APIError{Status: http.StatusInternalServerError, CausedIn: "service"}
			logger.Error().Err(api_error).Msg("internal error verifying normal user")
			return nil, api_error
		}
	}

	authorized_list := []string{
		CreatePermission(database.RoleEnum_Normal, op),
	}
	is_authorized := CheckIfPermitted(authorized_list, *claims.Permissions, op)
	if is_authorized == false {
		err := &errs.AuthError{}
		err.CausedIn = caused_in
		err.Reason = errs.AuthError_ReasonEnum_PERM
		return nil, err
	}

	return claims, nil
}
