package repository

import (
	"time"
	"github.com/tonysanchez64/diagram2iac/internal/database/models"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	gorm "gorm.io/gorm"
)

// toDomainDiagram maps a GORM DiagramModel to a pure domain Diagram.
func toDomainDiagram(m *models.DiagramModel) *domain.Diagram {
	if m == nil {
		return nil
	}

	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}

	return &domain.Diagram{
		ID:        m.ID,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
		DeletedAt: deletedAt,
		Name:      m.Name,
		Status:    m.Status,
		ProjectID: m.ProjectID,
		TargetID:  m.TargetID,
		Data:      m.Data,
	}
}

// toEntityDiagram maps a pure domain Diagram to a GORM DiagramModel.
func toEntityDiagram(d *domain.Diagram) *models.DiagramModel {
	if d == nil {
		return nil
	}

	var gormDeletedAt gorm.DeletedAt
	if d.DeletedAt != nil {
		gormDeletedAt = gorm.DeletedAt{Time: *d.DeletedAt, Valid: true}
	}

	return &models.DiagramModel{
		Model: gorm.Model{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
			DeletedAt: gormDeletedAt,
		},
		Name:      d.Name,
		Status:    d.Status,
		ProjectID: d.ProjectID,
		TargetID:  d.TargetID,
		Data:      d.Data,
	}
}
