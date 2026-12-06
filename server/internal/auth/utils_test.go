package auth_test

import (
	"reflect"
	"testing"
	"time"
	"users_service_go/server/config"
	"users_service_go/server/database"
	"users_service_go/server/internal/auth"
	"users_service_go/server/internal/errs"
	"users_service_go/server/internal/utils"
	"users_service_go/server/schemas"

	"github.com/google/uuid"
)

func TestAuthUtils(t *testing.T) {
	Init()
	config.LoadENV()
	t.Run("Testing VerifyingAdminUser()", func(t *testing.T) {
		var user schemas.Claims_UserField
		user.ID = uuid.New()
		user.Username = "username1"
		user.Roles = []database.RoleEnum{database.RoleEnum_Normal, database.RoleEnum_DBA}
		jti := uuid.New()
		family_id := uuid.New()

		access_model := database.JWT{
			JTI:       jti,
			FamilyID:  family_id,
			TokenType: database.TokenTypeEnum_Access,
			IsBanned:  false,
			Used:      false,
			Exp:       utils.NowWithDelta(auth.ACCESS_EXP_IN_MIN),
			Iat:       utils.NowWithDelta(time.Minute * -1),

			UserID: user.ID,
		}
		access_claims := auth.NewClaims(user, access_model)
		access_token, _ := auth.CreateJWT(access_claims)

		claims, err := auth.VerifyingAdminUser(access_token, auth.OPEnum_Read, "service", database.TokenTypeEnum_Access)
		if err != nil {
			t.Errorf("couldn't verify correct admin-like user")
		}
		diff_sec := claims.Exp - utils.Now().Unix()
		if diff_sec < int64(auth.ACCESS_EXP_IN_MIN.Seconds()-(2*time.Second).Seconds()) {
			t.Errorf("Invalid Exp for access token")
		}
		if diff_sec > int64(auth.ACCESS_EXP_IN_MIN.Seconds()) {
			t.Errorf("Invalid Exp for access token")
		}
		// if claims.Exp < utils.NowWithDelta(auth.ACCESS_EXP_IN_MIN-2*time.Minute).Unix() {
		// 	t.Errorf("Invalid Exp for access token, want: %v, got: %v", claims.Exp, utils.NowWithDelta(auth.ACCESS_EXP_IN_MIN-2*time.Minute).Unix())
		// }
		// if claims.Exp > utils.NowWithDelta(auth.ACCESS_EXP_IN_MIN).Unix() {
		// 	t.Errorf("Invalid Exp for access token")
		// }

		if claims.User.ID.String() != access_claims.User.ID.String() {
			t.Errorf("Error in claims' user's id")
		}
		if claims.User.Username != access_claims.User.Username {
			t.Errorf("Error in claims' user's name")
		}
		if reflect.DeepEqual(claims.User.Roles, access_claims.User.Roles) == false {
			t.Errorf("Error in claims' user's roles")
		}
		if reflect.DeepEqual(*claims.Permissions, auth.CreatePermissions(access_claims.User.Roles)) == false {
			t.Errorf("Error in claims' user's permissions")
		}

		access_model2 := database.JWT{
			JTI:       jti,
			FamilyID:  family_id,
			TokenType: database.TokenTypeEnum_Access,
			IsBanned:  false,
			Used:      false,
			Exp:       utils.NowWithDelta(time.Minute * -1),
			Iat:       utils.NowWithDelta(time.Minute * -15),

			UserID: user.ID,
		}
		access_claims2 := auth.NewClaims(user, access_model2)
		access_token2, _ := auth.CreateJWT(access_claims2)
		_, err = auth.VerifyingNormalUser(access_token2, auth.OPEnum_Read, errs.CausedIn_Service, database.TokenTypeEnum_Access)
		if err == nil {
			t.Errorf("couldn't verify incorrect admin-like user")
		}
		auth_error, ok := err.(*errs.AuthError)
		if ok == false {
			t.Errorf("Didn't raise AuthError")
		}
		if auth_error.Reason != errs.AuthError_ReasonEnum_EXPIRED {
			t.Errorf("couldn't specify error.reason as Invalid")
		}
		if auth_error.CausedIn != errs.CausedIn_Service {
			t.Errorf("couldn't specify error.caused_in as service")
		}

		var user2 schemas.Claims_UserField
		user2.ID = uuid.New()
		user2.Username = "username1"
		user2.Roles = []database.RoleEnum{database.RoleEnum_Normal}

		access_model3 := database.JWT{
			JTI:       jti,
			FamilyID:  family_id,
			TokenType: database.TokenTypeEnum_Access,
			IsBanned:  false,
			Used:      false,
			Exp:       utils.NowWithDelta(time.Minute * 15),
			Iat:       utils.NowWithDelta(time.Minute * -1),

			UserID: user.ID,
		}
		access_claims3 := auth.NewClaims(user2, access_model3)
		access_token3, _ := auth.CreateJWT(access_claims3)
		_, err = auth.VerifyingAdminUser(access_token3, auth.OPEnum_Write, "service", database.TokenTypeEnum_Access)
		if err == nil {
			t.Errorf("couldn't verify incorrect admin-like user")
		}
		auth_error, ok = err.(*errs.AuthError)
		if ok == false {
			t.Errorf("Didn't raise AuthError")
		}
		if auth_error.Reason != errs.AuthError_ReasonEnum_PERM {
			t.Errorf("couldn't specify error.reason as Permission-related")
		}

		var user3 schemas.Claims_UserField
		user3.ID = uuid.New()
		user3.Username = "username1"
		user3.Roles = []database.RoleEnum{database.RoleEnum_Normal, database.RoleEnum_DBA, database.RoleEnum_Banned}

		access_model4 := database.JWT{
			JTI:       jti,
			FamilyID:  family_id,
			TokenType: database.TokenTypeEnum_Access,
			IsBanned:  false,
			Used:      false,
			Exp:       utils.NowWithDelta(time.Minute * 15),
			Iat:       utils.NowWithDelta(time.Minute * -1),

			UserID: user.ID,
		}
		access_claims4 := auth.NewClaims(user3, access_model4)
		access_token4, _ := auth.CreateJWT(access_claims4)
		_, err = auth.VerifyingAdminUser(access_token4, auth.OPEnum_Write, "service", database.TokenTypeEnum_Access)
		if err == nil {
			t.Errorf("couldn't verify incorrect admin-like user")
		}
		auth_error, ok = err.(*errs.AuthError)
		if ok == false {
			t.Errorf("Didn't raise AuthError")
		}
		if auth_error.Reason != errs.AuthError_ReasonEnum_PERM {
			t.Errorf("couldn't specify error.reason as Permission-related")
		}

	})

	t.Run("Testing VerifyingNormalUser()", func(t *testing.T) {
		var user schemas.Claims_UserField
		user.ID = uuid.New()
		user.Username = "username1"
		user.Roles = []database.RoleEnum{database.RoleEnum_Normal}
		jti := uuid.New()
		family_id := uuid.New()

		access_model := database.JWT{
			JTI:       jti,
			FamilyID:  family_id,
			TokenType: database.TokenTypeEnum_Access,
			IsBanned:  false,
			Used:      false,
			Exp:       utils.NowWithDelta(auth.ACCESS_EXP_IN_MIN),
			Iat:       utils.NowWithDelta(time.Minute * -1),

			UserID: user.ID,
		}
		access_claims := auth.NewClaims(user, access_model)
		access_token, _ := auth.CreateJWT(access_claims)

		claims, err := auth.VerifyingNormalUser(access_token, auth.OPEnum_Read, "service", database.TokenTypeEnum_Access)
		if err != nil {
			t.Errorf("couldn't verify correct normal user")
		}
		diff_sec := claims.Exp - utils.Now().Unix()
		if diff_sec < int64(auth.ACCESS_EXP_IN_MIN.Seconds()-(2*time.Second).Seconds()) {
			t.Errorf("Invalid Exp for access token")
		}
		if diff_sec > int64(auth.ACCESS_EXP_IN_MIN.Seconds()) {
			t.Errorf("Invalid Exp for access token")
		}
		// if claims.Exp < utils.NowWithDelta(auth.ACCESS_EXP_IN_MIN-2*time.Minute).Unix() {
		// 	t.Errorf("Invalid Exp for access token, want: %v, got: %v", claims.Exp, utils.NowWithDelta(auth.ACCESS_EXP_IN_MIN-2*time.Minute).Unix())
		// }
		// if claims.Exp > utils.NowWithDelta(auth.ACCESS_EXP_IN_MIN).Unix() {
		// 	t.Errorf("Invalid Exp for access token")
		// }

		if claims.User.ID.String() != access_claims.User.ID.String() {
			t.Errorf("Error in claims' user's id")
		}
		if claims.User.Username != access_claims.User.Username {
			t.Errorf("Error in claims' user's name")
		}
		if reflect.DeepEqual(claims.User.Roles, access_claims.User.Roles) == false {
			t.Errorf("Error in claims' user's roles")
		}
		if reflect.DeepEqual(*claims.Permissions, auth.CreatePermissions(access_claims.User.Roles)) == false {
			t.Errorf("Error in claims' user's permissions")
		}

		access_model2 := database.JWT{
			JTI:       jti,
			FamilyID:  family_id,
			TokenType: database.TokenTypeEnum_Access,
			IsBanned:  false,
			Used:      false,
			Exp:       utils.NowWithDelta(time.Minute * -1),
			Iat:       utils.NowWithDelta(time.Minute * -15),

			UserID: user.ID,
		}
		access_claims2 := auth.NewClaims(user, access_model2)
		access_token2, _ := auth.CreateJWT(access_claims2)
		_, err = auth.VerifyingNormalUser(access_token2, auth.OPEnum_Read, errs.CausedIn_Service, database.TokenTypeEnum_Access)
		if err == nil {
			t.Errorf("couldn't verify incorrect normal user")
		}
		auth_error, ok := err.(*errs.AuthError)
		if ok == false {
			t.Errorf("Didn't raise AuthError")
		}
		if auth_error.Reason != errs.AuthError_ReasonEnum_EXPIRED {
			t.Errorf("couldn't specify error.reason as Invalid")
		}
		if auth_error.CausedIn != errs.CausedIn_Service {
			t.Errorf("couldn't specify error.caused_in as service")
		}

		var user2 schemas.Claims_UserField
		user2.ID = uuid.New()
		user2.Username = "username1"
		user2.Roles = []database.RoleEnum{database.RoleEnum_Normal, database.RoleEnum_Banned}

		access_model3 := database.JWT{
			JTI:       jti,
			FamilyID:  family_id,
			TokenType: database.TokenTypeEnum_Access,
			IsBanned:  false,
			Used:      false,
			Exp:       utils.NowWithDelta(time.Minute * 15),
			Iat:       utils.NowWithDelta(time.Minute * -1),

			UserID: user.ID,
		}
		access_claims3 := auth.NewClaims(user2, access_model3)
		access_token3, _ := auth.CreateJWT(access_claims3)
		_, err = auth.VerifyingNormalUser(access_token3, auth.OPEnum_Write, "service", database.TokenTypeEnum_Access)
		if err == nil {
			t.Errorf("couldn't verify incorrect normal user")
		}
		auth_error, ok = err.(*errs.AuthError)
		if ok == false {
			t.Errorf("Didn't raise AuthError")
		}
		if auth_error.Reason != errs.AuthError_ReasonEnum_PERM {
			t.Errorf("couldn't specify error.reason as Permission-related")
		}

	})

}
