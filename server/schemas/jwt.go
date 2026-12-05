package schemas

import (
	"time"
	"users_service_go/server/database"

	"github.com/google/uuid"
)

type JTIField struct {
	JTI uuid.UUID `json:"jti"`
}
type FamilyIDField struct {
	FamilyID uuid.UUID `json:"family_id"`
}
type FamilyIDField_Optional struct {
	FamilyID *uuid.UUID `json:"family_id"`
}

type TokenTypeField struct {
	TokenType database.TokenTypeEnum `json:"token_type" enum:"access,refresh"`
}
type TokenTypeField_Optional struct {
	TokenType *database.TokenTypeEnum `json:"token_type" enum:"access,refresh"`
}

type UsedField struct {
	Used bool `json:"used"`
}
type UsedField_Optional struct {
	Used *bool `json:"used"`
}

type IsBannedField struct {
	IsBanned bool `json:"is_banned"`
}
type IsBannedField_Optional struct {
	IsBanned *bool `json:"is_banned"`
}

type ExpField struct {
	Exp time.Time `json:"exp"`
}
type ExpField_Optional struct {
	Exp *time.Time `json:"exp"`
}

type IatField struct {
	Iat time.Time `json:"iat"`
}
type IatField_Optional struct {
	Iat *time.Time `json:"iat"`
}

type JWT_Full struct {
	JWT_Descriptive
}

type JWT_Descriptive struct {
	JTIField
	FamilyIDField
	TokenTypeField
	UsedField
	IsBannedField
	ExpField
	IatField
	// Relations
	UserIDField
}

type JWT_Minimal struct {
	JTIField
	FamilyIDField
	TokenTypeField
	// Relations
	UserIDField
}

type Claims_UserField struct {
	IDField
	User_UsernameField
	User_RolesField
}

type Claims struct {
	JTIField
	FamilyIDField
	User *Claims_UserField
	TokenTypeField
	Permissions *[]string `json:"permissions"`
	// have to be Numeric
	Exp int64 `json:"exp"`
	Iat int64 `json:"iat"`
}
