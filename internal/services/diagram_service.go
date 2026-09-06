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
	GetByID(ctx context.Context, id uint) (*domain.Diagram, error)
	GetByIDForUpdate(ctx context.Context, id uint) (*domain.Diagram, error)
	Update(ctx context.Context, diagram *domain.Diagram) error
	Delete(ctx context.Context, id uint) error
	ListByProjectID(ctx context.Context, projectID uint, page, limit int) ([]*domain.Diagram, int64, error)
}

type ProjectReader interface {
	GetByID(ctx context.Context, id uint) (*domain.Project, error)
}

type TargetReader interface {
	GetByID(ctx context.Context, id uint) (*domain.Target, error)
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

func (s *DiagramService) Create(ctx context.Context, diagram *domain.Diagram) (*domain.Diagram, error) {
	// Check if the parent project exists
	if s.projectReader != nil {
		if _, err := s.projectReader.GetByID(ctx, diagram.ProjectID); err != nil {
			return nil, fmt.Errorf("DiagramService.Create - parent project with ID %d does not exist: %w", diagram.ProjectID, err)
		}
	}

	// Verify target exists if provided
	if diagram.TargetID != nil && s.targetReader != nil {
		if _, err := s.targetReader.GetByID(ctx, *diagram.TargetID); err != nil {
			return nil, fmt.Errorf("DiagramService.Create - target with ID %d does not exist: %w", *diagram.TargetID, err)
		}
	}

	if err := s.diagramRepo.Create(ctx, diagram); err != nil {
		return nil, fmt.Errorf("DiagramService.Create - error creating diagram: %w", err)
	}
	return diagram, nil
}

func (s *DiagramService) GetByID(ctx context.Context, id uint, projectID uint) (*domain.Diagram, error) {
	diagram, err := s.diagramRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("DiagramService.GetByID - error getting diagram: %w", err)
	}
	if diagram.ProjectID != projectID {
		return nil, fmt.Errorf("DiagramService.GetByID - %w: diagram %d does not belong to project %d", domain.ErrAccessDenied, id, projectID)
	}
	return diagram, nil
}

func (s *DiagramService) UpdateMetadata(ctx context.Context, id uint, projectID uint, name *string, targetID *uint) (*domain.Diagram, error) {
	existing, err := s.diagramRepo.GetByIDForUpdate(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("DiagramService.UpdateMetadata - error getting diagram: %w", err)
	}
	if existing.ProjectID != projectID {
		return nil, fmt.Errorf("DiagramService.UpdateMetadata - %w: diagram %d does not belong to project %d", domain.ErrAccessDenied, id, projectID)
	}

	// Verify target exists if provided
	if targetID != nil && s.targetReader != nil {
		if _, err := s.targetReader.GetByID(ctx, *targetID); err != nil {
			return nil, fmt.Errorf("DiagramService.UpdateMetadata - target with ID %d does not exist: %w", *targetID, err)
		}
	}

	if err := existing.UpdateMetadata(name, targetID); err != nil {
		return nil, fmt.Errorf("DiagramService.UpdateMetadata - %w", err)
	}
	if err := s.diagramRepo.Update(ctx, existing); err != nil {
		return nil, fmt.Errorf("DiagramService.UpdateMetadata - error updating diagram: %w", err)
	}

	return existing, nil
}

func (s *DiagramService) Delete(ctx context.Context, id uint, projectID uint) error {
	diagram, err := s.diagramRepo.GetByIDForUpdate(ctx, id)
	if err != nil {
		return fmt.Errorf("DiagramService.Delete - error getting diagram: %w", err)
	}
	if diagram.ProjectID != projectID {
		return fmt.Errorf("DiagramService.Delete - %w: diagram %d does not belong to project %d", domain.ErrAccessDenied, id, projectID)
	}
	if !diagram.CanDelete() {
		return fmt.Errorf("DiagramService.Delete - %w: cannot delete diagram in status %s", domain.ErrInvalidStatusTransition, diagram.Status)
	}
	if err := s.diagramRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("DiagramService.Delete - error deleting diagram: %w", err)
	}
	return nil
}

func (s *DiagramService) ListByProjectID(ctx context.Context, projectID uint, page, limit int) ([]*domain.Diagram, int64, error) {
	diagrams, total, err := s.diagramRepo.ListByProjectID(ctx, projectID, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("DiagramService.ListByProjectID - error listing diagrams: %w", err)
	}
	return diagrams, total, nil
}

func (s *DiagramService) SaveData(ctx context.Context, id uint, projectID uint, data *domain.DiagramData) (*domain.Diagram, error) {
	existing, err := s.diagramRepo.GetByIDForUpdate(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("DiagramService.SaveData - error getting diagram: %w", err)
	}
	if existing.ProjectID != projectID {
		return nil, fmt.Errorf("DiagramService.SaveData - %w: diagram %d does not belong to project %d", domain.ErrAccessDenied, id, projectID)
	}
	if err := existing.UpdateData(data); err != nil {
		return nil, fmt.Errorf("DiagramService.SaveData - %w", err)
	}
	if err := s.diagramRepo.Update(ctx, existing); err != nil {
		return nil, fmt.Errorf("DiagramService.SaveData - error updating diagram: %w", err)
	}
	return existing, nil
}

func (s *DiagramService) ValidateData(ctx context.Context, id uint, projectID uint, data *domain.DiagramData) (*domain.ValidationResult, error) {
	existing, err := s.diagramRepo.GetByIDForUpdate(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("DiagramService.ValidateData - error getting diagram: %w", err)
	}
	if existing.ProjectID != projectID {
		return nil, fmt.Errorf("DiagramService.ValidateData - %w: diagram %d does not belong to project %d", domain.ErrAccessDenied, id, projectID)
	}

	// 1. Transition to VALIDATING and immediately persist to DB to lock concurrent requests
	if err := existing.TransitionTo(domain.DiagramStatusValidating); err != nil {
		return nil, fmt.Errorf("DiagramService.ValidateData - %w: %v", domain.ErrInvalidStatusTransition, err)
	}
	if err := s.diagramRepo.Update(ctx, existing); err != nil {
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

	if err := s.diagramRepo.Update(ctx, existing); err != nil {
		return nil, fmt.Errorf("DiagramService.ValidateData - error updating final diagram status: %w", err)
	}
	return &validationResult, nil
}