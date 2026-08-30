package services

import (
	"context"
	"fmt"

	"github.com/tonysanchez64/diagram2iac/internal/domain"
)

type TargetRepository interface {
	CreateTarget(ctx context.Context, target *domain.Target) error
	GetTargetByID(ctx context.Context, id string) (*domain.Target, error)
	GetTargetByIDForUpdate(ctx context.Context, id string) (*domain.Target, error)
	UpdateTarget(ctx context.Context, target *domain.Target) error
	DeleteTarget(ctx context.Context, id string) error
	ListTargets(ctx context.Context, page, limit int) ([]*domain.Target, int64, error)
}

type TargetService struct {
	targetRepo TargetRepository
}

func NewTargetService(targetRepo TargetRepository) *TargetService {
	return &TargetService{
		targetRepo: targetRepo,
	}
}

func (s *TargetService) CreateTarget(ctx context.Context, target *domain.Target) (*domain.Target, error) {
	if target == nil {
		return nil, fmt.Errorf("TargetService.CreateTarget - %w: target cannot be nil", domain.ErrInvalidData)
	}

	if err := target.Validate(); err != nil {
		return nil, fmt.Errorf("TargetService.CreateTarget - %w", err)
	}

	if err := s.targetRepo.CreateTarget(ctx, target); err != nil {
		return nil, fmt.Errorf("TargetService.CreateTarget - error creating target: %w", err)
	}

	return target, nil
}

func (s *TargetService) GetTargetByID(ctx context.Context, id string) (*domain.Target, error) {
	target, err := s.targetRepo.GetTargetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("TargetService.GetTargetByID - %w", err)
	}
	return target, nil
}

func (s *TargetService) UpdateTarget(ctx context.Context, id string, name *string) (*domain.Target, error) {
	target, err := s.targetRepo.GetTargetByIDForUpdate(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("TargetService.UpdateTarget - error retrieving target: %w", err)
	}

	if err := target.Update(name); err != nil {
		return nil, fmt.Errorf("TargetService.UpdateTarget - %w", err)
	}

	if err := s.targetRepo.UpdateTarget(ctx, target); err != nil {
		return nil, fmt.Errorf("TargetService.UpdateTarget - error updating target: %w", err)
	}

	return target, nil
}

func (s *TargetService) RotateCredentials(ctx context.Context, id string, creds domain.Credentials) (*domain.Target, error) {
	target, err := s.targetRepo.GetTargetByIDForUpdate(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("TargetService.RotateCredentials - error retrieving target: %w", err)
	}

	if err := target.RotateCredentials(creds); err != nil {
		return nil, fmt.Errorf("TargetService.RotateCredentials - %w", err)
	}

	if err := s.targetRepo.UpdateTarget(ctx, target); err != nil {
		return nil, fmt.Errorf("TargetService.RotateCredentials - error updating target credentials: %w", err)
	}

	return target, nil
}

func (s *TargetService) DeleteTarget(ctx context.Context, id string) error {
	if err := s.targetRepo.DeleteTarget(ctx, id); err != nil {
		return fmt.Errorf("TargetService.DeleteTarget - %w", err)
	}
	return nil
}

func (s *TargetService) ListTargets(ctx context.Context, page, limit int) ([]*domain.Target, int64, error) {
	targets, total, err := s.targetRepo.ListTargets(ctx, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("TargetService.ListTargets - %w", err)
	}
	return targets, total, nil
}
