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

func (s *UserServer) GetAll(ctx context.Context, req *usersv1.GetAllRequest) (*usersv1.GetAllResponse, error) {
	// Extract CallInfo from context
	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
	if !ok {
		return nil, errors.New("Authorization header couldn't be extracted")
	}
	// Extract a specific header value
	auth_header := callInfo.RequestHeader().Get("Authorization")
	if auth_header == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header is missing"))
	}
	claims, err := auth.VerifyJWT(auth_header)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authenticated"))
	}
	user_permissions, err := utils.InterfaceToStringSlice(claims["permissions"])
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authenticated"))
	}

	is_adminstrator := auth.CheckAdminstration(user_permissions, auth.OPEnum_Read)
	if is_adminstrator == false {
		return nil, connect.NewError(connect.CodePermissionDenied, fmt.Errorf("Not Authorized"))
	}

	var results []UserWithTotalCount

	err = database.Conn.Table("users").
		Select("*, COUNT(*) OVER() as total_count").
		Limit(int(req.Limit)).
		Offset(int(req.Offset)).
		Find(&results).Error

	if err != nil {
		logger.Error().Err(err).Msg("Unknown errror in Users' GetAll.")
		return nil, connect.NewError(connect.CodeUnknown, fmt.Errorf("Bad Request trying to login, try again later"))
	}
	users, total_count := DistillDBModelsWithCount(results)

	return &usersv1.GetAllResponse{
		Data:       users,
		Limit:      req.Limit,
		Offset:     req.Offset,
		TotalCount: total_count,
	}, nil
}

func (s *UserServer) GetCurrentUser(ctx context.Context, req *usersv1.GetCurrentUserRequest) (*usersv1.GetCurrentUserResponse, error) {
	// Extract CallInfo from context
	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
	if !ok {
		return nil, errors.New("Authorization header couldn't be extracted")
	}
	// Extract a specific header value
	auth_header := callInfo.RequestHeader().Get("Authorization")
	if auth_header == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header is missing"))
	}

	claims, err := auth.VerifyJWT(auth_header)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authorized"))
	}
	authorized_list := []string{
		auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Read),
	}

	user_permissions, err := utils.InterfaceToStringSlice(claims["permissions"])
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authorized"))
	}

	is_authorized := auth.CheckPermissions(authorized_list, user_permissions, auth.OPEnum_Read)
	if is_authorized == false {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authorized"))
	}

	user_claim := claims["user"].(map[string]interface{})
	user_id := user_claim["id"].(string)
	user_model, err := gorm.G[database.User](
		database.Conn,
		clause.Select{
			Columns: []clause.Column{
				{Name: "id"},
				{Name: "username"},
				{Name: "roles"},
			},
		}).
		Where("id = ?", user_id).
		First(ctx)

	if err != nil {
		logger.Error().Err(err).Msg("Unknown errror in Users' GetCurrentUser.")
		return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("User's not found"))
	}

	return &usersv1.GetCurrentUserResponse{
		Id:       user_model.ID.String(),
		Username: user_model.Username,
		Roles:    utils.EnumSliceToStringSlice(user_model.Roles),
	}, nil

}

func (s *UserServer) GetUserById(ctx context.Context, req *usersv1.GetUserByIdRequest) (*usersv1.GetUserByIdResponse, error) {
	// Extract CallInfo from context
	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
	if !ok {
		return nil, errors.New("Authorization header couldn't be extracted")
	}
	// Extract a specific header value
	auth_header := callInfo.RequestHeader().Get("Authorization")
	if auth_header == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header is missing"))
	}

	claims, err := auth.VerifyJWT(auth_header)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authorized"))
	}

	user_permissions, err := utils.InterfaceToStringSlice(claims["permissions"])
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authorized"))
	}

	is_adminstrator := auth.CheckAdminstration(user_permissions, auth.OPEnum_Read)
	if is_adminstrator == false {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authorized"))
	}

	user_model, err := gorm.G[database.User](
		database.Conn,
		clause.Select{
			Columns: []clause.Column{
				{Name: "id"},
				{Name: "username"},
				{Name: "roles"},
			},
		}).
		Where("id = ?", req.Id).
		First(ctx)

	if err != nil {
		logger.Error().Err(err).Msg("Unknown errror in Users' GetCurrentUser.")
		return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("User's not found"))
	}

	return &usersv1.GetUserByIdResponse{
		Id:       user_model.ID.String(),
		Username: user_model.Username,
		Roles:    utils.EnumSliceToStringSlice(user_model.Roles),
	}, nil

}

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

