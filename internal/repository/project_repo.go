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

func (r *GormProjectRepo) CreateProject(ctx context.Context, project *domain.Project) error {
	entity := toEntityProject(project)
	if err := r.db.WithContext(ctx).Create(entity).Error; err != nil {
		return fmt.Errorf("GormProjectRepo.CreateProject - error creating project: %w", err)
	}
	project.ID = entity.ID
	project.CreatedAt = entity.CreatedAt
	project.UpdatedAt = entity.UpdatedAt
	return nil
}

func (r *GormProjectRepo) GetProjectByID(ctx context.Context, id string) (*domain.Project, error) {
	var entity models.ProjectModel
	if err := r.db.WithContext(ctx).First(&entity, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("GormProjectRepo.GetProjectByID - %w: %s", domain.ErrNotFound, id)
		}
		return nil, fmt.Errorf("GormProjectRepo.GetProjectByID - error getting project: %w", err)
	}
	return toDomainProject(&entity), nil
}

func (r *GormProjectRepo) UpdateProject(ctx context.Context, project *domain.Project) error {
	entity := toEntityProject(project)
	if err := r.db.WithContext(ctx).Save(entity).Error; err != nil {
		return fmt.Errorf("GormProjectRepo.UpdateProject - error updating project: %w", err)
	}
	project.UpdatedAt = entity.UpdatedAt
	return nil
}

func (r *GormProjectRepo) DeleteProject(ctx context.Context, id string) error {
	var entity models.ProjectModel
	if err := r.db.WithContext(ctx).First(&entity, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("GormProjectRepo.DeleteProject - %w: %s", domain.ErrNotFound, id)
		}
		return fmt.Errorf("GormProjectRepo.DeleteProject - error getting project: %w", err)
	}

	if err := r.db.WithContext(ctx).Delete(&entity).Error; err != nil {
		return fmt.Errorf("GormProjectRepo.DeleteProject - error deleting project: %w", err)
	}

	return nil
}

func (r *GormProjectRepo) ListProjects(ctx context.Context, page, limit int) ([]*domain.Project, int64, error) {
	var entities []*models.ProjectModel
	var total int64

	query := r.db.Model(&models.ProjectModel{}).WithContext(ctx)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("GormProjectRepo.ListProjects - error counting projects: %w", err)
	}

	if err := query.Scopes(database.Paginate(page, limit)).Find(&entities).Error; err != nil {
		return nil, 0, fmt.Errorf("GormProjectRepo.ListProjects - error listing projects: %w", err)
	}

	projects := make([]*domain.Project, len(entities))
	for i, entity := range entities {
		projects[i] = toDomainProject(entity)
	}

	return projects, total, nil
}
