package jwts

import (
	"context"
	"errors"
	"net/http"
	jwtsv1 "users_service_go/gen/jwts/v1"
	"users_service_go/server/cache"
	"users_service_go/server/database"
	"users_service_go/server/internal/auth"
	"users_service_go/server/internal/errs"
	"users_service_go/server/internal/logger"
	"users_service_go/server/internal/utils"
	"users_service_go/server/schemas"

	"github.com/google/uuid"
	"github.com/valkey-io/valkey-glide/go/v2/options"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const cache_prefix = "jwts"

func NewTokens_Repository(ctx context.Context, user schemas.Claims_UserField, family_id *uuid.UUID) (new_access_model *database.JWT, new_refresh_model *database.JWT, err error) {
	if family_id == nil {
		new_uuid := uuid.New()
		family_id = &new_uuid
	}
	access_model := database.JWT{
		FamilyID:  *family_id,
		IsBanned:  false,
		Used:      false,
		TokenType: database.TokenTypeEnum_Access,
		Exp:       utils.NowWithDelta(auth.ACCESS_EXP_IN_MIN),
		Iat:       utils.Now(),
		UserID:    user.ID,
	}
	refresh_model := database.JWT{
		FamilyID:  *family_id,
		IsBanned:  false,
		Used:      false,
		TokenType: database.TokenTypeEnum_Refresh,
		Exp:       utils.NowWithDelta(auth.REFRESH_EXP_IN_MIN),
		Iat:       utils.Now(),
		UserID:    user.ID,
	}

	new_users := []database.JWT{access_model, refresh_model}
	if family_id == nil {
		new_uuid, _ := uuid.NewUUID()
		family_id = &new_uuid
	}

	err = gorm.G[database.JWT](
		database.Conn,
		clause.Returning{
			Columns: []clause.Column{
				{Name: "jti"},
				{Name: "family_id"},
				{Name: "token_type"},
				{Name: "used"},
				{Name: "is_banned"},
				{Name: "exp"},
				{Name: "iat"},
				//
				{Name: "user_id"},
			},
		},
	).CreateInBatches(ctx, &new_users, 2)

	access_model = new_users[0]
	refresh_model = new_users[1]
	if err != nil {
		api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "repository", Err: err}
		logger.Error().Err(api_error).Msg("Error in creating new pairs of tokens")
		return nil, nil, api_error
	}

	cache_key := cache.FormatKeyByID(cache_prefix, access_model.JTI)
	err = cache.SetJSON(ctx, cache_key, access_model)
	if err != nil {
		logger.Error().Err(err).Msg("Error with Cache.SetJSON() in creating new pairs of tokens")
	}

	return &access_model, &refresh_model, nil
}

func GetAll_Repository(limit int, offset int, family_id *uuid.UUID, user_id *uuid.UUID) ([]*jwtsv1.JWT, int64, error) {
	var results []JWTsWithTotalCount
	var err error
	if family_id != nil {
		err = database.Conn.Table("jwts").
			Select("*, COUNT(*) OVER() as total_count").
			Limit(limit).
			Offset(offset).
			Where("family_id = ?", family_id).
			Find(&results).Error
	} else if user_id != nil {
		err = database.Conn.Table("jwts").
			Select("*, COUNT(*) OVER() as total_count").
			Limit(limit).
			Offset(offset).
			Where("user_id = ?", user_id).
			Find(&results).Error
	} else {
		err = database.Conn.Table("jwts").
			Select("*, COUNT(*) OVER() as total_count").
			Limit(limit).
			Offset(offset).
			Find(&results).Error
	}

	if err != nil {
		api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "repository", Err: err}
		logger.Error().Err(api_error).Msg("Error in GET /jwts")
		return nil, 0, api_error
	}

	jwts, total_count := DistillDBModelsWithCount(results)

	return jwts, total_count, nil
}

func GetOneByID_Repository(ctx context.Context, id uuid.UUID) (*OneJWT, error) {
	model, err := gorm.G[database.JWT](
		database.Conn,
		clause.Select{
			Columns: []clause.Column{
				{Name: "jti"},
				{Name: "family_id"},
				{Name: "is_banned"},
				{Name: "used"},
				{Name: "token_type"},
				{Name: "exp"},
				{Name: "iat"},

				{Name: "user_id"},
			},
		}).
		Preload("User", func(db gorm.PreloadBuilder) error {
			db.Select("id", "username", "roles")
			return nil
		}).
		Where("jti = ?", id).
		First(ctx)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		api_error := &errs.APIError{Status: http.StatusNotFound, CausedIn: "repository", Err: err}
		return nil, api_error
	}
	if err != nil {
		api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "repository", Err: err}
		logger.Error().Err(api_error).Msg("Error in GET /jwts/{id}")
		return nil, api_error
	}

	var jwt OneJWT
	jwt.JTI = model.JTI
	jwt.FamilyID = model.FamilyID
	jwt.UserID = model.UserID
	jwt.User.ID = model.User.ID
	jwt.User.Username = model.User.Username
	jwt.User.Roles = model.User.Roles
	jwt.Used = model.Used
	jwt.IsBanned = model.IsBanned
	jwt.TokenType = model.TokenType
	jwt.Exp = model.Exp
	jwt.Iat = model.Iat
	return &jwt, nil
}

