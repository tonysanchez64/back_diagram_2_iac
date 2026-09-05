package aws

import (
	"context"

	"github.com/tonysanchez64/diagram2iac/internal/domain"
)

type AwsCfnDeployer struct {

}

func NewAwsCfnDeployer() *AwsCfnDeployer {
	return &AwsCfnDeployer{}
}

func (d *AwsCfnDeployer) Deploy(ctx context.Context, diagram *domain.Diagram, target *domain.Target) error {
	return nil
}

func (d *AwsCfnDeployer) Status(ctx context.Context, deployID string) (domain.DeploymentStatus, error) {
	return domain.DeploymentStatusPending, nil
}

func (d *AwsCfnDeployer) Destroy(ctx context.Context, deployID string) error {
	return nil
}

func (d *AwsCfnDeployer) Logs(ctx context.Context, deployID string) ([]domain.LogEntry, error) {
	return nil, nil
}

func (d *AwsCfnDeployer) Cancel(ctx context.Context, deployID string) error {
	return nil
}
