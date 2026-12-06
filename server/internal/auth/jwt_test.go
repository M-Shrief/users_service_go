package auth_test

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
	"users_service_go/server/config"
	"users_service_go/server/database"
	"users_service_go/server/internal/auth"
	"users_service_go/server/internal/errs"
	"users_service_go/server/internal/utils"
	"users_service_go/server/schemas"

	"github.com/golang-jwt/jwt"
	"github.com/google/uuid"
)

// Custom function to make paths start from the project root
// so we can read .env file, and load config
func Init() {
	_, filename, _, _ := runtime.Caller(0)
	// Adjust the number of "../" to reach your project root
	dir := filepath.Join(filepath.Dir(filename), "..", "..", "..")
	if err := os.Chdir(dir); err != nil {
		panic(err)
	}
}

func TestAuthJWT(t *testing.T) {
	Init()
	config.LoadENV()
	// Creating & Verifiy JWT
	t.Run("Testing CreateJWT()", func(t *testing.T) {
		var user schemas.Claims_UserField
		user.ID = uuid.New()
		user.Username = "username1"
		user.Roles = []database.RoleEnum{database.RoleEnum_Normal, database.RoleEnum_DBA}
		jti := uuid.New()
		family_id := uuid.New()
		t.Run("Testing creating Access JWT", func(t *testing.T) {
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
			access_token, err := auth.CreateJWT(access_claims)
			if err != nil {
				t.Errorf("Couldn't create Access JWT")
			}

			parsed_token, err := jwt.Parse(access_token, func(t *jwt.Token) (interface{}, error) {
				if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
					return nil, fmt.Errorf("unexpected method: %s", t.Header["alg"])
				}
				return config.ACCESS_JWT_PUBLIC_KEY, nil
			})
			if err != nil {
				t.Errorf("Couldn't parse Access JWT")
			}
			claims, ok := parsed_token.Claims.(jwt.MapClaims)
			if !ok || !parsed_token.Valid {
				t.Errorf("Couldn't validate Access JWT")
			}
			typed_claims, errors := utils.JSONTrip[schemas.Claims](claims)
			if errors != nil {
				t.Errorf("couldn't use JSONTrip to assing claims into a typed struct")
			}
			diff_sec := typed_claims.Exp - utils.Now().Unix()
			if diff_sec < int64(auth.ACCESS_EXP_IN_MIN.Seconds()-(2*time.Second).Seconds()) {
				t.Errorf("Invalid Exp for access token")
			}
			if diff_sec > int64(auth.ACCESS_EXP_IN_MIN.Seconds()) {
				t.Errorf("Invalid Exp for access token")
			}
			// if typed_claims.Exp < utils.NowWithDelta(auth.ACCESS_EXP_IN_MIN-2*time.Minute).Unix() {
			// 	t.Errorf("Invalid Exp for access token, want: %v, got: %v", typed_claims.Exp, utils.NowWithDelta(auth.ACCESS_EXP_IN_MIN-2*time.Minute).Unix())
			// }
			// if typed_claims.Exp > utils.NowWithDelta(auth.ACCESS_EXP_IN_MIN).Unix() {
			// 	t.Errorf("Invalid Exp for access token")
			// }

			if typed_claims.User.ID.String() != access_claims.User.ID.String() {
				t.Errorf("Error in claims' user's id")
			}
			if typed_claims.User.Username != access_claims.User.Username {
				t.Errorf("Error in claims' user's name")
			}
			if reflect.DeepEqual(typed_claims.User.Roles, access_claims.User.Roles) == false {
				t.Errorf("Error in claims' user's roles")
			}
			if reflect.DeepEqual(*typed_claims.Permissions, auth.CreatePermissions(access_claims.User.Roles)) == false {
				t.Errorf("Error in claims' user's permissions")
			}
		})
		t.Run("Testing creating Refresh JWT", func(t *testing.T) {
			refresh_model := database.JWT{
				JTI:       jti,
				FamilyID:  family_id,
				TokenType: database.TokenTypeEnum_Refresh,
				IsBanned:  false,
				Used:      false,
				Exp:       utils.NowWithDelta(auth.REFRESH_EXP_IN_MIN),
				Iat:       utils.NowWithDelta(time.Minute * -1),

				UserID: user.ID,
			}
			refresh_claims := auth.NewClaims(user, refresh_model)
			refresh_token, err := auth.CreateJWT(refresh_claims)
			if err != nil {
				t.Errorf("Couldn't create Refresh JWT")
			}

			parsed_token, err := jwt.Parse(refresh_token, func(t *jwt.Token) (interface{}, error) {
				if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
					return nil, fmt.Errorf("unexpected method: %s", t.Header["alg"])
				}
				return config.REFRESH_JWT_PUBLIC_KEY, nil
			})
			if err != nil {
				t.Errorf("Couldn't parse Refresh JWT")
			}
			claims, ok := parsed_token.Claims.(jwt.MapClaims)
			if !ok || !parsed_token.Valid {
				t.Errorf("Couldn't validate Refresh JWT")
			}
			typed_claims, errors := utils.JSONTrip[schemas.Claims](claims)
			if errors != nil {
				t.Errorf("couldn't use JSONTrip to assing claims into a typed struct")
			}
			diff_sec := typed_claims.Exp - utils.Now().Unix()
			if diff_sec < int64(auth.REFRESH_EXP_IN_MIN.Seconds()-(2*time.Second).Seconds()) {
				t.Errorf("Invalid Exp for Refresh token")
			}
			if diff_sec > int64(auth.REFRESH_EXP_IN_MIN.Seconds()) {
				t.Errorf("Invalid Exp for Refresh token")
			}
			// if typed_claims.Exp < utils.NowWithDelta(auth.ACCESS_EXP_IN_MIN-2*time.Minute).Unix() {
			// 	t.Errorf("Invalid Exp for access token, want: %v, got: %v", typed_claims.Exp, utils.NowWithDelta(auth.ACCESS_EXP_IN_MIN-2*time.Minute).Unix())
			// }
			// if typed_claims.Exp > utils.NowWithDelta(auth.ACCESS_EXP_IN_MIN).Unix() {
			// 	t.Errorf("Invalid Exp for access token")
			// }

			if typed_claims.User != nil {
				t.Errorf("Error in refresh token claims, user is not nil.")
			}
			if typed_claims.Permissions != nil {
				t.Errorf("Error in refresh token claims, permissions is not nil.")
			}

		})

	})
	t.Run("Testing VerifyJWT()", func(t *testing.T) {
		var user schemas.Claims_UserField
		user.ID = uuid.New()
		user.Username = "username1"
		user.Roles = []database.RoleEnum{database.RoleEnum_Normal, database.RoleEnum_DBA}
		jti := uuid.New()
		family_id := uuid.New()
		t.Run("Validating Access JWT", func(t *testing.T) {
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
			// Base Attributes
			token_claims := make(jwt.MapClaims)
			token_claims["jti"] = access_claims.JTI
			token_claims["family_id"] = access_claims.FamilyID
			token_claims["token_type"] = access_claims.TokenType
			token_claims["user"] = access_claims.User
			token_claims["permissions"] = access_claims.Permissions
			token_claims["exp"] = access_claims.Exp
			token_claims["iat"] = access_claims.Iat
			// Then we verify correct tokens
			token, _ := jwt.NewWithClaims(jwt.SigningMethodRS256, token_claims).SignedString(config.ACCESS_JWT_PRIVATE_KEY)
			claims, err := auth.VerifyJWT(token, database.TokenTypeEnum_Access)
			if err != nil {
				t.Errorf("Couldn't verify correct JWT")
			}
			if claims.TokenType != database.TokenTypeEnum_Access {
				t.Errorf("Wrong attr in claims for token_type")
			}

			_, err = auth.VerifyJWT("token", database.TokenTypeEnum_Access)
			if err == nil {
				t.Errorf("Couldn't verify incorrect JWT")
			}
			auth_error, ok := err.(*errs.AuthError)
			if ok == false {
				t.Errorf("Didn't raise AuthError")
			}
			if auth_error.Reason != errs.AuthError_ReasonEnum_InvalidToken {
				t.Errorf("couldn't specify error.reason as Invalid")
			}

			access_model2 := database.JWT{
				JTI:       jti,
				FamilyID:  family_id,
				TokenType: database.TokenTypeEnum_Access,
				IsBanned:  false,
				Used:      false,
				Exp:       utils.NowWithDelta(time.Minute * -5),
				Iat:       utils.NowWithDelta(time.Minute * -15),
				UserID:    user.ID,
			}
			access_claims2 := auth.NewClaims(user, access_model2)
			// Base Attributes
			token_claims2 := make(jwt.MapClaims)
			token_claims2["jti"] = access_claims2.JTI
			token_claims2["family_id"] = access_claims2.FamilyID
			token_claims2["token_type"] = access_claims2.TokenType
			token_claims2["user"] = access_claims2.User
			token_claims2["permissions"] = access_claims2.Permissions
			token_claims2["exp"] = access_claims2.Exp
			token_claims2["iat"] = access_claims2.Iat
			token2, _ := jwt.NewWithClaims(jwt.SigningMethodRS256, token_claims2).SignedString(config.ACCESS_JWT_PRIVATE_KEY)

			claims, err = auth.VerifyJWT(token2, database.TokenTypeEnum_Access)
			if err == nil {
				t.Errorf("Couldn't verify incorrect JWT")
			}
			auth_error, ok = err.(*errs.AuthError)
			if ok == false {
				t.Errorf("Didn't raise AuthError")
			}
			if auth_error.Reason != errs.AuthError_ReasonEnum_EXPIRED {
				t.Errorf("couldn't specify error.reason as expired")
			}

			access_model3 := database.JWT{
				JTI:       jti,
				FamilyID:  family_id,
				TokenType: database.TokenTypeEnum_Access,
				IsBanned:  false,
				Used:      false,
				Exp:       utils.NowWithDelta(time.Minute * 15),
				Iat:       utils.NowWithDelta(time.Minute * 15),
				UserID:    user.ID,
			}
			access_claims3 := auth.NewClaims(user, access_model3)
			// Base Attributes
			token_claims3 := make(jwt.MapClaims)
			token_claims3["jti"] = access_claims3.JTI
			token_claims3["family_id"] = access_claims3.FamilyID
			token_claims3["token_type"] = access_claims3.TokenType
			token_claims3["user"] = access_claims3.User
			token_claims3["permissions"] = access_claims3.Permissions
			token_claims3["exp"] = access_claims3.Exp
			token_claims3["iat"] = access_claims3.Iat
			token3, _ := jwt.NewWithClaims(jwt.SigningMethodRS256, token_claims3).SignedString(config.ACCESS_JWT_PRIVATE_KEY)
			claims, err = auth.VerifyJWT(token3, database.TokenTypeEnum_Access)
			if err == nil {
				t.Errorf("Couldn't verify incorrect JWT")
			}
			auth_error, ok = err.(*errs.AuthError)
			if ok == false {
				t.Errorf("Didn't raise AuthError")
			}
			if auth_error.Reason != errs.AuthError_ReasonEnum_IMMATURE {
				t.Errorf("couldn't specify error.reason as immature")
			}

		})

		t.Run("Validating Refresh JWT", func(t *testing.T) {
			refresh_model := database.JWT{
				JTI:       jti,
				FamilyID:  family_id,
				TokenType: database.TokenTypeEnum_Refresh,
				IsBanned:  false,
				Used:      false,
				Exp:       utils.NowWithDelta(auth.REFRESH_EXP_IN_MIN),
				Iat:       utils.NowWithDelta(time.Minute * -1),

				UserID: user.ID,
			}
			refresh_claims := auth.NewClaims(user, refresh_model)
			// Base Attributes
			token_claims := make(jwt.MapClaims)
			token_claims["jti"] = refresh_claims.JTI
			token_claims["family_id"] = refresh_claims.FamilyID
			token_claims["token_type"] = refresh_claims.TokenType
			token_claims["exp"] = refresh_claims.Exp
			token_claims["iat"] = refresh_claims.Iat
			// Then we verify correct tokens
			token, _ := jwt.NewWithClaims(jwt.SigningMethodRS256, token_claims).SignedString(config.REFRESH_JWT_PRIVATE_KEY)
			claims, err := auth.VerifyJWT(token, database.TokenTypeEnum_Refresh)
			if err != nil {
				t.Errorf("Couldn't verify correct JWT")
			}
			if claims.TokenType != database.TokenTypeEnum_Refresh {
				t.Errorf("Wrong attr in claims for token_type")
			}

			_, err = auth.VerifyJWT("token", database.TokenTypeEnum_Refresh)
			if err == nil {
				t.Errorf("Couldn't verify incorrect JWT")
			}
			auth_error, ok := err.(*errs.AuthError)
			if ok == false {
				t.Errorf("Didn't raise AuthError")
			}
			if auth_error.Reason != errs.AuthError_ReasonEnum_InvalidToken {
				t.Errorf("couldn't specify error.reason as Invalid")
			}

			refresh_model2 := database.JWT{
				JTI:       jti,
				FamilyID:  family_id,
				TokenType: database.TokenTypeEnum_Refresh,
				IsBanned:  false,
				Used:      false,
				Exp:       utils.NowWithDelta(time.Minute * -5),
				Iat:       utils.NowWithDelta(time.Minute * -15),
				UserID:    user.ID,
			}
			refresh_claims2 := auth.NewClaims(user, refresh_model2)
			// Base Attributes
			token_claims2 := make(jwt.MapClaims)
			token_claims2["jti"] = refresh_claims2.JTI
			token_claims2["family_id"] = refresh_claims2.FamilyID
			token_claims2["token_type"] = refresh_claims2.TokenType
			token_claims2["exp"] = refresh_claims2.Exp
			token_claims2["iat"] = refresh_claims2.Iat
			token2, _ := jwt.NewWithClaims(jwt.SigningMethodRS256, token_claims2).SignedString(config.REFRESH_JWT_PRIVATE_KEY)

			claims, err = auth.VerifyJWT(token2, database.TokenTypeEnum_Refresh)
			if err == nil {
				t.Errorf("Couldn't verify incorrect JWT")
			}
			auth_error, ok = err.(*errs.AuthError)
			if ok == false {
				t.Errorf("Didn't raise AuthError")
			}
			if auth_error.Reason != errs.AuthError_ReasonEnum_EXPIRED {
				t.Errorf("couldn't specify error.reason as expired")
			}

			refresh_model3 := database.JWT{
				JTI:       jti,
				FamilyID:  family_id,
				TokenType: database.TokenTypeEnum_Refresh,
				IsBanned:  false,
				Used:      false,
				Exp:       utils.NowWithDelta(time.Minute * 15),
				Iat:       utils.NowWithDelta(time.Minute * 15),
				UserID:    user.ID,
			}
			refresh_claims3 := auth.NewClaims(user, refresh_model3)
			// Base Attributes
			token_claims3 := make(jwt.MapClaims)
			token_claims3["jti"] = refresh_claims3.JTI
			token_claims3["family_id"] = refresh_claims3.FamilyID
			token_claims3["token_type"] = refresh_claims3.TokenType
			token_claims3["exp"] = refresh_claims3.Exp
			token_claims3["iat"] = refresh_claims3.Iat
			token3, _ := jwt.NewWithClaims(jwt.SigningMethodRS256, token_claims3).SignedString(config.REFRESH_JWT_PRIVATE_KEY)
			claims, err = auth.VerifyJWT(token3, database.TokenTypeEnum_Refresh)
			if err == nil {
				t.Errorf("Couldn't verify incorrect JWT")
			}
			auth_error, ok = err.(*errs.AuthError)
			if ok == false {
				t.Errorf("Didn't raise AuthError")
			}
			if auth_error.Reason != errs.AuthError_ReasonEnum_IMMATURE {
				t.Errorf("couldn't specify error.reason as immature")
			}

		})
	})

	// Creating claims
	t.Run("Testing NewClaims()", func(t *testing.T) {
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
		if access_claims.JTI != access_model.JTI {
			t.Errorf("Want: %v, Got: %v", access_claims.JTI, access_model.JTI)
		}
		if access_claims.FamilyID != access_model.FamilyID {
			t.Errorf("Want: %v, Got: %v", access_claims.FamilyID, access_model.FamilyID)
		}
		if access_claims.TokenType != database.TokenTypeEnum_Access {
			t.Errorf("Want: %v, Got: %v", access_claims.TokenType, database.TokenTypeEnum_Access)
		}
		perms := auth.CreatePermissions(user.Roles)
		if reflect.DeepEqual(access_claims.Permissions, &perms) != true {
			t.Errorf("Want: %v, Got: %v", access_claims.Permissions, &perms)
		}
		if access_claims.Exp != access_model.Exp.Unix() {
			t.Errorf("Want: %v, Got: %v", access_claims.Exp, access_model.Exp.Unix())
		}
		if access_claims.Iat != access_model.Iat.Unix() {
			t.Errorf("Want: %v, Got: %v", access_claims.Iat, access_model.Iat.Unix())
		}

		if access_claims.User.ID != user.ID {
			t.Errorf("Want: %v, Got: %v", access_claims.User.ID, user.ID)
		}
		if access_claims.User.Username != user.Username {
			t.Errorf("Want: %v, Got: %v", access_claims.User.Username, user.Username)
		}
		if len(access_claims.User.Roles) != len(user.Roles) {
			t.Errorf("Want: %v, Got: %v", access_claims.JTI, access_model.JTI)
		}

		refresh_model := database.JWT{
			JTI:       jti,
			FamilyID:  family_id,
			TokenType: database.TokenTypeEnum_Refresh,
			IsBanned:  false,
			Used:      false,
			Exp:       utils.NowWithDelta(auth.REFRESH_EXP_IN_MIN),
			Iat:       utils.NowWithDelta(time.Minute * -1),

			UserID: user.ID,
		}
		refresh_claims := auth.NewClaims(user, refresh_model)
		if refresh_claims.JTI != refresh_model.JTI {
			t.Errorf("Want: %v, Got: %v", refresh_claims.JTI, refresh_claims.JTI)
		}
		if refresh_claims.FamilyID != refresh_model.FamilyID {
			t.Errorf("Want: %v, Got: %v", refresh_claims.FamilyID, refresh_claims.FamilyID)
		}
		if refresh_claims.TokenType != database.TokenTypeEnum_Refresh {
			t.Errorf("Want: %v, Got: %v", access_claims.TokenType, database.TokenTypeEnum_Refresh)
		}
		if refresh_claims.Permissions != nil {
			t.Errorf("Want: %v, Got: %v", access_claims.Permissions, nil)
		}
		if refresh_claims.User != nil {
			t.Errorf("Want: %v, Got: %v", access_claims.Permissions, nil)
		}

		if refresh_claims.Exp != refresh_model.Exp.Unix() {
			t.Errorf("Want: %v, Got: %v", access_claims.Exp, access_model.Exp.Unix())
		}
		if refresh_claims.Iat != refresh_model.Iat.Unix() {
			t.Errorf("Want: %v, Got: %v", access_claims.Iat, access_model.Iat.Unix())
		}
	})

	// Permision related
	t.Run("Testing CreatePermission()", func(t *testing.T) {
		want := "DBA:read"
		got := auth.CreatePermission(database.RoleEnum_DBA, auth.OPEnum_Read)
		if got != want {
			t.Errorf("failed to create the permission in the specified Convention")
		}

		want2 := "DBA:write"
		got2 := auth.CreatePermission(database.RoleEnum_DBA, auth.OPEnum_Write)
		if got2 != want2 {
			t.Errorf("failed to create the permission in the specified Convention")
		}
	})

	t.Run("Testing CreatePermissions()", func(t *testing.T) {
		roles1 := []database.RoleEnum{database.RoleEnum_Normal, database.RoleEnum_DBA}
		permissions1 := auth.CreatePermissions(roles1)

		perm1 := auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Read)
		perm2 := auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Write)
		perm3 := auth.CreatePermission(database.RoleEnum_DBA, auth.OPEnum_Read)
		perm4 := auth.CreatePermission(database.RoleEnum_DBA, auth.OPEnum_Write)
		perm5 := auth.CreatePermission(database.RoleEnum_Banned, auth.OPEnum_Write)

		does_exist := slices.Contains(permissions1, perm1)
		if does_exist != true {
			t.Errorf("Permissions should have: %v", perm1)
		}
		does_exist = slices.Contains(permissions1, perm2)
		if does_exist != true {
			t.Errorf("Permissions should have: %v", perm2)
		}
		does_exist = slices.Contains(permissions1, perm3)
		if does_exist != true {
			t.Errorf("Permissions should have: %v", perm3)
		}
		does_exist = slices.Contains(permissions1, perm4)
		if does_exist != true {
			t.Errorf("Permissions should have: %v", perm4)
		}
		does_exist = slices.Contains(permissions1, perm5)
		if does_exist != false {
			t.Errorf("Permissions shouldn't have: %v", perm5)
		}
	})

	t.Run("Testing CheckIfPermitted()", func(t *testing.T) {
		t.Run("Approved normal users", func(t *testing.T) {
			normal_user_permissions := []string{
				auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Read),
				auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Write),
			}
			authorize_normal_users := []string{
				auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Read),
			}
			is_authorized := auth.CheckIfPermitted(authorize_normal_users, normal_user_permissions, auth.OPEnum_Read)
			if is_authorized != true {
				t.Errorf("couldn't correctly approve normal user permissions")
			}
		})

		t.Run("Approved adminstrators", func(t *testing.T) {
			authorize_adminstrators := []string{
				auth.CreatePermission(database.RoleEnum_Management, auth.OPEnum_Read),
				auth.CreatePermission(database.RoleEnum_DBA, auth.OPEnum_Read),
				auth.CreatePermission(database.RoleEnum_Analytics, auth.OPEnum_Read),
			}

			admin_permissions1 := []string{
				auth.CreatePermission(database.RoleEnum_DBA, auth.OPEnum_Read),
				auth.CreatePermission(database.RoleEnum_DBA, auth.OPEnum_Write),
				auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Read),
				auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Write),
			}
			is_authorized := auth.CheckIfPermitted(authorize_adminstrators, admin_permissions1, auth.OPEnum_Read)
			if is_authorized != true {
				t.Errorf("couldn't correctly approve adminstrator permissions")
			}

			admin_permissions2 := []string{
				auth.CreatePermission(database.RoleEnum_Management, auth.OPEnum_Read),
				auth.CreatePermission(database.RoleEnum_Management, auth.OPEnum_Write),
				auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Read),
				auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Write),
			}
			is_authorized = auth.CheckIfPermitted(authorize_adminstrators, admin_permissions2, auth.OPEnum_Read)
			if is_authorized != true {
				t.Errorf("couldn't correctly approve adminstrator permissions")
			}
		})

		t.Run("Denied banned users", func(t *testing.T) {
			banned_user1 := []string{
				auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Read),
				auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Read),
				auth.CreatePermission(database.RoleEnum_Banned, auth.OPEnum_Read),
				auth.CreatePermission(database.RoleEnum_Banned, auth.OPEnum_Write),
			}
			authorize_normal_users := []string{
				auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Read),
			}
			is_authorized := auth.CheckIfPermitted(authorize_normal_users, banned_user1, auth.OPEnum_Read)
			if is_authorized != false {
				t.Errorf("couldn't correctly deny banned user")
			}

			banned_user2 := []string{
				auth.CreatePermission(database.RoleEnum_DBA, auth.OPEnum_Read),
				auth.CreatePermission(database.RoleEnum_DBA, auth.OPEnum_Read),
				auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Read),
				auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Read),
				auth.CreatePermission(database.RoleEnum_Banned, auth.OPEnum_Read),
				auth.CreatePermission(database.RoleEnum_Banned, auth.OPEnum_Write),
			}
			authorize_adminstrators := []string{
				auth.CreatePermission(database.RoleEnum_Management, auth.OPEnum_Read),
				auth.CreatePermission(database.RoleEnum_DBA, auth.OPEnum_Read),
				auth.CreatePermission(database.RoleEnum_Analytics, auth.OPEnum_Read),
			}
			is_authorized = auth.CheckIfPermitted(authorize_adminstrators, banned_user2, auth.OPEnum_Read)
			if is_authorized != false {
				t.Errorf("couldn't correctly deny banned user")
			}
		})
	})

	t.Run("Testing CheckIfBanned()", func(t *testing.T) {
		normal_user_permissions := []string{
			auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Read),
			auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Write),
		}
		is_authorized := auth.CheckIfBanned(normal_user_permissions, auth.OPEnum_Read)
		if is_authorized {
			t.Errorf("couldn't correctly approve normal user permissions")
		}
		admin_permissions := []string{
			auth.CreatePermission(database.RoleEnum_DBA, auth.OPEnum_Read),
			auth.CreatePermission(database.RoleEnum_DBA, auth.OPEnum_Write),
			auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Read),
			auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Write),
		}
		is_authorized = auth.CheckIfBanned(admin_permissions, auth.OPEnum_Write)
		if is_authorized {
			t.Errorf("couldn't correctly approve adminstrator permissions")
		}

		banned_user1 := []string{
			auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Read),
			auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Read),
			auth.CreatePermission(database.RoleEnum_Banned, auth.OPEnum_Read),
			auth.CreatePermission(database.RoleEnum_Banned, auth.OPEnum_Write),
		}
		is_authorized = auth.CheckIfBanned(banned_user1, auth.OPEnum_Read)
		if !is_authorized {
			t.Errorf("couldn't correctly deny banned user")
		}

		banned_user2 := []string{
			auth.CreatePermission(database.RoleEnum_DBA, auth.OPEnum_Read),
			auth.CreatePermission(database.RoleEnum_DBA, auth.OPEnum_Read),
			auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Read),
			auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Read),
			auth.CreatePermission(database.RoleEnum_Banned, auth.OPEnum_Read),
			auth.CreatePermission(database.RoleEnum_Banned, auth.OPEnum_Write),
		}
		is_authorized = auth.CheckIfBanned(banned_user2, auth.OPEnum_Write)
		if !is_authorized {
			t.Errorf("couldn't correctly deny banned user")
		}
	})

	t.Run("Testing CheckAdminPermissions()", func(t *testing.T) {
		admin_permissions1 := []string{
			auth.CreatePermission(database.RoleEnum_DBA, auth.OPEnum_Read),
			auth.CreatePermission(database.RoleEnum_DBA, auth.OPEnum_Write),
			auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Read),
			auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Write),
		}
		is_adminstrator := auth.CheckAdminPermissions(admin_permissions1, auth.OPEnum_Write)
		if is_adminstrator != true {
			t.Errorf("couldn't correctly approve adminstrator permissions")
		}

		admin_permissions2 := []string{
			auth.CreatePermission(database.RoleEnum_Management, auth.OPEnum_Read),
			auth.CreatePermission(database.RoleEnum_Management, auth.OPEnum_Write),
			auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Read),
			auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Write),
		}
		is_adminstrator = auth.CheckAdminPermissions(admin_permissions2, auth.OPEnum_Write)
		if is_adminstrator != true {
			t.Errorf("couldn't correctly approve adminstrator permissions")
		}

		admin_permissions3 := []string{
			auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Read),
			auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Write),
		}
		is_adminstrator = auth.CheckAdminPermissions(admin_permissions3, auth.OPEnum_Write)
		if is_adminstrator != false {
			t.Errorf("couldn't correctly deny non-adminstrator")
		}

		admin_permissions4 := []string{
			auth.CreatePermission(database.RoleEnum_Management, auth.OPEnum_Read),
			auth.CreatePermission(database.RoleEnum_Management, auth.OPEnum_Write),
			auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Read),
			auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Write),
			auth.CreatePermission(database.RoleEnum_Banned, auth.OPEnum_Read),
			auth.CreatePermission(database.RoleEnum_Banned, auth.OPEnum_Write),
		}
		is_adminstrator = auth.CheckAdminPermissions(admin_permissions4, auth.OPEnum_Write)
		if is_adminstrator != false {
			t.Errorf("couldn't correctly deny banned adminstrator")
		}

	})
}
