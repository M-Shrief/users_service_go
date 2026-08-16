package database

import (
	"time"

	"github.com/google/uuid"
)

func Migrate() {
	Conn.AutoMigrate(
		&User{},
	)
}

type BaseModel struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CreatedAt time.Time `gorm:"column:created_at;type:timestamp without time zone" json:"-"`
	UpdatedAt time.Time `gorm:"column:updated_at;type:timestamp without time zone" json:"-"`
}

type User struct {
	BaseModel
	Username string    `gorm:"size:256;not null;unique"`
	Password string    `gorm:"size:256;not null"`
	Roles    RolesType `gorm:"type:role_enum[]"`
}
