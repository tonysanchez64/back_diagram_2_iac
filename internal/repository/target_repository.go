package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/tonysanchez64/diagram2iac/internal/crypto"
	"github.com/tonysanchez64/diagram2iac/internal/database"
	"github.com/tonysanchez64/diagram2iac/internal/database/models"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"gorm.io/gorm"
)

type GormTargetRepo struct {
	db        *gorm.DB
	encryptor crypto.Encryptor
}

func NewGormTargetRepo(db *gorm.DB, encryptor crypto.Encryptor) *GormTargetRepo {
	return &GormTargetRepo{
		db:        db,
		encryptor: encryptor,
	}
}

func (r *GormTargetRepo) Create(ctx context.Context, target *domain.Target) error {
	entity, err := toEntityTarget(target, r.encryptor)
	if err != nil {
		return fmt.Errorf("GormTargetRepo.Create - error preparing target: %w", err)
	}
	if err := r.db.WithContext(ctx).Create(entity).Error; err != nil {
		return fmt.Errorf("GormTargetRepo.Create - error creating target: %w", err)
	}
	target.ID = entity.ID
	target.CreatedAt = entity.CreatedAt
	target.UpdatedAt = entity.UpdatedAt
	return nil
}

func (r *GormTargetRepo) GetByID(ctx context.Context, id uint, userID string) (*domain.Target, error) {
	var entity models.TargetModel
	if err := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).First(&entity).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("GormTargetRepo.GetByID - %w: %d", domain.ErrNotFound, id)
		}
		return nil, fmt.Errorf("GormTargetRepo.GetByID - error getting target: %w", err)
	}
	target, err := toDomainTarget(&entity, r.encryptor)
	if err != nil {
		return nil, fmt.Errorf("GormTargetRepo.GetByID - error mapping target: %w", err)
	}
	return target, nil
}

func (r *GormTargetRepo) Update(ctx context.Context, target *domain.Target, userID string) error {
	entity, err := toEntityTarget(target, r.encryptor)
	if err != nil {
		return fmt.Errorf("GormTargetRepo.Update - error preparing target: %w", err)
	}
	result := r.db.WithContext(ctx).Model(&models.TargetModel{}).
		Where("id = ? AND user_id = ?", target.ID, userID).
		Updates(map[string]interface{}{
			"name":        entity.Name,
			"credentials": entity.Credentials,
		})
	if result.Error != nil {
		return fmt.Errorf("GormTargetRepo.Update - error updating target: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("GormTargetRepo.Update - %w: %d", domain.ErrNotFound, target.ID)
	}
	return nil
}

func (r *GormTargetRepo) Delete(ctx context.Context, id uint, userID string) error {
	result := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).Delete(&models.TargetModel{})
	if result.Error != nil {
		return fmt.Errorf("GormTargetRepo.Delete - error deleting target: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("GormTargetRepo.Delete - %w: %d", domain.ErrNotFound, id)
	}
	return nil
}

func (r *GormTargetRepo) List(ctx context.Context, userID string, page, limit int) ([]*domain.Target, int64, error) {
	var entities []models.TargetModel
	var total int64

	query := r.db.WithContext(ctx).Model(&models.TargetModel{}).Where("user_id = ?", userID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("GormTargetRepo.List - error counting targets: %w", err)
	}

	if err := query.Scopes(database.Paginate(page, limit)).Find(&entities).Error; err != nil {
		return nil, 0, fmt.Errorf("GormTargetRepo.List - error listing targets: %w", err)
	}

	targets := make([]*domain.Target, len(entities))
	for i, e := range entities {
		target, err := toDomainTarget(&e, r.encryptor)
		if err != nil {
			return nil, 0, fmt.Errorf("GormTargetRepo.List - error mapping target: %w", err)
		}
		targets[i] = target
	}

	return targets, total, nil
}
