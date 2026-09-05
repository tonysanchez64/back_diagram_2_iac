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

type GormDeploymentRepo struct {
	db *gorm.DB
}

func NewGormDeploymentRepo(db *gorm.DB) *GormDeploymentRepo {
	return &GormDeploymentRepo{
		db: db,
	}
}

func (r *GormDeploymentRepo) CreateDeployment(ctx context.Context, deployment *domain.Deployment) error {
	entity := toEntityDeployment(deployment)
	if err := r.db.WithContext(ctx).Create(entity).Error; err != nil {
		return fmt.Errorf("GormDeploymentRepo.CreateDeployment - error creating deployment: %w", err)
	}
	deployment.ID = entity.ID
	deployment.CreatedAt = entity.CreatedAt
	deployment.UpdatedAt = entity.UpdatedAt
	return nil
}

func (r *GormDeploymentRepo) GetDeploymentByID(ctx context.Context, id string) (*domain.Deployment, error) {
	var entity models.DeploymentModel
	if err := r.db.WithContext(ctx).First(&entity, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("GormDeploymentRepo.GetDeploymentByID - %w: %s", domain.ErrNotFound, id)
		}
		return nil, fmt.Errorf("GormDeploymentRepo.GetDeploymentByID - error getting deployment: %w", err)
	}
	return toDomainDeployment(&entity), nil
}

func (r *GormDeploymentRepo) UpdateDeployment(ctx context.Context, deployment *domain.Deployment) error {
	entity := toEntityDeployment(deployment)
	if err := r.db.WithContext(ctx).Save(entity).Error; err != nil {
		return fmt.Errorf("GormDeploymentRepo.UpdateDeployment - error updating deployment: %w", err)
	}
	deployment.UpdatedAt = entity.UpdatedAt
	return nil
}

func (r *GormDeploymentRepo) ListDeployments(ctx context.Context, page, limit int) ([]*domain.Deployment, int64, error) {
	var entities []*models.DeploymentModel
	var total int64

	query := r.db.Model(&models.DeploymentModel{}).WithContext(ctx)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("GormDeploymentRepo.ListDeployments - error counting deployments: %w", err)
	}

	if err := query.Scopes(database.Paginate(page, limit)).Find(&entities).Error; err != nil {
		return nil, 0, fmt.Errorf("GormDeploymentRepo.ListDeployments - error listing deployments: %w", err)
	}

	deployments := make([]*domain.Deployment, len(entities))
	for i, entity := range entities {
		deployments[i] = toDomainDeployment(entity)
	}

	return deployments, total, nil
}

func (r *GormDeploymentRepo) ListDeploymentsByDiagramID(ctx context.Context, diagramID uint, page, limit int) ([]*domain.Deployment, int64, error) {
	var entities []*models.DeploymentModel
	var total int64

	query := r.db.Model(&models.DeploymentModel{}).WithContext(ctx).Where("diagram_id = ?", diagramID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("GormDeploymentRepo.ListDeploymentsByDiagramID - error counting deployments: %w", err)
	}

	if err := query.Scopes(database.Paginate(page, limit)).Find(&entities).Error; err != nil {
		return nil, 0, fmt.Errorf("GormDeploymentRepo.ListDeploymentsByDiagramID - error listing deployments: %w", err)
	}

	deployments := make([]*domain.Deployment, len(entities))
	for i, entity := range entities {
		deployments[i] = toDomainDeployment(entity)
	}

	return deployments, total, nil
}
