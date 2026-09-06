package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/tonysanchez64/diagram2iac/internal/database"
	"github.com/tonysanchez64/diagram2iac/internal/database/models"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type GormDiagramRepo struct {
	db *gorm.DB
}

func NewGormDiagramRepo(db *gorm.DB) *GormDiagramRepo {
	return &GormDiagramRepo{
		db: db,
	}
}

func (r *GormDiagramRepo) Create(ctx context.Context, diagram *domain.Diagram) error {
	entity := toEntityDiagram(diagram)
	if err := r.db.WithContext(ctx).Create(entity).Error; err != nil {
		return fmt.Errorf("GormDiagramRepo.Create - error creating diagram: %w", err)
	}
	diagram.ID = entity.ID
	diagram.CreatedAt = entity.CreatedAt
	diagram.UpdatedAt = entity.UpdatedAt
	return nil
}

func (r *GormDiagramRepo) GetByID(ctx context.Context, id uint, projectID uint) (*domain.Diagram, error) {
	var entity models.DiagramModel
	if err := r.db.WithContext(ctx).Where("id = ? AND project_id = ?", id, projectID).First(&entity).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("GormDiagramRepo.GetByID - %w: %d", domain.ErrNotFound, id)
		}
		return nil, fmt.Errorf("GormDiagramRepo.GetByID - error getting diagram: %w", err)
	}
	return toDomainDiagram(&entity), nil
}

func (r *GormDiagramRepo) GetByIDForUpdate(ctx context.Context, id uint, projectID uint) (*domain.Diagram, error) {
	var entity models.DiagramModel
	if err := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND project_id = ?", id, projectID).First(&entity).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("GormDiagramRepo.GetByIDForUpdate - %w: %d", domain.ErrNotFound, id)
		}
		return nil, fmt.Errorf("GormDiagramRepo.GetByIDForUpdate - error getting diagram for update: %w", err)
	}
	return toDomainDiagram(&entity), nil
}

func (r *GormDiagramRepo) Update(ctx context.Context, diagram *domain.Diagram, projectID uint) error {
	entity := toEntityDiagram(diagram)
	result := r.db.WithContext(ctx).Model(&models.DiagramModel{}).
		Where("id = ? AND project_id = ?", diagram.ID, projectID).
		Select("Name", "Status", "TargetID", "Data").
		Updates(entity)
	if result.Error != nil {
		return fmt.Errorf("GormDiagramRepo.Update - error updating diagram: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("GormDiagramRepo.Update - %w: %d", domain.ErrNotFound, diagram.ID)
	}
	return nil
}

func (r *GormDiagramRepo) Delete(ctx context.Context, id uint, projectID uint) error {
	result := r.db.WithContext(ctx).Where("id = ? AND project_id = ?", id, projectID).Delete(&models.DiagramModel{})
	if result.Error != nil {
		return fmt.Errorf("GormDiagramRepo.Delete - error deleting diagram: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("GormDiagramRepo.Delete - %w: %d", domain.ErrNotFound, id)
	}
	return nil
}

func (r *GormDiagramRepo) ListByProjectID(ctx context.Context, projectID uint, page, limit int) ([]*domain.Diagram, int64, error) {
	var entities []*models.DiagramModel
	var total int64

	query := r.db.Model(&models.DiagramModel{}).WithContext(ctx).Where("project_id = ?", projectID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("GormDiagramRepo.ListByProjectID - error counting diagrams: %w", err)
	}

	if err := query.Scopes(database.Paginate(page, limit)).Find(&entities).Error; err != nil {
		return nil, 0, fmt.Errorf("GormDiagramRepo.ListByProjectID - error listing diagrams: %w", err)
	}

	diagrams := make([]*domain.Diagram, len(entities))
	for i, entity := range entities {
		diagrams[i] = toDomainDiagram(entity)
	}

	return diagrams, total, nil
}
