package users

import (
	usersv1 "users_service_go/gen/users/v1"
	"users_service_go/server/database"
	"users_service_go/server/internal/utils"
)

type UserWithTotalCount struct {
	database.User
	TotalCount int64 `json:"total_count"`
}

func DistillDBModelsWithCount(models_with_count []UserWithTotalCount) ([]*usersv1.User, int64) {
	// Because we embed structs we can't assign values to fields directly without a lot of boilerplate.
	// So we define the variable and it's type, then assign each field alone.
	var users_res []*usersv1.User
	var total_count int64
	for i, model := range models_with_count {
		var user_res = &usersv1.User{}
		user_res.Id = model.ID.String()
		user_res.Username = model.Username
		user_res.Roles = utils.EnumSliceToStringSlice(model.Roles)

		users_res = append(users_res, user_res)
		if i == 0 {
			total_count = model.TotalCount
		}
	}
	return users_res, total_count
}
