package services

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/tonysanchez64/diagram2iac/internal/domain"
)

type DeploymentRepository interface {
	Create(ctx context.Context, deployment *domain.Deployment) error
	GetByID(ctx context.Context, id uint) (*domain.Deployment, error)
	UpdateStatus(ctx context.Context, id uint, status domain.DeploymentStatus, reason string) error
	UpdateExecutionDetails(ctx context.Context, id uint, providerID string, status domain.DeploymentStatus, reason string) error
	List(ctx context.Context, page, limit int) ([]*domain.Deployment, int64, error)
	ListByDiagramID(ctx context.Context, diagramID uint, page, limit int) ([]*domain.Deployment, int64, error)
}

type Deployer interface {
	Deploy(ctx context.Context, diagram *domain.Diagram, target *domain.Target) (string, error)
	Status(ctx context.Context, ProviderID string, target *domain.Target) (domain.DeploymentStatus, string, error)
	Destroy(ctx context.Context, ProviderID string, diagram *domain.Diagram, target *domain.Target) error
	Logs(ctx context.Context, ProviderID string, target *domain.Target) ([]domain.LogEntry, error)
	Cancel(ctx context.Context, ProviderID string, target *domain.Target) error
}

type DeployerFactory interface {
	GetDeployer(provider domain.Provider) (Deployer, error)
}

type DiagramReader interface {
	GetByID(ctx context.Context, id uint, projectID uint, userID string) (*domain.Diagram, error)
}

type DeploymentService struct {
	deploymentRepo  DeploymentRepository
	deployerFactory DeployerFactory
	diagramReader   DiagramReader
	targetReader    TargetReader
	logger          *slog.Logger
}

func NewDeploymentService(deploymentRepo DeploymentRepository, deployerFactory DeployerFactory, diagramReader DiagramReader, targetReader TargetReader, logger *slog.Logger) *DeploymentService {
	return &DeploymentService{
		deploymentRepo:  deploymentRepo,
		deployerFactory: deployerFactory,
		diagramReader:   diagramReader,
		targetReader:    targetReader,
		logger:          logger,
	}
}

func (s *DeploymentService) Deploy(ctx context.Context, diagramID, targetID, projectID uint, userID string) (*domain.Deployment, error) {
	diagram, err := s.diagramReader.GetByID(ctx, diagramID, projectID, userID)
	if err != nil {
		return nil, fmt.Errorf("DeploymentService.Deploy - diagram not found or access denied: %w", err)
	}

	target, err := s.targetReader.GetByID(ctx, targetID, userID)
	if err != nil {
		return nil, fmt.Errorf("DeploymentService.Deploy - target not found or access denied: %w", err)
	}

	deployment := domain.NewDeployment(diagram.ID, target.ID)
	if err := s.deploymentRepo.Create(ctx, deployment); err != nil {
		return nil, err
	}

	go func() {
		s.executeDeploymentProcess(context.Background(), deployment.ID, projectID, userID)
	}()

	return deployment, nil
}

