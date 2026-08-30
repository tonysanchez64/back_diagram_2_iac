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

type GormTargetRepo struct {
	db *gorm.DB
}

func NewGormTargetRepo(db *gorm.DB) *GormTargetRepo {
	return &GormTargetRepo{
		db: db,
	}
}

func (r *GormTargetRepo) CreateTarget(ctx context.Context, target *domain.Target) error {
	entity := toEntityTarget(target)
	if err := r.db.WithContext(ctx).Create(entity).Error; err != nil {
		return fmt.Errorf("GormTargetRepo.CreateTarget - error creating target: %w", err)
	}
	return nil
}

func (r *GormTargetRepo) GetTargetByID(ctx context.Context, id string) (*domain.Target, error) {
	var entity models.TargetModel
	if err := r.db.WithContext(ctx).First(&entity, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("GormTargetRepo.GetTargetByID - %w: %s", domain.ErrNotFound, id)
		}
		return nil, fmt.Errorf("GormTargetRepo.GetTargetByID - error getting target: %w", err)
	}
	target, err := toDomainTarget(&entity)
	if err != nil {
		return nil, fmt.Errorf("GormTargetRepo.GetTargetByID - error mapping target: %w", err)
	}
	return target, nil
}

func (r *GormTargetRepo) GetTargetByIDForUpdate(ctx context.Context, id string) (*domain.Target, error) {
	var entity models.TargetModel
	if err := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).First(&entity, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("GormTargetRepo.GetTargetByIDForUpdate - %w: %s", domain.ErrNotFound, id)
		}
		return nil, fmt.Errorf("GormTargetRepo.GetTargetByIDForUpdate - error getting target for update: %w", err)
	}
	target, err := toDomainTarget(&entity)
	if err != nil {
		return nil, fmt.Errorf("GormTargetRepo.GetTargetByIDForUpdate - error mapping target: %w", err)
	}
	return target, nil
}

func (r *GormTargetRepo) UpdateTarget(ctx context.Context, target *domain.Target) error {
	entity := toEntityTarget(target)
	if err := r.db.WithContext(ctx).Save(entity).Error; err != nil {
		return fmt.Errorf("GormTargetRepo.UpdateTarget - error updating target: %w", err)
	}
	return nil
}

func (r *GormTargetRepo) DeleteTarget(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&models.TargetModel{}, id)
	if result.Error != nil {
		return fmt.Errorf("GormTargetRepo.DeleteTarget - error deleting target: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("GormTargetRepo.DeleteTarget - %w: %s", domain.ErrNotFound, id)
	}
	return nil
}

func (r *GormTargetRepo) ListTargets(ctx context.Context, page, limit int) ([]*domain.Target, int64, error) {
	var entities []models.TargetModel
	var total int64

	if err := r.db.WithContext(ctx).Model(&models.TargetModel{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("GormTargetRepo.ListTargets - error counting targets: %w", err)
	}

	if err := r.db.WithContext(ctx).Scopes(database.Paginate(page, limit)).Find(&entities).Error; err != nil {
		return nil, 0, fmt.Errorf("GormTargetRepo.ListTargets - error listing targets: %w", err)
	}

	targets := make([]*domain.Target, len(entities))
	for i, e := range entities {
		target, err := toDomainTarget(&e)
		if err != nil {
			return nil, 0, fmt.Errorf("GormTargetRepo.ListTargets - error mapping target: %w", err)
		}
		targets[i] = target
	}

	return targets, total, nil
}
