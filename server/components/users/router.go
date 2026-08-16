package users

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"
	usersv1 "users_service_go/gen/users/v1"
	"users_service_go/server/database"
	"users_service_go/server/internal/auth"
	"users_service_go/server/internal/logger"
	"users_service_go/server/internal/utils"

	"connectrpc.com/connect"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserServer struct{}

func (s *UserServer) Signup(ctx context.Context, req *usersv1.SignupRequest) (*usersv1.SignupResponse, error) {
	new_hashed_password, err := auth.HashPassword(req.Password)
	if err != nil {
		logger.Error().Err(err).Msg("Error hashing passsord in in Users' Signup")
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Couldn't process the password"))
	}

	roles := utils.EnsureSliceItemsAreUnique(req.Roles)
	if slices.Contains(roles, string(database.RoleEnum_Normal)) == false {
		roles = append(roles, string(database.RoleEnum_Normal))
	}

	user_model := database.User{
		Username: req.Username,
		Password: new_hashed_password,
		Roles:    utils.StringSliceToEnumSlice[database.RoleEnum](roles), // convert the slice to a slice of enums
	}

	err = gorm.G[database.User](
		database.Conn,
		clause.Returning{
			Columns: []clause.Column{
				{Name: "id"},
				{Name: "username"},
				// {Name: "password"},
				{Name: "roles"},
			},
		},
	).Create(ctx, &user_model)

	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return nil, connect.NewError(connect.CodeAlreadyExists, fmt.Errorf("User already exists"))
	}
	if err != nil {
		logger.Error().Err(err).Msg("Unknown error in Users' Signup")
		return nil, connect.NewError(connect.CodeUnknown, fmt.Errorf("Bad Request signing up user."))
	}

	token, err := auth.CreateJWT(
		time.Hour*2,
		auth.JWTUserClaim{
			ID:       user_model.ID.String(),
			Username: user_model.Username,
			Roles:    user_model.Roles,
		},
		auth.CreatePermissions(user_model.Roles),
	)
	if err != nil {
		logger.Error().Err(err).Msg("Unknown error in Users' Signup")
		return nil, connect.NewError(connect.CodeUnknown, fmt.Errorf("Bad Request signing up user."))
	}

	return &usersv1.SignupResponse{
		User: &usersv1.User{
			Id:       user_model.ID.String(),
			Username: user_model.Username,
			Roles:    roles,
		},
		AccessToken: token,
	}, nil
}
