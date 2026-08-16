package services

import (
	"context"
	"fmt"

	"github.com/tonysanchez64/diagram2iac/internal/domain"
)

type ProjectRepository interface {
	CreateProject(ctx context.Context, project *domain.Project) error
	GetProjectByID(ctx context.Context, id string) (*domain.Project, error)
	UpdateProject(ctx context.Context, project *domain.Project) error
	DeleteProject(ctx context.Context, id string) error
	ListProjects(ctx context.Context, page, limit int) ([]*domain.Project, int64, error)
}

type ProjectService struct {
	projectRepo ProjectRepository
}

func NewProjectService(projectRepo ProjectRepository) *ProjectService {
	return &ProjectService{
		projectRepo: projectRepo,
	}
}

func (s *ProjectService) CreateProject(ctx context.Context, project *domain.Project) (*domain.Project, error) {
	if err := s.projectRepo.CreateProject(ctx, project); err != nil {
		return nil, fmt.Errorf("ProjectService.CreateProject - error creating project: %w", err)
	}
	return project, nil
}

func (s *ProjectService) GetProjectByID(ctx context.Context, id string) (*domain.Project, error) {
	project, err := s.projectRepo.GetProjectByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("ProjectService.GetProjectByID - error getting project: %w", err)
	}
	return project, nil
}

func (s *ProjectService) UpdateProjectMetadata(ctx context.Context, id uint, name *string, description *string) (*domain.Project, error) {
	existing, err := s.projectRepo.GetProjectByID(ctx, fmt.Sprintf("%d", id))
	if err != nil {
		return nil, fmt.Errorf("ProjectService.UpdateProjectMetadata - error getting project: %w", err)
	}
	if err := existing.UpdateMetadata(name, description); err != nil {
		return nil, fmt.Errorf("ProjectService.UpdateProjectMetadata - %w", err)
	}

	if err := s.projectRepo.UpdateProject(ctx, existing); err != nil {
		return nil, fmt.Errorf("ProjectService.UpdateProjectMetadata - error updating project: %w", err)
	}

	return existing, nil
}

func (s *ProjectService) DeleteProject(ctx context.Context, id string) error {
	if err := s.projectRepo.DeleteProject(ctx, id); err != nil {
		return fmt.Errorf("ProjectService.DeleteProject - error deleting project: %w", err)
	}
	return nil
}

func (s *ProjectService) ListProjects(ctx context.Context, page, limit int) ([]*domain.Project, int64, error) {
	projects, total, err := s.projectRepo.ListProjects(ctx, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("ProjectService.ListProjects - error listing projects: %w", err)
	}
	return projects, total, nil
}
