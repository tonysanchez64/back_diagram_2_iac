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

func (r *GormProjectRepo) GetByID(ctx context.Context, id uint, userID string) (*domain.Project, error) {
	var entity models.ProjectModel
	if err := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).First(&entity).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("GormProjectRepo.GetByID - %w: %d", domain.ErrNotFound, id)
		}
		return nil, fmt.Errorf("GormProjectRepo.GetByID - error getting project: %w", err)
	}
	return toDomainProject(&entity), nil
}

func (r *GormProjectRepo) Update(ctx context.Context, project *domain.Project, userID string) error {
	entity := toEntityProject(project)
	result := r.db.WithContext(ctx).Model(&models.ProjectModel{}).
		Where("id = ? AND user_id = ?", project.ID, userID).
		Updates(map[string]interface{}{
			"name":        entity.Name,
			"description": entity.Description,
		})
	if result.Error != nil {
		return fmt.Errorf("GormProjectRepo.Update - error updating project: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("GormProjectRepo.Update - %w: %d", domain.ErrNotFound, project.ID)
	}
	return nil
}

func (r *GormProjectRepo) Delete(ctx context.Context, id uint, userID string) error {
	result := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).Delete(&models.ProjectModel{Model: gorm.Model{ID: id}})
	if result.Error != nil {
		return fmt.Errorf("GormProjectRepo.Delete - error deleting project: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("GormProjectRepo.Delete - %w: %d", domain.ErrNotFound, id)
	}
	return nil
}

func (r *GormProjectRepo) ListByUserID(ctx context.Context, userID string, page, limit int) ([]*domain.Project, int64, error) {
	var entities []*models.ProjectModel
	var total int64

	query := r.db.Model(&models.ProjectModel{}).WithContext(ctx).Where("user_id = ?", userID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("GormProjectRepo.ListByUserID - error counting projects: %w", err)
	}

	if err := query.Scopes(database.Paginate(page, limit)).Find(&entities).Error; err != nil {
		return nil, 0, fmt.Errorf("GormProjectRepo.ListByUserID - error listing projects: %w", err)
	}

	projects := make([]*domain.Project, len(entities))
	for i, entity := range entities {
		projects[i] = toDomainProject(entity)
	}

	return projects, total, nil
}
