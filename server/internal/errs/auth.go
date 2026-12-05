package errs

import (
	"net/http"
)

type AuthError_ReasonEnum string

const (
	// token-specific
	AuthError_ReasonEnum_Header        AuthError_ReasonEnum = "Authorization header doesn't exist"
	AuthError_ReasonEnum_InvalidToken  AuthError_ReasonEnum = "Token is invalid"
	AuthError_ReasonEnum_InvalidClaims AuthError_ReasonEnum = "Token's claims are invalid."
	AuthError_ReasonEnum_EXPIRED       AuthError_ReasonEnum = "Token is expired"
	AuthError_ReasonEnum_USED          AuthError_ReasonEnum = "Refresh Token has already been used"
	AuthError_ReasonEnum_BANNED        AuthError_ReasonEnum = "Token has been banned"
	AuthError_ReasonEnum_IMMATURE      AuthError_ReasonEnum = "Token's claims are immature, not logical"
	AuthError_ReasonEnum_UNKNOWN       AuthError_ReasonEnum = "Unkown error, try logging in again."
	// user-specific
	AuthError_ReasonEnum_PERM        AuthError_ReasonEnum = "User doesn't have the required permission"
	AuthError_ReasonEnum_InvalidPass AuthError_ReasonEnum = "Passwords is incorrect"
)

type AuthError struct {
	APIError
	Reason AuthError_ReasonEnum
}

func (e *AuthError) Error() string {
	return string(e.Reason)
}

func (e *AuthError) Unwrap() error {
	return e.Err
}

func NewAuthError(AuthError_ReasonEnum AuthError_ReasonEnum, caused_in CausedIn, err error, message string) AuthError {
	new_err := AuthError{}
	new_err.Status = http.StatusUnauthorized
	new_err.Reason = AuthError_ReasonEnum
	new_err.CausedIn = caused_in
	new_err.Message = message

	return new_err
}
