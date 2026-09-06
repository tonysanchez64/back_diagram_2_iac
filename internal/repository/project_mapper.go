package repository

import (
	"time"

	"github.com/tonysanchez64/diagram2iac/internal/database/models"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"gorm.io/gorm"
)

// toDomainProject maps a GORM ProjectModel to a pure domain Project.
func toDomainProject(m *models.ProjectModel) *domain.Project {
	if m == nil {
		return nil
	}

	var diagrams []domain.Diagram
	if m.Diagrams != nil {
		diagrams = make([]domain.Diagram, len(m.Diagrams))
		for i, d := range m.Diagrams {
			diagrams[i] = *toDomainDiagram(&d)
		}
	}

	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}

	return &domain.Project{
		ID:          m.ID,
		UserID:      m.UserID,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
		DeletedAt:   deletedAt,
		Name:        m.Name,
		Description: m.Description,
		Diagrams:    diagrams,
	}
}

// toEntityProject maps a pure domain Project to a GORM ProjectModel.
func toEntityProject(d *domain.Project) *models.ProjectModel {
	if d == nil {
		return nil
	}

	var diagrams []models.DiagramModel
	if d.Diagrams != nil {
		diagrams = make([]models.DiagramModel, len(d.Diagrams))
		for i, diag := range d.Diagrams {
			diagrams[i] = *toEntityDiagram(&diag)
		}
	}

	var gormDeletedAt gorm.DeletedAt
	if d.DeletedAt != nil {
		gormDeletedAt = gorm.DeletedAt{Time: *d.DeletedAt, Valid: true}
	}

	return &models.ProjectModel{
		Model: gorm.Model{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
			DeletedAt: gormDeletedAt,
		},
		UserID:      d.UserID,
		Name:        d.Name,
		Description: d.Description,
		Diagrams:    diagrams,
	}
}

