package domain

import (
	"fmt"
)

type DeploymentStatus string

const (
	DeploymentStatusPending    DeploymentStatus = "PENDING"
	DeploymentStatusRunning    DeploymentStatus = "RUNNING"
	DeploymentStatusSuccess    DeploymentStatus = "SUCCESS"
	DeploymentStatusDestroying DeploymentStatus = "DESTROYING"
	DeploymentStatusDestroyed  DeploymentStatus = "DESTROYED"
	DeploymentStatusFailed     DeploymentStatus = "FAILED"
	DeploymentStatusCancelled  DeploymentStatus = "CANCELLED"
	DeploymentStatusUnknown    DeploymentStatus = "UNKNOWN"
)

func (d DeploymentStatus) IsValid() bool {
	switch d {
	case DeploymentStatusPending, DeploymentStatusRunning, DeploymentStatusSuccess, DeploymentStatusFailed, DeploymentStatusDestroying, DeploymentStatusDestroyed, DeploymentStatusCancelled, DeploymentStatusUnknown:
		return true
	default:
		return false
	}
}

func (d *Deployment) TransitionTo(next DeploymentStatus) error {
	if d.Status == next {
		return nil
	}
	if !next.IsValid() {
		return fmt.Errorf("%w: cannot transition from %s to %s", ErrInvalidStatusTransition, d.Status, next)
	}
	d.Status = next
	return nil
}