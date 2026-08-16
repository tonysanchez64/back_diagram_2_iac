package services

import (
	"context"
	"fmt"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
)

type DiagramValidator interface {
	Validate(data *domain.DiagramData) domain.ValidationResult
}

type DiagramRepository interface {
	CreateDiagram(ctx context.Context, diagram *domain.Diagram) error
	GetDiagramByID(ctx context.Context, id string) (*domain.Diagram, error)
	GetDiagramByIDForUpdate(ctx context.Context, id string) (*domain.Diagram, error)
	UpdateDiagram(ctx context.Context, diagram *domain.Diagram) error
	DeleteDiagram(ctx context.Context, id string) error
	ListDiagramsByProjectID(ctx context.Context, projectID uint, page, limit int) ([]*domain.Diagram, int64, error)
}

type DiagramService struct {
	diagramRepo    DiagramRepository
	projectService *ProjectService
	validator DiagramValidator
}

func NewDiagramService(diagramRepo DiagramRepository, projectService *ProjectService, validator DiagramValidator) *DiagramService {
	return &DiagramService{
		diagramRepo:    diagramRepo,
		projectService: projectService,
		validator:      validator,
	}
}

func (s *DiagramService) CreateDiagram(ctx context.Context, diagram *domain.Diagram) (*domain.Diagram, error) {
	// Check if the parent project exists
	projectIDStr := fmt.Sprintf("%d", diagram.ProjectID)
	if _, err := s.projectService.GetProjectByID(ctx, projectIDStr); err != nil {
		return nil, fmt.Errorf("DiagramService.CreateDiagram - parent project with ID %d does not exist: %w", diagram.ProjectID, err)
	}
	if err := s.diagramRepo.CreateDiagram(ctx, diagram); err != nil {
		return nil, fmt.Errorf("DiagramService.CreateDiagram - error creating diagram: %w", err)
	}
	return diagram, nil
}

func (s *DiagramService) GetDiagramByID(ctx context.Context, id string, projectID uint) (*domain.Diagram, error) {
	diagram, err := s.diagramRepo.GetDiagramByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("DiagramService.GetDiagramByID - error getting diagram: %w", err)
	}
	if diagram.ProjectID != projectID {
		return nil, fmt.Errorf("DiagramService.GetDiagramByID - %w: diagram %s does not belong to project %d", domain.ErrAccessDenied, id, projectID)
	}
	return diagram, nil
}

func (s *DiagramService) UpdateDiagramMetadata(ctx context.Context, id uint, projectID uint, name *string) (*domain.Diagram, error) {
	existing, err := s.diagramRepo.GetDiagramByIDForUpdate(ctx, fmt.Sprintf("%d", id))
	if err != nil {
		return nil, fmt.Errorf("DiagramService.UpdateDiagramMetadata - error getting diagram: %w", err)
	}
	if existing.ProjectID != projectID {
		return nil, fmt.Errorf("DiagramService.UpdateDiagramMetadata - %w: diagram %d does not belong to project %d", domain.ErrAccessDenied, id, projectID)
	}
	if !existing.CanEdit() {
		return nil, fmt.Errorf("DiagramService.UpdateDiagramMetadata - %w: cannot edit diagram in status %s", domain.ErrInvalidStatusTransition, existing.Status)
	}
	if name != nil {
		existing.Name = *name
	}
	if err := s.diagramRepo.UpdateDiagram(ctx, existing); err != nil {
		return nil, fmt.Errorf("DiagramService.UpdateDiagramMetadata - error updating diagram: %w", err)
	}

	return existing, nil
}

func (s *DiagramService) DeleteDiagram(ctx context.Context, id string, projectID uint) error {
	diagram, err := s.diagramRepo.GetDiagramByIDForUpdate(ctx, id)
	if err != nil {
		return fmt.Errorf("DiagramService.DeleteDiagram - error getting diagram: %w", err)
	}
	if diagram.ProjectID != projectID {
		return fmt.Errorf("DiagramService.DeleteDiagram - %w: diagram %s does not belong to project %d", domain.ErrAccessDenied, id, projectID)
	}
	if !diagram.CanDelete() {
		return fmt.Errorf("DiagramService.DeleteDiagram - %w: cannot delete diagram in status %s", domain.ErrInvalidStatusTransition, diagram.Status)
	}
	if err := s.diagramRepo.DeleteDiagram(ctx, id); err != nil {
		return fmt.Errorf("DiagramService.DeleteDiagram - error deleting diagram: %w", err)
	}
	return nil
}

