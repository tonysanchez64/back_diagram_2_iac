package models

import (
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"gorm.io/gorm"
)

type TargetModel struct {
	gorm.Model
	Name        string          `gorm:"type:varchar(255);not null"`
	Provider    domain.Provider `gorm:"type:varchar(50);not null;default:'aws'"`
	Credentials string          `gorm:"type:text;not null"`
}

// TableName specifies the table name for TargetModel.
func (TargetModel) TableName() string {
	return "targets"
}
