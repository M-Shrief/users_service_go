package schemas

import (
	"time"

	"github.com/google/uuid"
)

type IDPath struct {
	ID uuid.UUID `path:"id"`
}

type IDField struct {
	ID uuid.UUID `json:"id"`
}

type CreatedAtField struct {
	CreatedAt time.Time `json:"created_at"`
}
type UpdatedAtField struct {
	UpdatedAt time.Time `json:"updated_at"`
}

// Relations' Fields

type UserIDField struct {
	UserID uuid.UUID `json:"user_id"`
}

type UserIDField_Optional struct {
	UserID *uuid.UUID `json:"user_id" nullable:"true" required:"false"`
}