func (s *UserServer) Login(ctx context.Context, req *usersv1.LoginRequest) (*usersv1.LoginResponse, error) {
	user_model, err := gorm.G[database.User](database.Conn).
		Where("username = ?", req.Username).
		First(ctx)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("User's doesn't exist"))
	}
	if err != nil {
		logger.Error().Err(err).Msg("Unknown errror Users' Login.")
		return nil, connect.NewError(connect.CodeUnknown, fmt.Errorf("Bad Request trying to login, try again later"))
	}

	err = auth.VerifyPassword(req.Password, user_model.Password)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Password is incorrect"))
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
		logger.Error().Err(err).Msg("Unknown error creating JWT token in Users' login()")
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Unknown Error, try again later."))
	}

	return &usersv1.LoginResponse{
		User: &usersv1.User{
			Id:       user_model.ID.String(),
			Username: user_model.Username,
			Roles:    utils.EnumSliceToStringSlice(user_model.Roles),
		},
		AccessToken: token,
	}, nil
}

func (s *UserServer) UpdateCurrentUser(ctx context.Context, req *usersv1.UpdateCurrentUserRequest) (*usersv1.UpdateCurrentUserResponse, error) {
	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
	if !ok {
		return nil, errors.New("Authorization header couldn't be extracted")
	}
	auth_header := callInfo.RequestHeader().Get("Authorization")
	if auth_header == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header is missing"))
	}

	claims, err := auth.VerifyJWT(auth_header)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authorized"))
	}
	authorized_list := []string{
		auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Write),
	}

	user_permissions, err := utils.InterfaceToStringSlice(claims["permissions"])
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authorized"))
	}

	is_authorized := auth.CheckPermissions(authorized_list, user_permissions, auth.OPEnum_Write)
	if is_authorized == false {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authorized"))
	}

	user_claim := claims["user"].(map[string]interface{})
	user_id := user_claim["id"].(string)
	user_model, err := gorm.G[database.User](database.Conn).
		Where("id = ?", user_id).
		First(ctx)
	if err != nil {
		logger.Error().Err(err).Msg("Unknown errror in Users' UpdateCurrentUser().")
		return nil, connect.NewError(connect.CodeUnknown, fmt.Errorf("Bad Request, try again later"))
	}

	if req.Username != nil {
		user_model.Username = *req.Username
	}
	if req.Password != nil {
		new_hashed_password, err := auth.HashPassword(*req.Password)
		if err != nil {
			logger.Error().Err(err).Msg("Error hashing passsord in Users' UpdateCurrentUser().")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Couldn't process the password"))
		}
		user_model.Password = new_hashed_password
	}
	if req.Roles != nil || len(req.Roles) == 0 {
		roles := utils.EnsureSliceItemsAreUnique(req.Roles)
		if slices.Contains(roles, string(database.RoleEnum_Normal)) == false {
			roles = append(roles, string(database.RoleEnum_Normal))
		}
		user_model.Roles = utils.StringSliceToEnumSlice[database.RoleEnum](roles)
	}

	err = database.Conn.Save(&user_model).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("User's username is already used"))
	}
	if err != nil {
		logger.Error().Err(err).Msg("Unknown errror in Users' UpdateCurrentUser().")
		return nil, connect.NewError(connect.CodeUnknown, fmt.Errorf("Bad Request updating current User, try again later"))
	}

	return &usersv1.UpdateCurrentUserResponse{}, nil
}

func (s *UserServer) UpdateUserById(ctx context.Context, req *usersv1.UpdateUserByIdRequest) (*usersv1.UpdateUserByIdResponse, error) {
	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
	if !ok {
		return nil, errors.New("Authorization header couldn't be extracted")
	}
	auth_header := callInfo.RequestHeader().Get("Authorization")
	if auth_header == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header is missing"))
	}

	claims, err := auth.VerifyJWT(auth_header)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authorized"))
	}

	user_permissions, err := utils.InterfaceToStringSlice(claims["permissions"])
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authorized"))
	}

	is_adminstrator := auth.CheckAdminstration(user_permissions, auth.OPEnum_Read)
	if is_adminstrator == false {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authorized"))
	}

	user_model, err := gorm.G[database.User](database.Conn).
		Where("id = ?", req.Id).
		First(ctx)
	if err != nil {
		logger.Error().Err(err).Msg("Unknown errror in Users' UpdateUserById().")
		return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("User's not found"))
	}

	if req.Username != nil {
		user_model.Username = *req.Username
	}
	if req.Password != nil {
		new_hashed_password, err := auth.HashPassword(*req.Password)
		if err != nil {
			logger.Error().Err(err).Msg("Error hashing passsord in Users' UpdateUserById().")
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Couldn't process the password"))
		}
		user_model.Password = new_hashed_password
	}
	if req.Roles != nil || len(req.Roles) == 0 {
		roles := utils.EnsureSliceItemsAreUnique(req.Roles)
		if slices.Contains(roles, string(database.RoleEnum_Normal)) == false {
			roles = append(roles, string(database.RoleEnum_Normal))
		}
		user_model.Roles = utils.StringSliceToEnumSlice[database.RoleEnum](roles)
	}

	err = database.Conn.Save(&user_model).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("User's username is already used"))
	}
	if err != nil {
		logger.Error().Err(err).Msg("Unknown errror in Users' UpdateUserById().")
		return nil, connect.NewError(connect.CodeUnknown, fmt.Errorf("Bad Request updating current User, try again later"))
	}

	return &usersv1.UpdateUserByIdResponse{}, nil
}

