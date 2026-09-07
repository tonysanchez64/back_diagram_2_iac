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
	Create(ctx context.Context, diagram *domain.Diagram) error
	GetByID(ctx context.Context, id uint, projectID uint) (*domain.Diagram, error)
	GetByIDForUpdate(ctx context.Context, id uint, projectID uint) (*domain.Diagram, error)
	Update(ctx context.Context, diagram *domain.Diagram, projectID uint) error
	Delete(ctx context.Context, id uint, projectID uint) error
	ListByProjectID(ctx context.Context, projectID uint, page, limit int) ([]*domain.Diagram, int64, error)
}

type ProjectReader interface {
	GetByID(ctx context.Context, id uint, userID string) (*domain.Project, error)
}

type TargetReader interface {
	GetByID(ctx context.Context, id uint, userID string) (*domain.Target, error)
}

type DiagramService struct {
	diagramRepo   DiagramRepository
	projectReader ProjectReader
	targetReader  TargetReader
	validator     DiagramValidator
}

func NewDiagramService(diagramRepo DiagramRepository, projectReader ProjectReader, targetReader TargetReader, validator DiagramValidator) *DiagramService {
	return &DiagramService{
		diagramRepo:   diagramRepo,
		projectReader: projectReader,
		targetReader:  targetReader,
		validator:     validator,
	}
}

func (s *DiagramService) Create(ctx context.Context, diagram *domain.Diagram, userID string) (*domain.Diagram, error) {
	// Check if the parent project exists and belongs to the authenticated user
	if s.projectReader != nil {
		if _, err := s.projectReader.GetByID(ctx, diagram.ProjectID, userID); err != nil {
			return nil, fmt.Errorf("DiagramService.Create - parent project with ID %d does not exist or access denied: %w", diagram.ProjectID, err)
		}
	}

	// Verify target exists if provided
	if diagram.TargetID != nil && s.targetReader != nil {
		if _, err := s.targetReader.GetByID(ctx, *diagram.TargetID, userID); err != nil {
			return nil, fmt.Errorf("DiagramService.Create - target with ID %d does not exist or access denied: %w", *diagram.TargetID, err)
		}
	}

	if err := s.diagramRepo.Create(ctx, diagram); err != nil {
		return nil, fmt.Errorf("DiagramService.Create - error creating diagram: %w", err)
	}
	return diagram, nil
}

func (s *DiagramService) GetByID(ctx context.Context, id uint, projectID uint, userID string) (*domain.Diagram, error) {
	if s.projectReader != nil {
		if _, err := s.projectReader.GetByID(ctx, projectID, userID); err != nil {
			return nil, fmt.Errorf("DiagramService.GetByID - parent project not found: %w", err)
		}
	}

	diagram, err := s.diagramRepo.GetByID(ctx, id, projectID)
	if err != nil {
		return nil, fmt.Errorf("DiagramService.GetByID - error getting diagram: %w", err)
	}
	return diagram, nil
}

// TransitionStatus applies and persists a deployment lifecycle transition.
func (s *DiagramService) TransitionStatus(ctx context.Context, id uint, projectID uint, userID string, next domain.DiagramStatus) (*domain.Diagram, error) {
	if s.projectReader != nil {
		if _, err := s.projectReader.GetByID(ctx, projectID, userID); err != nil {
			return nil, fmt.Errorf("DiagramService.TransitionStatus - parent project not found: %w", err)
		}
	}

	diagram, err := s.diagramRepo.GetByIDForUpdate(ctx, id, projectID)
	if err != nil {
		return nil, fmt.Errorf("DiagramService.TransitionStatus - error getting diagram: %w", err)
	}
	if err := diagram.TransitionTo(next); err != nil {
		return nil, fmt.Errorf("DiagramService.TransitionStatus - %w", err)
	}
	if err := s.diagramRepo.Update(ctx, diagram, projectID); err != nil {
		return nil, fmt.Errorf("DiagramService.TransitionStatus - error updating diagram status: %w", err)
	}

	return diagram, nil
}

func (s *DiagramService) UpdateMetadata(ctx context.Context, id uint, projectID uint, userID string, name *string, targetID *uint) (*domain.Diagram, error) {
	if s.projectReader != nil {
		if _, err := s.projectReader.GetByID(ctx, projectID, userID); err != nil {
			return nil, fmt.Errorf("DiagramService.UpdateMetadata - parent project not found: %w", err)
		}
	}

	existing, err := s.diagramRepo.GetByIDForUpdate(ctx, id, projectID)
	if err != nil {
		return nil, fmt.Errorf("DiagramService.UpdateMetadata - error getting diagram: %w", err)
	}

	// Verify target exists if provided
	if targetID != nil && s.targetReader != nil {
		if _, err := s.targetReader.GetByID(ctx, *targetID, userID); err != nil {
			return nil, fmt.Errorf("DiagramService.UpdateMetadata - target with ID %d does not exist or access denied: %w", *targetID, err)
		}
	}

	if err := existing.UpdateMetadata(name, targetID); err != nil {
		return nil, fmt.Errorf("DiagramService.UpdateMetadata - %w", err)
	}
	if err := s.diagramRepo.Update(ctx, existing, projectID); err != nil {
		return nil, fmt.Errorf("DiagramService.UpdateMetadata - error updating diagram: %w", err)
	}

	return existing, nil
}

