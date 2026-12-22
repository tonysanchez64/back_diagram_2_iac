package domain

import (
	"time"
)

type Deployment struct {
	ID                  uint
	DiagramID           uint
	TargetID            uint
	ProviderID          string
	ProviderOperationID string
	Status              DeploymentStatus
	StatusReason        string
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type LogEntry struct {
	Timestamp time.Time
	Message   string
	Level     string
}

func NewDeployment(diagramID, targetID uint) *Deployment {
	return &Deployment{
		DiagramID: diagramID,
		TargetID:  targetID,
		Status:    DeploymentStatusPending,
	}
}

func (d *Deployment) SetStatusReason(statusReason string) {
	d.StatusReason = statusReason
}

func (d *Deployment) SetProviderID(providerID string) {
	d.ProviderID = providerID
}

func (d *Deployment) SetProviderOperationID(providerOperationID string) {
	d.ProviderOperationID = providerOperationID
}
