package models

import (
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"gorm.io/gorm"
)

// DiagramModel is the GORM persistence entity for Diagrams.
type DiagramModel struct {
	gorm.Model
	Name      string             `gorm:"type:varchar(255);not null"`
	Status    domain.Status      `gorm:"type:varchar(255);not null"`
	ProjectID uint               `gorm:"not null"`
	Project   ProjectModel       `gorm:"foreignKey:ProjectID;references:ID"`
	TargetID  *uint              `gorm:"column:target_id"`
	Target    *TargetModel       `gorm:"foreignKey:TargetID;references:ID"`
	Data      domain.DiagramData `gorm:"type:jsonb;serializer:json"`
}

// TableName specifies the table name for DiagramModel.
func (DiagramModel) TableName() string {
	return "diagrams"
}
