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

func (r *GormDiagramRepo) CreateDiagram(ctx context.Context, diagram *domain.Diagram) error {
	entity := toEntityDiagram(diagram)
	if err := r.db.WithContext(ctx).Create(entity).Error; err != nil {
		return fmt.Errorf("GormDiagramRepo.CreateDiagram - error creating diagram: %w", err)
	}
	diagram.ID = entity.ID
	diagram.CreatedAt = entity.CreatedAt
	diagram.UpdatedAt = entity.UpdatedAt
	return nil
}

func (r *GormDiagramRepo) GetDiagramByID(ctx context.Context, id string) (*domain.Diagram, error) {
	var entity models.DiagramModel
	if err := r.db.WithContext(ctx).First(&entity, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("GormDiagramRepo.GetDiagramByID - %w: %s", domain.ErrNotFound, id)
		}
		return nil, fmt.Errorf("GormDiagramRepo.GetDiagramByID - error getting diagram: %w", err)
	}
	return toDomainDiagram(&entity), nil
}

func (r *GormDiagramRepo) GetDiagramByIDForUpdate(ctx context.Context, id string) (*domain.Diagram, error) {
	var entity models.DiagramModel
	if err := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).First(&entity, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("GormDiagramRepo.GetDiagramByIDForUpdate - %w: %s", domain.ErrNotFound, id)
		}
		return nil, fmt.Errorf("GormDiagramRepo.GetDiagramByIDForUpdate - error getting diagram for update: %w", err)
	}
	return toDomainDiagram(&entity), nil
}

func (r *GormDiagramRepo) UpdateDiagram(ctx context.Context, diagram *domain.Diagram) error {
	entity := toEntityDiagram(diagram)
	if err := r.db.WithContext(ctx).Save(entity).Error; err != nil {
		return fmt.Errorf("GormDiagramRepo.UpdateDiagram - error updating diagram: %w", err)
	}
	diagram.UpdatedAt = entity.UpdatedAt
	return nil
}

func (r *GormDiagramRepo) DeleteDiagram(ctx context.Context, id string) error {
	var entity models.DiagramModel
	if err := r.db.WithContext(ctx).First(&entity, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("GormDiagramRepo.DeleteDiagram - %w: %s", domain.ErrNotFound, id)
		}
		return fmt.Errorf("GormDiagramRepo.DeleteDiagram - error getting diagram: %w", err)
	}

	if err := r.db.WithContext(ctx).Delete(&entity).Error; err != nil {
		return fmt.Errorf("GormDiagramRepo.DeleteDiagram - error deleting diagram: %w", err)
	}

	return nil
}

func (r *GormDiagramRepo) ListDiagramsByProjectID(ctx context.Context, projectID uint, page, limit int) ([]*domain.Diagram, int64, error) {
	var entities []*models.DiagramModel
	var total int64

	query := r.db.Model(&models.DiagramModel{}).WithContext(ctx).Where("project_id = ?", projectID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("GormDiagramRepo.ListDiagramsByProjectID - error counting diagrams: %w", err)
	}

	if err := query.Scopes(database.Paginate(page, limit)).Find(&entities).Error; err != nil {
		return nil, 0, fmt.Errorf("GormDiagramRepo.ListDiagramsByProjectID - error listing diagrams: %w", err)
	}

	diagrams := make([]*domain.Diagram, len(entities))
	for i, entity := range entities {
		diagrams[i] = toDomainDiagram(entity)
	}

	return diagrams, total, nil
}
