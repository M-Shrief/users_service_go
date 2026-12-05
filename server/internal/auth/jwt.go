package auth

import (
	"fmt"
	"slices"
	"time"
	"users_service_go/server/config"
	"users_service_go/server/database"
	"users_service_go/server/internal/errs"
	"users_service_go/server/internal/utils"
	"users_service_go/server/schemas"

	"github.com/golang-jwt/jwt"
)

func CreateJWT(claims schemas.Claims) (string, error) {
	var token string
	var err error

	token_claims := make(jwt.MapClaims)
	if claims.TokenType == database.TokenTypeEnum_Access {
		token_claims["jti"] = claims.JTI
		token_claims["family_id"] = claims.FamilyID
		token_claims["token_type"] = claims.TokenType
		token_claims["user"] = claims.User
		token_claims["permissions"] = claims.Permissions
		token_claims["exp"] = claims.Exp
		token_claims["iat"] = claims.Iat

		token, err = jwt.NewWithClaims(jwt.SigningMethodRS256, token_claims).SignedString(config.ACCESS_JWT_PRIVATE_KEY)
	} else {
		token_claims["jti"] = claims.JTI
		token_claims["family_id"] = claims.FamilyID
		token_claims["token_type"] = claims.TokenType
		token_claims["exp"] = claims.Exp
		token_claims["iat"] = claims.Iat

		token, err = jwt.NewWithClaims(jwt.SigningMethodRS256, token_claims).SignedString(config.REFRESH_JWT_PRIVATE_KEY)
	}

	if err != nil {
		return "", fmt.Errorf("create token error: %w", err)
	}

	return token, nil
}

func VerifyJWT(token string, token_type database.TokenTypeEnum) (*schemas.Claims, error) {
	var parsed_token *jwt.Token
	var err error
	if token_type == database.TokenTypeEnum_Access {
		parsed_token, err = jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
				return nil, fmt.Errorf("unexpected method: %s", t.Header["alg"])
			}
			return config.ACCESS_JWT_PUBLIC_KEY, nil
		})
	} else {
		parsed_token, err = jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
				return nil, fmt.Errorf("unexpected method: %s", t.Header["alg"])
			}
			return config.REFRESH_JWT_PUBLIC_KEY, nil
		})
	}

	if err != nil {
		return nil, &errs.AuthError{Reason: errs.AuthError_ReasonEnum_InvalidToken}
	}

	cmp := utils.Now().Unix()
	claims, ok := parsed_token.Claims.(jwt.MapClaims)
	if !ok || !parsed_token.Valid {
		return nil, &errs.AuthError{Reason: errs.AuthError_ReasonEnum_InvalidToken}
	} else if claims.VerifyExpiresAt(cmp, true) == false {
		return nil, &errs.AuthError{Reason: errs.AuthError_ReasonEnum_EXPIRED}
	} else if claims.VerifyIssuedAt(cmp, true) == false {
		return nil, &errs.AuthError{Reason: errs.AuthError_ReasonEnum_IMMATURE}
	}

	validated_claims, errors := utils.JSONTrip[schemas.Claims](claims)
	if errors != nil {
		return nil, &errs.AuthError{Reason: errs.AuthError_ReasonEnum_IMMATURE}
	}

	return validated_claims, nil
}

// Access & Refresh tokens exp field in minutes
const (
	ACCESS_EXP_IN_MIN  = 15 * time.Minute
	REFRESH_EXP_IN_MIN = 60 * 24 * 7 * time.Minute
)

func NewClaims(user schemas.Claims_UserField, model database.JWT) schemas.Claims {
	permissions := CreatePermissions(user.Roles)
	var claims schemas.Claims
	if model.TokenType == database.TokenTypeEnum_Access {
		claims.JTI = model.JTI
		claims.FamilyID = model.FamilyID
		claims.TokenType = model.TokenType
		claims.User = &schemas.Claims_UserField{}
		claims.User.ID = user.ID
		claims.User.Username = user.Username
		claims.User.Roles = user.Roles
		claims.Permissions = &permissions
		claims.Exp = model.Exp.Unix()
		claims.Iat = model.Iat.Unix()
	} else {
		claims.JTI = model.JTI
		claims.FamilyID = model.FamilyID
		claims.TokenType = model.TokenType
		claims.User = nil
		claims.Permissions = nil
		claims.Exp = model.Exp.Unix()
		claims.Iat = model.Iat.Unix()
	}
	return claims
}

type OPEnum string

const (
	OPEnum_Write OPEnum = "write"
	OPEnum_Read  OPEnum = "read"
)

func CreatePermissions(roles []database.RoleEnum) []string {
	var permissions []string

	for _, role := range roles {
		permissions = append(permissions, CreatePermission(role, OPEnum_Read))
		permissions = append(permissions, CreatePermission(role, OPEnum_Write))
	}

	return permissions
}
func CreatePermission(role database.RoleEnum, op OPEnum) string {
	return string(role) + ":" + string(op)
}

func CheckIfPermitted(authorized_list, user_permissions []string, op OPEnum) bool {
	isAuthorized := false
	isBanned := false

	for _, perm := range user_permissions {
		if op == OPEnum_Write && perm == CreatePermission(database.RoleEnum_Banned, OPEnum_Write) {
			isBanned = true
			break
		} else if op == OPEnum_Read && perm == CreatePermission(database.RoleEnum_Banned, OPEnum_Read) {
			isBanned = true
			break
		}

		it_contains_perm := slices.Contains(authorized_list, perm)
		if it_contains_perm {
			isAuthorized = true
		}
	}

	if isBanned {
		isAuthorized = false
	}

	return isAuthorized
}

func CheckIfBanned(user_permissions []string, op OPEnum) bool {
	is_banned := false

	for _, perm := range user_permissions {
		if op == OPEnum_Write && perm == CreatePermission(database.RoleEnum_Banned, OPEnum_Write) {
			is_banned = true
			break
		}
		if op == OPEnum_Read && perm == CreatePermission(database.RoleEnum_Banned, OPEnum_Read) {
			is_banned = true
			break
		}
	}

	return is_banned
}
