package services

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/tonysanchez64/diagram2iac/internal/domain"
)

type DeploymentRepository interface {
	CreateDeployment(ctx context.Context, deployment *domain.Deployment) error
	GetDeploymentByID(ctx context.Context, id uint) (*domain.Deployment, error)
	UpdateStatus(ctx context.Context, id uint, status domain.DeploymentStatus, reason string) error
	UpdateExecutionDetails(ctx context.Context, id uint, providerID string, status domain.DeploymentStatus, reason string) error
	ListDeployments(ctx context.Context, page, limit int) ([]*domain.Deployment, int64, error)
	ListDeploymentsByDiagramID(ctx context.Context, diagramID uint, page, limit int) ([]*domain.Deployment, int64, error)
}

type Deployer interface {
	Deploy(ctx context.Context, diagram *domain.Diagram, target *domain.Target) (string, error)
	Status(ctx context.Context, ProviderID string, target *domain.Target) (domain.DeploymentStatus, error)
	Destroy(ctx context.Context, ProviderID string, diagram *domain.Diagram, target *domain.Target) error
	Logs(ctx context.Context, ProviderID string, target *domain.Target) ([]domain.LogEntry, error)
	Cancel(ctx context.Context, ProviderID string, target *domain.Target) error
}

type DeployerFactory interface {
	GetDeployer(provider domain.Provider) (Deployer, error)
}

type DeploymentService struct {
	deploymentRepo  DeploymentRepository
	deployerFactory DeployerFactory
	diagramService  *DiagramService
	targetService   *TargetService
	logger          *slog.Logger
}

func NewDeploymentService(deploymentRepo DeploymentRepository, deployerFactory DeployerFactory, diagramService *DiagramService, targetService *TargetService, logger *slog.Logger) *DeploymentService {
	return &DeploymentService{
		deploymentRepo:  deploymentRepo,
		deployerFactory: deployerFactory,
		diagramService:  diagramService,
		targetService:   targetService,
		logger:          logger,
	}
}

func (s *DeploymentService) Deploy(ctx context.Context, diagramID, targetID, projectID uint) (*domain.Deployment, error) {
	
	deployment := domain.NewDeployment(diagramID, targetID)
	if err := s.deploymentRepo.CreateDeployment(ctx, deployment); err != nil {
        return nil, err
    }

	go func() {
		s.executeDeploymentProcess(context.Background(), deployment.ID, projectID)
	}()
	
	return deployment, nil
}

func (s *DeploymentService) Cancel(ctx context.Context, deploymentID, projectID, diagramID uint) error {
	dep, err := s.GetDeploymentByID(ctx, deploymentID, projectID, diagramID)
	if err != nil {
		return fmt.Errorf("DeploymentService.Cancel - error getting deployment: %w", err)
	}
	if dep.Status != domain.DeploymentStatusPending && dep.Status != domain.DeploymentStatusRunning {
		return fmt.Errorf("DeploymentService.Cancel - %w: cannot cancel deployment with status %s", domain.ErrInvalidData, dep.Status)
	}

	target, err := s.targetService.GetTargetByID(ctx, dep.TargetID)
	if err != nil {
		return fmt.Errorf("DeploymentService.Cancel - error getting target: %w", err)
	}

	deployer, err := s.deployerFactory.GetDeployer(target.Provider)
	if err != nil {
		return fmt.Errorf("DeploymentService.Cancel - error getting deployer: %w", err)
	}

	err = deployer.Cancel(ctx, dep.ProviderID, target)
	if err != nil {
		return fmt.Errorf("DeploymentService.Cancel - error cancelling deployment: %w", err)
	}

	err = s.deploymentRepo.UpdateStatus(ctx, deploymentID, domain.DeploymentStatusCancelled, "Canceled by user")
	if err != nil {
		return fmt.Errorf("DeploymentService.Cancel - error updating status: %w", err)
	}
	return nil
}

