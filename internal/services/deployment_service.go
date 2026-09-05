package services

import (
	"context"

	"github.com/tonysanchez64/diagram2iac/internal/domain"
)

type DeploymentRepository interface {
	CreateDeployment(ctx context.Context, deployment *domain.Deployment) error
	GetDeploymentByID(ctx context.Context, id string) (*domain.Deployment, error)
	UpdateDeployment(ctx context.Context, deployment *domain.Deployment) error
	ListDeployments(ctx context.Context, page, limit int) ([]*domain.Deployment, int64, error)
	ListDeploymentsByDiagramID(ctx context.Context, diagramID uint, page, limit int) ([]*domain.Deployment, int64, error)
}

type Deployer interface {
	Deploy(ctx context.Context, diagram *domain.Diagram, target *domain.Target) error
	Status(ctx context.Context, deployID string) (domain.DeploymentStatus, error)
	Destroy(ctx context.Context, deployID string) error
	Logs(ctx context.Context, deployID string) ([]domain.LogEntry, error)
	Cancel(ctx context.Context, deployID string) error
}

type DeployerFactory interface {
	GetDeployer(provider domain.Provider) (Deployer, error)
}

type DeploymentService struct {
	deploymentRepo  DeploymentRepository
	deployerFactory DeployerFactory
}

func NewDeploymentService(deploymentRepo DeploymentRepository, deployerFactory DeployerFactory) *DeploymentService {
	return &DeploymentService{
		deploymentRepo:  deploymentRepo,
		deployerFactory: deployerFactory,
	}
}