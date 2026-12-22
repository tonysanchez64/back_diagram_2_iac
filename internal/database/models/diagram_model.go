package models

import (
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"gorm.io/gorm"
)

// DiagramModel is the GORM persistence entity for Diagrams.
type DiagramModel struct {
	gorm.Model
	Name      string             `gorm:"column:name;type:varchar(255);not null"`
	Status    domain.DiagramStatus `gorm:"column:status;type:varchar(255);not null"`
	ProjectID uint              `gorm:"column:project_id;not null;index:idx_diagrams_project_id"`
	Project   *ProjectModel      `gorm:"foreignKey:ProjectID;references:ID"`
	TargetID  *uint              `gorm:"column:target_id;index:idx_diagrams_target_id"`
	Target    *TargetModel       `gorm:"foreignKey:TargetID;references:ID"`
	Data      domain.DiagramData `gorm:"column:data;type:jsonb;serializer:json"`
}

// TableName specifies the table name for DiagramModel.
func (DiagramModel) TableName() string {
	return "diagrams"
}