func (s *UserServer) BanUserById(ctx context.Context, req *usersv1.BanUserByIdRequest) (*usersv1.BanUserByIdResponse, error) {
	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
	if !ok {
		return nil, errors.New("Authorization header couldn't be extracted")
	}
	auth_header := callInfo.RequestHeader().Get("Authorization")
	if auth_header == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header is missing"))
	}

	claims, err := auth.VerifyJWT(auth_header)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authorized"))
	}

	user_permissions, err := utils.InterfaceToStringSlice(claims["permissions"])
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authorized"))
	}

	is_adminstrator := auth.CheckAdminstration(user_permissions, auth.OPEnum_Read)
	if is_adminstrator == false {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authorized"))
	}

	// We use raw sql to make it in one query, it's fast and we ensure roles' item uniqueness like we do in the server.
	_, err = database.Conn.Raw("UPDATE users set roles =  (select array_agg(distinct e) from unnest(array_append(users.roles, $2::role_enum)) e) WHERE id = $1", req.Id, "Banned").Rows()
	if err != nil {
		logger.Error().Err(err).Msg("Unknown errror in Users' BanUserById().")
		return nil, connect.NewError(connect.CodeUnknown, fmt.Errorf("Unknown error while banning user by id"))
	}

	return &usersv1.BanUserByIdResponse{}, nil
}

func (s *UserServer) DeleteCurrentUser(ctx context.Context, req *usersv1.DeleteCurrentUserRequest) (*usersv1.DeleteCurrentUserResponse, error) {
	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
	if !ok {
		return nil, errors.New("Authorization header couldn't be extracted")
	}
	auth_header := callInfo.RequestHeader().Get("Authorization")
	if auth_header == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header is missing"))
	}

	claims, err := auth.VerifyJWT(auth_header)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authorized"))
	}
	authorized_list := []string{
		auth.CreatePermission(database.RoleEnum_Normal, auth.OPEnum_Write),
	}

	user_permissions, err := utils.InterfaceToStringSlice(claims["permissions"])
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authorized"))
	}

	is_authorized := auth.CheckPermissions(authorized_list, user_permissions, auth.OPEnum_Write)
	if is_authorized == false {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authorized"))
	}

	user_claim := claims["user"].(map[string]interface{})
	user_id := user_claim["id"].(string)
	_, err = gorm.G[database.User](database.Conn).
		Where("id = ?", user_id).
		Delete(ctx)
	if err != nil {
		logger.Error().Err(err).Msg("Unknown errror in Users' DeleteCurrentUser().")
		return nil, connect.NewError(connect.CodeUnknown, fmt.Errorf("Bad Request, try again later"))
	}

	return &usersv1.DeleteCurrentUserResponse{}, nil
}

func (s *UserServer) DeleteUserById(ctx context.Context, req *usersv1.DeleteUserByIdRequest) (*usersv1.DeleteUserByIdResponse, error) {
	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
	if !ok {
		return nil, errors.New("Authorization header couldn't be extracted")
	}
	auth_header := callInfo.RequestHeader().Get("Authorization")
	if auth_header == "" {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Authorization header is missing"))
	}

	claims, err := auth.VerifyJWT(auth_header)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authorized"))
	}

	user_permissions, err := utils.InterfaceToStringSlice(claims["permissions"])
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authorized"))
	}

	is_adminstrator := auth.CheckAdminstration(user_permissions, auth.OPEnum_Read)
	if is_adminstrator == false {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Not Authorized"))
	}

	_, err = gorm.G[database.User](database.Conn).
		Where("id = ?", req.Id).
		Delete(ctx)
	if err != nil {
		logger.Error().Err(err).Msg("Unknown errror in Users' DeleteCurrentUser().")
		return nil, connect.NewError(connect.CodeUnknown, fmt.Errorf("Bad Request, try again later"))
	}

	return &usersv1.DeleteUserByIdResponse{}, nil
}
