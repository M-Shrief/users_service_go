package database

import (
	"time"

	"github.com/google/uuid"
)

func Migrate() {
	Conn.AutoMigrate(
		&User{},
		&JWT{},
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

type JWT struct {
	JTI       uuid.UUID     `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"jti"`
	FamilyID  uuid.UUID     `gorm:"type:uuid" json:"family_id"`
	Used      bool          `gorm:"default:false;not null" json:"used"`
	IsBanned  bool          `gorm:"default:false;not null" json:"is_banned"`
	TokenType TokenTypeEnum `gorm:"type:token_type_enum; not null" json:"token_type"`
	Exp       time.Time     `gorm:"type:timestamp without time zone;not null" json:"exp"`
	Iat       time.Time     `gorm:"type:timestamp without time zone;not null" json:"iat"`

	// Relations
	UserID uuid.UUID `json:"user_id"`
	User   *User     `gorm:"foreignKey:UserID;references:ID" json:"user"`
}
