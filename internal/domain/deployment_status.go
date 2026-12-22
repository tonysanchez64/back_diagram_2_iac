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

var validDeploymentTransitions = map[DeploymentStatus][]DeploymentStatus{
	DeploymentStatusPending: {
		DeploymentStatusRunning,
		DeploymentStatusDestroying,
		DeploymentStatusCancelled,
		DeploymentStatusFailed,
	},
	DeploymentStatusRunning: {
		DeploymentStatusSuccess,
		DeploymentStatusFailed,
		DeploymentStatusCancelled,
		DeploymentStatusDestroying,
	},
	DeploymentStatusSuccess: {
		DeploymentStatusPending,    // Re-deployment or destroy request
		DeploymentStatusDestroying,
		DeploymentStatusRunning,
	},
	DeploymentStatusDestroying: {
		DeploymentStatusDestroyed,
		DeploymentStatusFailed,
	},
	DeploymentStatusFailed: {
		DeploymentStatusPending,
		DeploymentStatusRunning,
		DeploymentStatusDestroying,
	},
	DeploymentStatusCancelled: {},
	DeploymentStatusDestroyed: {},
}

// IsValidDeploymentTransition returns true if moving from current to next status is permitted.
func IsValidDeploymentTransition(current, next DeploymentStatus) bool {
	allowed, exists := validDeploymentTransitions[current]
	if !exists {
		return false
	}
	for _, status := range allowed {
		if status == next {
			return true
		}
	}
	return false
}

// TransitionTo validates and performs a state transition for a Deployment.
func (d *Deployment) TransitionTo(next DeploymentStatus) error {
	if d.Status == next {
		return nil
	}
	if !IsValidDeploymentTransition(d.Status, next) {
		return fmt.Errorf("%w: cannot transition from %s to %s", ErrInvalidStatusTransition, d.Status, next)
	}
	d.Status = next
	return nil
}

// CanCancel returns true if the deployment can be cancelled.
func (d *Deployment) CanCancel() bool {
	return d.Status == DeploymentStatusPending || d.Status == DeploymentStatusRunning
}

// IsTerminal returns true if the deployment is in a final, non-transitional state.
func (d *Deployment) IsTerminal() bool {
	return d.Status == DeploymentStatusDestroyed || d.Status == DeploymentStatusCancelled
}