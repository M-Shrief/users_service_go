package jwts

import (
	jwtsv1 "users_service_go/gen/jwts/v1"
	"users_service_go/server/database"
	"users_service_go/server/schemas"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type OneJWT struct {
	schemas.JWT_Descriptive
	User schemas.User_Descriptive
}

type JWTsWithTotalCount struct {
	database.JWT
	TotalCount int64 `json:"total_count"`
}

func DistillDBModelsWithCount(models_with_count []JWTsWithTotalCount) ([]*jwtsv1.JWT, int64) {
	// Because we embed structs we can't assign values to fields directly without a lot of boilerplate.
	// So we define the variable and it's type, then assign each field alone.
	var jwts []*jwtsv1.JWT
	var total_count int64
	for i, model := range models_with_count {
		var jwt jwtsv1.JWT
		jwt.Jti = model.JTI.String()
		jwt.FamilyId = model.FamilyID.String()
		jwt.TokenType = string(model.TokenType)
		jwt.Used = model.Used
		jwt.IsBanned = model.IsBanned
		jwt.Exp = timestamppb.New(model.Exp)
		jwt.Iat = timestamppb.New(model.Iat)
		jwt.UserId = model.UserID.String()
		jwts = append(jwts, &jwt)
		if i == 0 {
			total_count = model.TotalCount
		}
	}
	return jwts, total_count
}
