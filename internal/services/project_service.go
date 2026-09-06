package services

import (
	"context"
	"fmt"

	"github.com/tonysanchez64/diagram2iac/internal/domain"
)

type ProjectRepository interface {
	Create(ctx context.Context, project *domain.Project) error
	GetByID(ctx context.Context, id uint) (*domain.Project, error)
	Update(ctx context.Context, project *domain.Project) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context, page, limit int) ([]*domain.Project, int64, error)
}

type ProjectService struct {
	projectRepo ProjectRepository
}

func NewProjectService(projectRepo ProjectRepository) *ProjectService {
	return &ProjectService{
		projectRepo: projectRepo,
	}
}

func (s *ProjectService) Create(ctx context.Context, project *domain.Project) (*domain.Project, error) {
	if err := s.projectRepo.Create(ctx, project); err != nil {
		return nil, fmt.Errorf("ProjectService.Create - error creating project: %w", err)
	}
	return project, nil
}

func (s *ProjectService) GetByID(ctx context.Context, id uint) (*domain.Project, error) {
	project, err := s.projectRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("ProjectService.GetByID - error getting project: %w", err)
	}
	return project, nil
}

func (s *ProjectService) UpdateMetadata(ctx context.Context, id uint, name *string, description *string) (*domain.Project, error) {
	existing, err := s.projectRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("ProjectService.UpdateMetadata - error getting project: %w", err)
	}
	if err := existing.UpdateMetadata(name, description); err != nil {
		return nil, fmt.Errorf("ProjectService.UpdateMetadata - %w", err)
	}

	if err := s.projectRepo.Update(ctx, existing); err != nil {
		return nil, fmt.Errorf("ProjectService.UpdateMetadata - error updating project: %w", err)
	}

	return existing, nil
}

func (s *ProjectService) Delete(ctx context.Context, id uint) error {
	if err := s.projectRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("ProjectService.Delete - error deleting project: %w", err)
	}
	return nil
}

func (s *ProjectService) List(ctx context.Context, page, limit int) ([]*domain.Project, int64, error) {
	projects, total, err := s.projectRepo.List(ctx, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("ProjectService.List - error listing projects: %w", err)
	}
	return projects, total, nil
}