func (s *DiagramService) Delete(ctx context.Context, id uint, projectID uint, userID string) error {
	if s.projectReader != nil {
		if _, err := s.projectReader.GetByID(ctx, projectID, userID); err != nil {
			return fmt.Errorf("DiagramService.Delete - parent project not found: %w", err)
		}
	}

	diagram, err := s.diagramRepo.GetByIDForUpdate(ctx, id, projectID)
	if err != nil {
		return fmt.Errorf("DiagramService.Delete - error getting diagram: %w", err)
	}
	if !diagram.CanDelete() {
		return fmt.Errorf("DiagramService.Delete - %w: cannot delete diagram in status %s", domain.ErrInvalidStatusTransition, diagram.Status)
	}
	if err := s.diagramRepo.Delete(ctx, id, projectID); err != nil {
		return fmt.Errorf("DiagramService.Delete - error deleting diagram: %w", err)
	}
	return nil
}

func (s *DiagramService) ListByProjectID(ctx context.Context, projectID uint, userID string, page, limit int) ([]*domain.Diagram, int64, error) {
	if s.projectReader != nil {
		if _, err := s.projectReader.GetByID(ctx, projectID, userID); err != nil {
			return nil, 0, fmt.Errorf("DiagramService.ListByProjectID - parent project not found: %w", err)
		}
	}

	diagrams, total, err := s.diagramRepo.ListByProjectID(ctx, projectID, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("DiagramService.ListByProjectID - error listing diagrams: %w", err)
	}
	return diagrams, total, nil
}

func (s *DiagramService) SaveData(ctx context.Context, id uint, projectID uint, userID string, data *domain.DiagramData) (*domain.Diagram, error) {
	if s.projectReader != nil {
		if _, err := s.projectReader.GetByID(ctx, projectID, userID); err != nil {
			return nil, fmt.Errorf("DiagramService.SaveData - parent project not found: %w", err)
		}
	}

	existing, err := s.diagramRepo.GetByIDForUpdate(ctx, id, projectID)
	if err != nil {
		return nil, fmt.Errorf("DiagramService.SaveData - error getting diagram: %w", err)
	}
	if err := existing.UpdateData(data); err != nil {
		return nil, fmt.Errorf("DiagramService.SaveData - %w", err)
	}
	if err := s.diagramRepo.Update(ctx, existing, projectID); err != nil {
		return nil, fmt.Errorf("DiagramService.SaveData - error updating diagram: %w", err)
	}
	return existing, nil
}

func (s *DiagramService) ValidateData(ctx context.Context, id uint, projectID uint, userID string, data *domain.DiagramData) (*domain.ValidationResult, error) {
	if s.projectReader != nil {
		if _, err := s.projectReader.GetByID(ctx, projectID, userID); err != nil {
			return nil, fmt.Errorf("DiagramService.ValidateData - parent project not found: %w", err)
		}
	}

	existing, err := s.diagramRepo.GetByIDForUpdate(ctx, id, projectID)
	if err != nil {
		return nil, fmt.Errorf("DiagramService.ValidateData - error getting diagram: %w", err)
	}

	// 1. Transition to VALIDATING and immediately persist to DB to lock concurrent requests
	if err := existing.TransitionTo(domain.DiagramStatusValidating); err != nil {
		return nil, fmt.Errorf("DiagramService.ValidateData - %w: %v", domain.ErrInvalidStatusTransition, err)
	}
	if err := s.diagramRepo.Update(ctx, existing, projectID); err != nil {
		return nil, fmt.Errorf("DiagramService.ValidateData - error persisting validating status: %w", err)
	}

	// 2. Execute validation
	validationResult := s.validator.Validate(data)

	// 3. Transition to final status (VALIDATED or FAILED) and persist
	if validationResult.Valid {
		if err := existing.TransitionTo(domain.DiagramStatusValidated); err != nil {
			return nil, fmt.Errorf("DiagramService.ValidateData - %w: %v", domain.ErrInvalidStatusTransition, err)
		}
	} else {
		if err := existing.TransitionTo(domain.DiagramStatusFailed); err != nil {
			return nil, fmt.Errorf("DiagramService.ValidateData - %w: %v", domain.ErrInvalidStatusTransition, err)
		}
	}

	if err := s.diagramRepo.Update(ctx, existing, projectID); err != nil {
		return nil, fmt.Errorf("DiagramService.ValidateData - error updating final diagram status: %w", err)
	}
	return &validationResult, nil
}