func (s *DiagramService) ListDiagramsByProjectID(ctx context.Context, projectID uint, page, limit int) ([]*domain.Diagram, int64, error) {
	diagrams, total, err := s.diagramRepo.ListDiagramsByProjectID(ctx, projectID, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("DiagramService.ListDiagramsByProjectID - error listing diagrams: %w", err)
	}
	return diagrams, total, nil
}

func (s *DiagramService) SaveDiagramData(ctx context.Context, id uint, projectID uint, data *domain.DiagramData) (*domain.Diagram, error) {
	existing, err := s.diagramRepo.GetDiagramByIDForUpdate(ctx, fmt.Sprintf("%d", id))
	if err != nil {
		return nil, fmt.Errorf("DiagramService.SaveDiagramData - error getting diagram: %w", err)
	}
	if existing.ProjectID != projectID {
		return nil, fmt.Errorf("DiagramService.SaveDiagramData - %w: diagram %d does not belong to project %d", domain.ErrAccessDenied, id, projectID)
	}
	if !existing.CanEdit() {
		return nil, fmt.Errorf("DiagramService.SaveDiagramData - %w: cannot edit diagram in status %s", domain.ErrInvalidStatusTransition, existing.Status)
	}
	if err := s.validateGraphIntegrity(data); err != nil {
		return nil, fmt.Errorf("DiagramService.SaveDiagramData - validation error: %w", err)
	}
	if err := existing.TransitionTo(domain.StatusDraft); err != nil {
		return nil, fmt.Errorf("DiagramService.SaveDiagramData - %w: %v", domain.ErrInvalidStatusTransition, err)
	}
	existing.Data = *data
	if err := s.diagramRepo.UpdateDiagram(ctx, existing); err != nil {
		return nil, fmt.Errorf("DiagramService.SaveDiagramData - error updating diagram: %w", err)
	}
	return existing, nil
}

func (s *DiagramService) ValidateDiagramData(ctx context.Context, id uint, projectID uint, data *domain.DiagramData) (*domain.ValidationResult, error) {
	existing, err := s.diagramRepo.GetDiagramByIDForUpdate(ctx, fmt.Sprintf("%d", id))
	if err != nil {
		return nil, fmt.Errorf("DiagramService.ValidateDiagramData - error getting diagram: %w", err)
	}
	if existing.ProjectID != projectID {
		return nil, fmt.Errorf("DiagramService.ValidateDiagramData - %w: diagram %d does not belong to project %d", domain.ErrAccessDenied, id, projectID)
	}

	if err := existing.TransitionTo(domain.StatusValidating); err != nil {
		return nil, fmt.Errorf("DiagramService.ValidateDiagramData - %w: %v", domain.ErrInvalidStatusTransition, err)
	}
	if err := s.diagramRepo.UpdateDiagram(ctx, existing); err != nil {
		return nil, fmt.Errorf("DiagramService.ValidateDiagramData - error persisting validating status: %w", err)
	}

	validationResult := s.validator.Validate(data)
	
	if validationResult.Valid {
		if err := existing.TransitionTo(domain.StatusValidated); err != nil {
			return nil, fmt.Errorf("DiagramService.ValidateDiagramData - %w: %v", domain.ErrInvalidStatusTransition, err)
		}
	} else {
		if err := existing.TransitionTo(domain.StatusFailed); err != nil {
			return nil, fmt.Errorf("DiagramService.ValidateDiagramData - %w: %v", domain.ErrInvalidStatusTransition, err)
		}
	}

	if err := s.diagramRepo.UpdateDiagram(ctx, existing); err != nil {
		return nil, fmt.Errorf("DiagramService.ValidateDiagramData - error updating final diagram status: %w", err)
	}
	return &validationResult, nil
}
	

// validateGraphIntegrity evaluates the visual integrity of diagram connections.
func (s *DiagramService) validateGraphIntegrity(data *domain.DiagramData) error {
	nodeIDs := make(map[string]bool, len(data.Nodes))
	for _, n := range data.Nodes {
		nodeIDs[n.ID] = true
	}

	for _, e := range data.Edges {
		if !nodeIDs[e.SourceID] {
			return fmt.Errorf("validateDiagramData - %w: invalid edge source_id '%s' does not exist in nodes", domain.ErrInvalidData, e.SourceID)
		}
		if !nodeIDs[e.TargetID] {
			return fmt.Errorf("validateDiagramData - %w: invalid edge target_id '%s' does not exist in nodes", domain.ErrInvalidData, e.TargetID)
		}
	}
	return nil
}