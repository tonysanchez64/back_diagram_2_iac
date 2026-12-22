package models

import (
	"time"
)

// UserModel is the GORM persistence entity for Users.
// ID stores the string subject (sub) from Zitadel.
type UserModel struct {
	ID        string         `gorm:"primaryKey;type:varchar(255);not null"`
	Email     string         `gorm:"type:varchar(255);not null;uniqueIndex"`
	CreatedAt time.Time      `gorm:"not null"`
	UpdatedAt time.Time      `gorm:"not null"`
	Projects  []ProjectModel `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;"`
}

// TableName specifies the table name for UserModel.
func (UserModel) TableName() string {
	return "users"
}