func (s *DeploymentService) SyncStatus(ctx context.Context, deploymentID, projectID, diagramID uint) (*domain.Deployment, error) {
	dep, err := s.GetDeploymentByID(ctx, deploymentID, projectID, diagramID)
	if err != nil {
		return nil, fmt.Errorf("DeploymentService.SyncStatus - error getting deployment: %w", err)
	}
	
	if dep.Status == domain.DeploymentStatusSuccess || dep.Status == domain.DeploymentStatusFailed || dep.Status == domain.DeploymentStatusCancelled {
		return dep, nil
	}

	target, err := s.targetService.GetTargetByID(ctx, dep.TargetID)
	if err != nil {
		return nil, fmt.Errorf("DeploymentService.SyncStatus - error getting target: %w", err)
	}

	deployer, err := s.deployerFactory.GetDeployer(target.Provider)
	if err != nil {
		return nil, fmt.Errorf("DeploymentService.SyncStatus - error getting deployer: %w", err)
	}

	providerStatus, err := deployer.Status(ctx, dep.ProviderID, target)
	if err != nil {
		return nil, fmt.Errorf("DeploymentService.SyncStatus - error getting status: %w", err)
	}

	if providerStatus != dep.Status {
		if err = dep.TransitionTo(providerStatus); err != nil {
			return nil, fmt.Errorf("DeploymentService.SyncStatus - error transitioning status: %w", err)
		}
		if err = s.deploymentRepo.UpdateStatus(ctx, deploymentID, dep.Status, ""); err != nil {
			return nil, fmt.Errorf("DeploymentService.SyncStatus - error updating status: %w", err)
		}
	}

	return dep, nil
}

func (s *DeploymentService) Destroy(ctx context.Context, deploymentID, projectID, diagramID uint) (*domain.Deployment, error) {
	dep, err := s.GetDeploymentByID(ctx, deploymentID, projectID, diagramID)
	if err != nil {
		return nil, fmt.Errorf("DeploymentService.Destroy - error getting deployment: %w", err)
	}
	if dep.Status == domain.DeploymentStatusDestroyed || dep.Status == domain.DeploymentStatusFailed || dep.Status == domain.DeploymentStatusCancelled {
		return dep, nil
	}

	if err := dep.TransitionTo(domain.DeploymentStatusPending); err != nil {
		return nil, fmt.Errorf("DeploymentService.Destroy - error transitioning status: %w", err)
	}
	if err := s.deploymentRepo.UpdateStatus(ctx, dep.ID, dep.Status, "Destroy requested"); err != nil {
		return nil, fmt.Errorf("DeploymentService.Destroy - error updating status: %w", err)
	}

	go func() {
		s.executeDestroyProcess(context.Background(), dep, projectID)
	}()

	return dep, nil
}

func (s *DeploymentService) Logs(ctx context.Context, deploymentID, projectID, diagramID uint) ([]domain.LogEntry, error) {
	dep, err := s.GetDeploymentByID(ctx, deploymentID, projectID, diagramID)
	if err != nil {
		return nil, fmt.Errorf("DeploymentService.Logs - error getting deployment: %w", err)
	}

	if dep.Status == domain.DeploymentStatusPending {
		return []domain.LogEntry{}, nil
	}

	if dep.Status == domain.DeploymentStatusFailed && dep.StatusReason != "" {
		return []domain.LogEntry{
			{Message: fmt.Sprintf("Deployment failed: %s", dep.StatusReason)},
		}, nil
	}

	target, err := s.targetService.GetTargetByID(ctx, dep.TargetID)
	if err != nil {
		return nil, fmt.Errorf("DeploymentService.Logs - error getting target: %w", err)
	}

	deployer, err := s.deployerFactory.GetDeployer(target.Provider)
	if err != nil {
		return nil, fmt.Errorf("DeploymentService.Logs - error getting deployer: %w", err)
	}

	logs, err := deployer.Logs(ctx, dep.ProviderID, target)
	if err != nil {
		return nil, fmt.Errorf("DeploymentService.Logs - error getting logs: %w", err)
	}
	return logs, nil
}

func (s *DeploymentService) GetDeploymentByID(ctx context.Context, id uint, projectID, diagramID uint) (*domain.Deployment, error) {
	_, err := s.diagramService.GetDiagramByID(ctx, diagramID, projectID)
	if err != nil {
		return nil, fmt.Errorf("DeploymentService.GetDeploymentByID - error getting diagram: %w", err)
	}
	deployment, err := s.deploymentRepo.GetDeploymentByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("DeploymentService.GetDeploymentByID - error getting deployment: %w", err)
	}
	if diagramID != 0 && deployment.DiagramID != diagramID {
		return nil, fmt.Errorf("DeploymentService.GetDeploymentByID - %w: deployment %d does not belong to diagram %d", domain.ErrAccessDenied, id, diagramID)
	}
	return deployment, nil
}

