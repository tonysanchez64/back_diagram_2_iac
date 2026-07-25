package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/tonysanchez64/diagram2iac/internal/database"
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
	if err := r.db.WithContext(ctx).Create(project).Error; err != nil {
		return fmt.Errorf("GormProjectRepo.CreateProject - error creating project: %w", err)
	}
	return nil
}

func (r *GormProjectRepo) GetProjectByID(ctx context.Context, id string) (*domain.Project, error) {
	var project domain.Project
	if err := r.db.WithContext(ctx).First(&project, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("GormProjectRepo.GetProjectByID - %w: %s", domain.ErrNotFound, id)
		}
		return nil, fmt.Errorf("GormProjectRepo.GetProjectByID - error getting project: %w", err)
	}
	return &project, nil
}

func (r *GormProjectRepo) UpdateProject(ctx context.Context, project *domain.Project) error {
	if err := r.db.WithContext(ctx).Save(project).Error; err != nil {
		return fmt.Errorf("GormProjectRepo.UpdateProject - error updating project: %w", err)
	}
	return nil
}

func (r *GormProjectRepo) DeleteProject(ctx context.Context, id string) error {
	var project domain.Project
	if err := r.db.WithContext(ctx).First(&project, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("GormProjectRepo.DeleteProject - %w: %s", domain.ErrNotFound, id)
		}
		return fmt.Errorf("GormProjectRepo.DeleteProject - error getting project: %w", err)
	}

	if err := r.db.WithContext(ctx).Delete(&project).Error; err != nil {
		return fmt.Errorf("GormProjectRepo.DeleteProject - error deleting project: %w", err)
	}

	return nil
}

func (r *GormProjectRepo) ListProjects(ctx context.Context, page, limit int) ([]*domain.Project, int64, error) {
	var projects []*domain.Project
	var total int64

	query := r.db.Model(&domain.Project{}).WithContext(ctx)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("GormProjectRepo.ListProjects - error counting projects: %w", err)
	}

	if err := query.Scopes(database.Paginate(page, limit)).Find(&projects).Error; err != nil {
		return nil, 0, fmt.Errorf("GormProjectRepo.ListProjects - error listing projects: %w", err)
	}
	return projects, total, nil
}
