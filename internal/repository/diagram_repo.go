package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/tonysanchez64/diagram2iac/internal/database"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"gorm.io/gorm"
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
	if err := r.db.WithContext(ctx).Create(diagram).Error; err != nil {
		return fmt.Errorf("GormDiagramRepo.CreateDiagram - error creating diagram: %w", err)
	}
	return nil
}

func (r *GormDiagramRepo) GetDiagramByID(ctx context.Context, id string) (*domain.Diagram, error) {
	var diagram domain.Diagram
	if err := r.db.WithContext(ctx).First(&diagram, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("GormDiagramRepo.GetDiagramByID - %w: %s", domain.ErrNotFound, id)
		}
		return nil, fmt.Errorf("GormDiagramRepo.GetDiagramByID - error getting diagram: %w", err)
	}
	return &diagram, nil
}

func (r *GormDiagramRepo) UpdateDiagram(ctx context.Context, diagram *domain.Diagram) error {
	if err := r.db.WithContext(ctx).Save(diagram).Error; err != nil {
		return fmt.Errorf("GormDiagramRepo.UpdateDiagram - error updating diagram: %w", err)
	}
	return nil
}

func (r *GormDiagramRepo) DeleteDiagram(ctx context.Context, id string) error {
	var diagram domain.Diagram
	if err := r.db.WithContext(ctx).First(&diagram, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("GormDiagramRepo.DeleteDiagram - %w: %s", domain.ErrNotFound, id)
		}
		return fmt.Errorf("GormDiagramRepo.DeleteDiagram - error getting diagram: %w", err)
	}

	if err := r.db.WithContext(ctx).Delete(&diagram).Error; err != nil {
		return fmt.Errorf("GormDiagramRepo.DeleteDiagram - error deleting diagram: %w", err)
	}

	return nil
}

func (r *GormDiagramRepo) ListDiagramsByProjectID(ctx context.Context, projectID uint, page, limit int) ([]*domain.Diagram, int64, error) {
	var diagrams []*domain.Diagram
	var total int64

	query := r.db.Model(&domain.Diagram{}).WithContext(ctx).Where("project_id = ?", projectID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("GormDiagramRepo.ListDiagramsByProjectID - error counting diagrams: %w", err)
	}

	if err := query.Scopes(database.Paginate(page, limit)).Find(&diagrams).Error; err != nil {
		return nil, 0, fmt.Errorf("GormDiagramRepo.ListDiagramsByProjectID - error listing diagrams: %w", err)
	}
	return diagrams, total, nil
}
