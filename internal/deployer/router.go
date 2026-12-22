package deployer

import (
	"fmt"

	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"github.com/tonysanchez64/diagram2iac/internal/services"
)

type DeployerRouter struct {
	awsCfnDeployer services.Deployer
}

func NewDeployerRouter(awsCfnDeployer services.Deployer) *DeployerRouter {
	return &DeployerRouter{
		awsCfnDeployer: awsCfnDeployer,
	}
}

func (r *DeployerRouter) GetDeployer(provider domain.Provider) (services.Deployer, error) {
	switch provider {
	case domain.ProviderAWS:
		return r.awsCfnDeployer, nil
	default:
		return nil, fmt.Errorf("DeployerRouter.GetDeployer - %w: %s", domain.ErrProviderNotSupported, provider)
	}
}