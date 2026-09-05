package domain

import (
	"time"
)

type Deployment struct {
	ID           uint
	DiagramID    uint
	TargetID     uint
	Status       DeploymentStatus
	StatusReason string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type LogEntry struct {
	Timestamp time.Time
	Message   string
	Level     string
}

func NewDeployment(diagramID, targetID uint) *Deployment {
	return &Deployment{
		DiagramID:    diagramID,
		TargetID:     targetID,
		Status:       DeploymentStatusPending,
	}
}

// SetTarget assigns or unassigns a target from the deployment.
func (d *Deployment) SetTarget(targetID uint) error {
	d.TargetID = targetID
	return nil
}

// SetDiagram assigns or unassigns a diagram from the deployment.
func (d *Deployment) SetDiagram(diagramID uint) error {
	d.DiagramID = diagramID
	return nil
}

// SetStatusReason sets the status reason for the deployment.
func (d *Deployment) SetStatusReason(reason string) error {
	d.StatusReason = reason
	return nil
}