package models

import (
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"gorm.io/gorm"
)

type DeploymentModel struct {
	gorm.Model
	DiagramID           uint                    `gorm:"column:diagram_id;not null;index:idx_deployments_diagram_id"`
	Diagram             *DiagramModel           `gorm:"foreignKey:DiagramID;references:ID"`
	TargetID            uint                    `gorm:"column:target_id;not null;index:idx_deployments_target_id"`
	Target              *TargetModel            `gorm:"foreignKey:TargetID;references:ID"`
	ProviderID          string                  `gorm:"column:provider_id;index:idx_deployments_provider_id"`
	ProviderOperationID string                  `gorm:"column:provider_operation_id;index:idx_deployments_provider_operation_id"`
	Status              domain.DeploymentStatus `gorm:"column:status;type:varchar(50);not null;index:idx_deployments_status"`
	StatusReason        string                  `gorm:"column:status_reason;type:text"`
}

// TableName specifies the table name for DiagramModel.
func (d DeploymentModel) TableName() string {
	return "deployments"
}