func UpdateOneByID_Repository(ctx context.Context, input *jwtsv1.UpdateJWTByIdRequest) error {
	jwt_model, err := gorm.G[database.JWT](database.Conn).
		Where("jti = ?", input.Jti).
		First(ctx)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		api_error := &errs.APIError{Status: http.StatusNotFound, CausedIn: "repository", Err: err}
		return api_error
	}
	if err != nil {
		api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "repository", Err: err}
		logger.Error().Err(api_error).Msg("Error in PUT /jwts/{id}")
		return api_error
	}

	if input.FamilyId != nil {
		jwt_model.FamilyID, _ = uuid.Parse(*input.FamilyId)
	}
	if input.TokenType != nil {
		jwt_model.TokenType = database.TokenTypeEnum(*input.TokenType)
	}
	if input.Used != nil {
		jwt_model.Used = *input.Used
	}
	if input.IsBanned != nil {
		jwt_model.IsBanned = *input.IsBanned
	}
	if input.Exp != nil {
		jwt_model.Exp = input.Exp.AsTime()
	}
	if input.Iat != nil {
		jwt_model.Iat = input.Iat.AsTime()
	}
	if input.UserId != nil {
		jwt_model.UserID, err = uuid.Parse(*input.UserId)
	}

	err = database.Conn.Save(&jwt_model).Error
	if err != nil {
		api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "repository", Err: err}
		logger.Error().Err(api_error).Msg("Error in PUT /jwts/{id}")
		return api_error
	}

	cache_key := cache.FormatKeyByID(cache_prefix, uuid.MustParse(input.Jti))
	err = cache.DelKey(ctx, cache_key)
	if err != nil {
		logger.Error().Err(err).Msg("Error with Cache.DelKey() in PUT /jwts/{id}")
	}

	return nil

}

func BanJWTsWithFilters_Repository(ctx context.Context, family_id *uuid.UUID, user_id *uuid.UUID) error {
	var err error
	var jwts []database.JWT

	if family_id != nil {
		err = database.Conn.Table("jwts").
			Select("*, COUNT(*) OVER() as total_count").
			Where("family_id = ?", family_id).
			Find(&jwts).Error
	} else if user_id != nil {
		err = database.Conn.Table("jwts").
			Select("*, COUNT(*) OVER() as total_count").
			Where("user_id = ?", user_id).
			Find(&jwts).Error
	} else {
		api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "repository", Err: err, Message: "No filters were provided"}
		return api_error
	}

	if family_id != nil {
		_, err = gorm.G[database.JWT](database.Conn).
			Where("family_id", family_id).
			Update(ctx, "is_banned", true)

	} else if user_id != nil {
		_, err = gorm.G[database.JWT](database.Conn).
			Where("user_id", user_id).
			Update(ctx, "is_banned", true)

	} else {
		api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "repository", Err: err, Message: "No filters were provided"}
		return api_error
	}

	if err != nil {
		api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "repository", Err: err}
		logger.Error().Err(api_error).Msg("Error in banning JWTs with filters")
		return api_error
	}

	cache_keys := []string{}
	for _, jwt := range jwts {
		cache_key := cache.FormatKeyByID(cache_prefix, jwt.JTI)
		cache_keys = append(cache_keys, cache_key)
	}
	_ = cache.DelKeys(ctx, cache_keys)

	return nil

}

func DeleteOne_Repository(ctx context.Context, id string) error {
	_, err := gorm.G[database.JWT](database.Conn).
		Where("jti = ?", id).
		Delete(ctx)

	if err != nil {
		api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "repository", Err: err}
		logger.Error().Err(api_error).Msg("Error in DELETE /jwts/{id}")
		return api_error
	}

	return nil
}

func DeleteUserJWTs_Repository(ctx context.Context, user_id string) error {
	var err error
	var jwts []database.JWT

	err = database.Conn.Table("jwts").
		Select("*, COUNT(*) OVER() as total_count").
		Where("user_id = ?", user_id).
		Find(&jwts).Error

	if err != nil {
		api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "repository", Err: err}
		logger.Error().Err(api_error).Msg("Error in deleting user's jwts")
		return api_error
	}

	cache_keys := []string{}
	for _, jwt := range jwts {
		cache_key := cache.FormatKeyByID(cache_prefix, jwt.JTI)
		cache_keys = append(cache_keys, cache_key)
	}
	_ = cache.DelKeys(ctx, cache_keys)

	_, err = gorm.G[database.JWT](database.Conn).
		Where("user_id = ?", user_id).
		Delete(ctx)

	if err != nil {
		api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "repository", Err: err}
		logger.Error().Err(api_error).Msg("Error in deleting user's jwts")
		return api_error
	}

	return nil
}

func Cleanup_Repository(ctx context.Context) error {
	_, err := gorm.G[database.JWT](database.Conn).
		Where("token_type = ?", database.TokenTypeEnum_Access).
		Where("exp < ?", utils.NowWithDelta(-auth.ACCESS_EXP_IN_MIN)).
		Delete(ctx)
	if err != nil {
		api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "repository", Err: err}
		logger.Error().Err(api_error).Msg("Error in DELETE /jwts/cleanup")
		return api_error
	}

	_, err = gorm.G[database.JWT](database.Conn).
		Where("token_type = ?", database.TokenTypeEnum_Refresh).
		Where("exp < ?", utils.NowWithDelta(-auth.REFRESH_EXP_IN_MIN)).
		Delete(ctx)
	if err != nil {
		api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "repository", Err: err}
		logger.Error().Err(api_error).Msg("Error in DELETE /jwts/cleanup")
		return api_error
	}

	_, err = cache.Client.FlushAllWithOptions(ctx, options.ASYNC)
	if err != nil {
		api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "repository", Err: err}
		logger.Error().Err(api_error).Msg("Error in DELETE /jwts/cleanup")
		return api_error
	}

	return nil
}
