package services

import (
	"context"
	"fmt"

	"github.com/tonysanchez64/diagram2iac/internal/domain"
)

type TargetRepository interface {
	Create(ctx context.Context, target *domain.Target) error
	GetByID(ctx context.Context, id uint, userID string) (*domain.Target, error)
	Update(ctx context.Context, target *domain.Target, userID string) error
	Delete(ctx context.Context, id uint, userID string) error
	List(ctx context.Context, userID string, page, limit int) ([]*domain.Target, int64, error)
}

type TargetService struct {
	targetRepo TargetRepository
}

func NewTargetService(targetRepo TargetRepository) *TargetService {
	return &TargetService{
		targetRepo: targetRepo,
	}
}

func (s *TargetService) Create(ctx context.Context, target *domain.Target) (*domain.Target, error) {
	if target == nil {
		return nil, fmt.Errorf("TargetService.Create - %w: target cannot be nil", domain.ErrInvalidData)
	}

	if err := target.Validate(); err != nil {
		return nil, fmt.Errorf("TargetService.Create - %w", err)
	}

	if err := s.targetRepo.Create(ctx, target); err != nil {
		return nil, fmt.Errorf("TargetService.Create - error creating target: %w", err)
	}

	return target, nil
}

func (s *TargetService) GetByID(ctx context.Context, id uint, userID string) (*domain.Target, error) {
	target, err := s.targetRepo.GetByID(ctx, id, userID)
	if err != nil {
		return nil, fmt.Errorf("TargetService.GetByID - %w", err)
	}
	return target, nil
}

func (s *TargetService) Update(ctx context.Context, id uint, userID string, name *string) (*domain.Target, error) {
	target, err := s.targetRepo.GetByID(ctx, id, userID)
	if err != nil {
		return nil, fmt.Errorf("TargetService.Update - error retrieving target: %w", err)
	}

	if err := target.Update(name); err != nil {
		return nil, fmt.Errorf("TargetService.Update - %w", err)
	}

	if err := s.targetRepo.Update(ctx, target, userID); err != nil {
		return nil, fmt.Errorf("TargetService.Update - error updating target: %w", err)
	}

	return target, nil
}

func (s *TargetService) RotateCredentials(ctx context.Context, id uint, userID string, creds domain.Credentials) (*domain.Target, error) {
	target, err := s.targetRepo.GetByID(ctx, id, userID)
	if err != nil {
		return nil, fmt.Errorf("TargetService.RotateCredentials - error retrieving target: %w", err)
	}

	if err := target.RotateCredentials(creds); err != nil {
		return nil, fmt.Errorf("TargetService.RotateCredentials - %w", err)
	}

	if err := s.targetRepo.Update(ctx, target, userID); err != nil {
		return nil, fmt.Errorf("TargetService.RotateCredentials - error updating target credentials: %w", err)
	}

	return target, nil
}

func (s *TargetService) Delete(ctx context.Context, id uint, userID string) error {
	if err := s.targetRepo.Delete(ctx, id, userID); err != nil {
		return fmt.Errorf("TargetService.Delete - %w", err)
	}
	return nil
}

func (s *TargetService) List(ctx context.Context, userID string, page, limit int) ([]*domain.Target, int64, error) {
	targets, total, err := s.targetRepo.List(ctx, userID, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("TargetService.List - %w", err)
	}
	return targets, total, nil
}