func (s *DeploymentService) Cancel(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) error {
	dep, err := s.GetByID(ctx, deploymentID, projectID, diagramID, userID)
	if err != nil {
		return fmt.Errorf("DeploymentService.Cancel - error getting deployment: %w", err)
	}
	if dep.Status != domain.DeploymentStatusPending && dep.Status != domain.DeploymentStatusRunning {
		return fmt.Errorf("DeploymentService.Cancel - %w: cannot cancel deployment with status %s", domain.ErrInvalidData, dep.Status)
	}

	target, err := s.targetReader.GetByID(ctx, dep.TargetID, userID)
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

func (s *DeploymentService) SyncStatus(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) (*domain.Deployment, error) {
	dep, err := s.GetByID(ctx, deploymentID, projectID, diagramID, userID)
	if err != nil {
		return nil, fmt.Errorf("DeploymentService.SyncStatus - error getting deployment: %w", err)
	}

	if dep.ProviderID == "" || dep.Status == domain.DeploymentStatusPending {
		return dep, nil
	}

	if dep.Status == domain.DeploymentStatusSuccess || dep.Status == domain.DeploymentStatusFailed || dep.Status == domain.DeploymentStatusDestroyed || dep.Status == domain.DeploymentStatusCancelled {
		return dep, nil
	}

	target, err := s.targetReader.GetByID(ctx, dep.TargetID, userID)
	if err != nil {
		return nil, fmt.Errorf("DeploymentService.SyncStatus - error getting target: %w", err)
	}

	deployer, err := s.deployerFactory.GetDeployer(target.Provider)
	if err != nil {
		return nil, fmt.Errorf("DeploymentService.SyncStatus - error getting deployer: %w", err)
	}

	providerStatus, providerReason, err := deployer.Status(ctx, dep.ProviderID, target)
	if err != nil {
		return nil, fmt.Errorf("DeploymentService.SyncStatus - error getting status: %w", err)
	}

	if dep.Status != providerStatus || dep.StatusReason != providerReason {
		if dep.Status != providerStatus {
			if err = dep.TransitionTo(providerStatus); err != nil {
				return nil, fmt.Errorf("DeploymentService.SyncStatus - error transitioning status: %w", err)
			}
		}
		if err = s.deploymentRepo.UpdateStatus(ctx, deploymentID, dep.Status, providerReason); err != nil {
			return nil, fmt.Errorf("DeploymentService.SyncStatus - error updating status: %w", err)
		}
	}
	dep.SetStatusReason(providerReason)
	return dep, nil
}

func (s *DeploymentService) Destroy(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) (*domain.Deployment, error) {
	dep, err := s.GetByID(ctx, deploymentID, projectID, diagramID, userID)
	if err != nil {
		return nil, fmt.Errorf("DeploymentService.Destroy - error getting deployment: %w", err)
	}
	if dep.Status == domain.DeploymentStatusDestroyed || dep.Status == domain.DeploymentStatusDestroying || dep.Status == domain.DeploymentStatusCancelled {
		return dep, nil
	}

	if err := dep.TransitionTo(domain.DeploymentStatusDestroying); err != nil {
		return nil, fmt.Errorf("DeploymentService.Destroy - error transitioning status: %w", err)
	}
	if err := s.deploymentRepo.UpdateStatus(ctx, dep.ID, dep.Status, "Destroy requested"); err != nil {
		return nil, fmt.Errorf("DeploymentService.Destroy - error updating status: %w", err)
	}

	go func() {
		s.executeDestroyProcess(context.Background(), dep, projectID, userID)
	}()

	return dep, nil
}

func (s *DeploymentService) Logs(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) ([]domain.LogEntry, error) {
	dep, err := s.GetByID(ctx, deploymentID, projectID, diagramID, userID)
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

	target, err := s.targetReader.GetByID(ctx, dep.TargetID, userID)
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

func (s *DeploymentService) GetByID(ctx context.Context, id uint, projectID, diagramID uint, userID string) (*domain.Deployment, error) {
	_, err := s.diagramReader.GetByID(ctx, diagramID, projectID, userID)
	if err != nil {
		return nil, fmt.Errorf("DeploymentService.GetByID - error getting diagram: %w", err)
	}
	deployment, err := s.deploymentRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("DeploymentService.GetByID - error getting deployment: %w", err)
	}
	if diagramID != 0 && deployment.DiagramID != diagramID {
		return nil, fmt.Errorf("DeploymentService.GetByID - %w: deployment %d does not belong to diagram %d", domain.ErrAccessDenied, id, diagramID)
	}
	return deployment, nil
}

func (s *DeploymentService) ListByDiagramID(ctx context.Context, projectID, diagramID uint, userID string, page, limit int) ([]*domain.Deployment, int64, error) {
	_, err := s.diagramReader.GetByID(ctx, diagramID, projectID, userID)
	if err != nil {
		return nil, 0, fmt.Errorf("DeploymentService.ListByDiagramID - error listing deployments: %w", err)
	}
	deployments, total, err := s.deploymentRepo.ListByDiagramID(ctx, diagramID, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("DeploymentService.ListByDiagramID - error listing deployments: %w", err)
	}
	return deployments, total, nil
}

func (s *DeploymentService) executeDeploymentProcess(ctx context.Context, deploymentID, projectID uint, userID string) {
	dep, err := s.deploymentRepo.GetByID(ctx, deploymentID)
	if err != nil {
		s.failDeployment(ctx, deploymentID, "Deployment configuration not found")
		return
	}

	diagram, err := s.diagramReader.GetByID(ctx, dep.DiagramID, projectID, userID)
	if err != nil {
		s.failDeployment(ctx, deploymentID, "Error getting diagram")
		return
	}

	target, err := s.targetReader.GetByID(ctx, dep.TargetID, userID)
	if err != nil {
		s.failDeployment(ctx, deploymentID, "Target configuration not found")
		return
	}

	deployer, err := s.deployerFactory.GetDeployer(target.Provider)
	if err != nil {
		s.failDeployment(ctx, deploymentID, "Infrastructure provider is not supported")
		return
	}

	providerID, err := deployer.Deploy(ctx, diagram, target)
	if err != nil {
		s.failDeployment(ctx, deploymentID, "Error deploying infrastructure")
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

func (s *DeploymentService) executeDestroyProcess(ctx context.Context, dep *domain.Deployment, projectID uint, userID string) {
	diagram, err := s.diagramReader.GetByID(ctx, dep.DiagramID, projectID, userID)
	if err != nil {
		s.failDeployment(ctx, dep.ID, "Error getting diagram")
		return
	}

	target, err := s.targetReader.GetByID(ctx, dep.TargetID, userID)
	if err != nil {
		s.failDeployment(ctx, dep.ID, "Error getting target")
		return
	}

    deployer, err := s.deployerFactory.GetDeployer(target.Provider)
    if err != nil {
        s.failDeployment(ctx, dep.ID, "Infrastructure provider is not supported")
		return
    }

    err = deployer.Destroy(ctx, dep.ProviderID, diagram, target)
    if err != nil {
        s.failDeployment(ctx, dep.ID, "Error destroying infrastructure")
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