func (s *DeploymentService) ListDeploymentsByDiagramID(ctx context.Context, projectID, diagramID uint, page, limit int) ([]*domain.Deployment, int64, error) {
	_, err := s.diagramService.GetDiagramByID(ctx, diagramID, projectID)
	if err != nil {
		return nil, 0, fmt.Errorf("DeploymentService.ListDeploymentsByDiagramID - error listing deployments: %w", err)
	}
	deployments, total, err := s.deploymentRepo.ListDeploymentsByDiagramID(ctx, diagramID, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("DeploymentService.ListDeploymentsByDiagramID - error listing deployments: %w", err)
	}
	return deployments, total, nil
}

func (s *DeploymentService) executeDeploymentProcess(ctx context.Context, deploymentID, projectID uint) {
    dep, err := s.deploymentRepo.GetDeploymentByID(ctx, deploymentID)
    if err != nil {
        s.failDeployment(ctx, deploymentID, fmt.Errorf("DeploymentService.Deploy - error getting deployment: %w", err).Error())
		return
    }

    diagram, err := s.diagramService.GetDiagramByID(ctx, dep.DiagramID, projectID)
	if err != nil {
		s.failDeployment(ctx, deploymentID, fmt.Errorf("DeploymentService.Deploy - error getting diagram: %w", err).Error())
		return
	}

	target, err := s.targetService.GetTargetByID(ctx, dep.TargetID)
	if err != nil {
		s.failDeployment(ctx, deploymentID, fmt.Errorf("DeploymentService.Deploy - error getting target: %w", err).Error())
		return
	}

    deployer, err := s.deployerFactory.GetDeployer(target.Provider)
    if err != nil {
        s.failDeployment(ctx, deploymentID, fmt.Errorf("DeploymentService.Deploy - error getting deployer: %w", err).Error())
		return
    }

    providerID, err := deployer.Deploy(ctx, diagram, target)
    if err != nil {
        s.failDeployment(ctx, deploymentID, fmt.Errorf("DeploymentService.Deploy - error deploying: %w", err).Error())
		return
    }

	err = s.deploymentRepo.UpdateExecutionDetails(ctx, dep.ID, providerID, domain.DeploymentStatusRunning, "Infrastructure deploying")
    if err != nil {
        s.logger.Error("DeploymentService.Deploy - error updating status",
			slog.Uint64("deployment_id", uint64(deploymentID)),
			slog.String("error", err.Error()),
		)
		return
    }
}

func (s *DeploymentService) executeDestroyProcess(ctx context.Context, dep *domain.Deployment, projectID uint) {
	diagram, err := s.diagramService.GetDiagramByID(ctx, dep.DiagramID, projectID)
	if err != nil {
		s.failDeployment(ctx, dep.ID, fmt.Errorf("DeploymentService.Destroy - error getting diagram: %w", err).Error())
		return
	}

	target, err := s.targetService.GetTargetByID(ctx, dep.TargetID)
	if err != nil {
		s.failDeployment(ctx, dep.ID, fmt.Errorf("DeploymentService.Destroy - error getting target: %w", err).Error())
		return
	}

    deployer, err := s.deployerFactory.GetDeployer(target.Provider)
    if err != nil {
        s.failDeployment(ctx, dep.ID, fmt.Errorf("DeploymentService.Destroy - error getting deployer: %w", err).Error())
		return
    }

    err = deployer.Destroy(ctx, dep.ProviderID, diagram, target)
    if err != nil {
        s.failDeployment(ctx, dep.ID, fmt.Errorf("DeploymentService.Destroy - error destroying: %w", err).Error())
		return
    }

	err = s.deploymentRepo.UpdateStatus(ctx, dep.ID, domain.DeploymentStatusDestroying, "Infrastructure destroying")
    if err != nil {
        s.logger.Error("DeploymentService.Destroy - error updating status",
			slog.Uint64("deployment_id", uint64(dep.ID)),
			slog.String("error", err.Error()),
		)
		return
    }
}

func (s *DeploymentService) failDeployment(ctx context.Context, deploymentID uint, reason string) {
	s.logger.Error("DeploymentService.failDeployment - deployment failed",
		slog.Uint64("deployment_id", uint64(deploymentID)),
		slog.String("reason", reason),
	)

	dbErr := s.deploymentRepo.UpdateStatus(ctx, deploymentID, domain.DeploymentStatusFailed, reason)
	if dbErr != nil {
		s.logger.Error("DeploymentService.failDeployment - error updating status",
			slog.Uint64("deployment_id", uint64(deploymentID)),
			slog.String("error", dbErr.Error()),
		)
		return
	}
}