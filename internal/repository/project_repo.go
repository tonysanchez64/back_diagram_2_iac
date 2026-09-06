package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/tonysanchez64/diagram2iac/internal/database"
	"github.com/tonysanchez64/diagram2iac/internal/database/models"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"gorm.io/gorm"
)

type GormProjectRepo struct {
	db *gorm.DB
}

func NewGormProjectRepo(db *gorm.DB) *GormProjectRepo {
	return &GormProjectRepo{
		db: db,
	}
}

func (r *GormProjectRepo) Create(ctx context.Context, project *domain.Project) error {
	entity := toEntityProject(project)
	if err := r.db.WithContext(ctx).Create(entity).Error; err != nil {
		return fmt.Errorf("GormProjectRepo.Create - error creating project: %w", err)
	}
	project.ID = entity.ID
	project.CreatedAt = entity.CreatedAt
	project.UpdatedAt = entity.UpdatedAt
	return nil
}

func (r *GormProjectRepo) GetByID(ctx context.Context, id uint) (*domain.Project, error) {
	var entity models.ProjectModel
	if err := r.db.WithContext(ctx).First(&entity, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("GormProjectRepo.GetByID - %w: %d", domain.ErrNotFound, id)
		}
		return nil, fmt.Errorf("GormProjectRepo.GetByID - error getting project: %w", err)
	}
	return toDomainProject(&entity), nil
}

func (r *GormProjectRepo) Update(ctx context.Context, project *domain.Project) error {
	entity := toEntityProject(project)
	if err := r.db.WithContext(ctx).Save(entity).Error; err != nil {
		return fmt.Errorf("GormProjectRepo.Update - error updating project: %w", err)
	}
	project.UpdatedAt = entity.UpdatedAt
	return nil
}

func (r *GormProjectRepo) Delete(ctx context.Context, id uint) error {
	var entity models.ProjectModel
	if err := r.db.WithContext(ctx).First(&entity, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("GormProjectRepo.Delete - %w: %d", domain.ErrNotFound, id)
		}
		return fmt.Errorf("GormProjectRepo.Delete - error getting project: %w", err)
	}

	if err := r.db.WithContext(ctx).Delete(&entity).Error; err != nil {
		return fmt.Errorf("GormProjectRepo.Delete - error deleting project: %w", err)
	}

	return nil
}

func (r *GormProjectRepo) List(ctx context.Context, page, limit int) ([]*domain.Project, int64, error) {
	var entities []*models.ProjectModel
	var total int64

	query := r.db.Model(&models.ProjectModel{}).WithContext(ctx)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("GormProjectRepo.List - error counting projects: %w", err)
	}

	if err := query.Scopes(database.Paginate(page, limit)).Find(&entities).Error; err != nil {
		return nil, 0, fmt.Errorf("GormProjectRepo.List - error listing projects: %w", err)
	}

	projects := make([]*domain.Project, len(entities))
	for i, entity := range entities {
		projects[i] = toDomainProject(entity)
	}

	return projects, total, nil
}
