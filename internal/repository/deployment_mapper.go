package repository

import (
	"github.com/tonysanchez64/diagram2iac/internal/database/models"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"gorm.io/gorm"
)

// toDomainDeployment maps a GORM DeploymentModel to a pure domain Deployment.
func toDomainDeployment(m *models.DeploymentModel) *domain.Deployment {
	if m == nil {
		return nil
	}

	return &domain.Deployment{
		ID:                  m.ID,
		CreatedAt:           m.CreatedAt,
		UpdatedAt:           m.UpdatedAt,
		DiagramID:           m.DiagramID,
		TargetID:            m.TargetID,
		ProviderID:          m.ProviderID,
		ProviderOperationID: m.ProviderOperationID,
		Status:              m.Status,
		StatusReason:        m.StatusReason,
	}
}

// toEntityDeployment maps a pure domain Deployment to a GORM DeploymentModel.
func toEntityDeployment(d *domain.Deployment) *models.DeploymentModel {
	if d == nil {
		return nil
	}

	return &models.DeploymentModel{
		Model: gorm.Model{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
		},
		DiagramID:           d.DiagramID,
		TargetID:            d.TargetID,
		ProviderID:          d.ProviderID,
		ProviderOperationID: d.ProviderOperationID,
		Status:              d.Status,
		StatusReason:        d.StatusReason,
	}
}
