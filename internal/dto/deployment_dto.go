package dto

import (
	"time"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
)

type DeploymentResponse struct {
	ID           uint   `json:"id"`
	DiagramID    uint   `json:"diagram_id"`
	TargetID     uint   `json:"target_id"`
	Status       string `json:"status"`
	StatusReason string `json:"status_reason"`
	CreatedAt    string `json:"created_at"`
}

func ToDeploymentResponse(deployment *domain.Deployment) *DeploymentResponse {
	return &DeploymentResponse{
		ID:           deployment.ID,
		DiagramID:    deployment.DiagramID,
		TargetID:     deployment.TargetID,
		Status:       string(deployment.Status),
		StatusReason: deployment.StatusReason,
		CreatedAt:    deployment.CreatedAt.Format(time.RFC3339),
	}
}

func ToDeploymentResponseList(deployments []*domain.Deployment) []DeploymentResponse {
	list := make([]DeploymentResponse, len(deployments))
	for i, deployment := range deployments {
		list[i] = *ToDeploymentResponse(deployment)
	}
	return list
}