package models

import (
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"gorm.io/gorm"
)

// TargetModel is the GORM persistence model for Target entities.
// Note: Credentials stored in the database are encrypted at rest by the repository layer.
type TargetModel struct {
	gorm.Model
	UserID      string          `gorm:"type:varchar(255);not null;index:idx_targets_user_id"`
	Name        string          `gorm:"type:varchar(255);not null"`
	Provider    domain.Provider `gorm:"type:varchar(50);not null;default:'aws'"`
	Credentials string          `gorm:"type:text;not null"`
}

// TableName specifies the table name for TargetModel.
func (TargetModel) TableName() string {
	return "targets"
}