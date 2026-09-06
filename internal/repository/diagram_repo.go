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

func (r *GormDiagramRepo) GetByID(ctx context.Context, id uint) (*domain.Diagram, error) {
	var entity models.DiagramModel
	if err := r.db.WithContext(ctx).First(&entity, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("GormDiagramRepo.GetByID - %w: %d", domain.ErrNotFound, id)
		}
		return nil, fmt.Errorf("GormDiagramRepo.GetByID - error getting diagram: %w", err)
	}
	return toDomainDiagram(&entity), nil
}

func (r *GormDiagramRepo) GetByIDForUpdate(ctx context.Context, id uint) (*domain.Diagram, error) {
	var entity models.DiagramModel
	if err := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).First(&entity, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("GormDiagramRepo.GetByIDForUpdate - %w: %d", domain.ErrNotFound, id)
		}
		return nil, fmt.Errorf("GormDiagramRepo.GetByIDForUpdate - error getting diagram for update: %w", err)
	}
	return toDomainDiagram(&entity), nil
}

func (r *GormDiagramRepo) Update(ctx context.Context, diagram *domain.Diagram) error {
	entity := toEntityDiagram(diagram)
	if err := r.db.WithContext(ctx).Save(entity).Error; err != nil {
		return fmt.Errorf("GormDiagramRepo.Update - error updating diagram: %w", err)
	}
	diagram.UpdatedAt = entity.UpdatedAt
	return nil
}

func (r *GormDiagramRepo) Delete(ctx context.Context, id uint) error {
	var entity models.DiagramModel
	if err := r.db.WithContext(ctx).First(&entity, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("GormDiagramRepo.Delete - %w: %d", domain.ErrNotFound, id)
		}
		return fmt.Errorf("GormDiagramRepo.Delete - error getting diagram: %w", err)
	}

	if err := r.db.WithContext(ctx).Delete(&entity).Error; err != nil {
		return fmt.Errorf("GormDiagramRepo.Delete - error deleting diagram: %w", err)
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
