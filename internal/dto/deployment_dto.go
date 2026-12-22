package dto

import (
	"fmt"
	"time"

	"github.com/tonysanchez64/diagram2iac/internal/domain"
)

type CreateDeploymentRequest struct {
	TargetID uint `json:"target_id" binding:"required"`
}

type DeploymentLinks struct {
	Self   string `json:"self"`
	Status string `json:"status"`
	Logs   string `json:"logs"`
	Cancel string `json:"cancel,omitempty"`
}

type DeploymentResponse struct {
	ID                  uint            `json:"id"`
	DiagramID           uint            `json:"diagram_id"`
	TargetID            uint            `json:"target_id"`
	ProviderID          string          `json:"provider_id"`
	ProviderOperationID string          `json:"provider_operation_id"`
	Status              string          `json:"status"`
	StatusReason        string          `json:"status_reason"`
	CreatedAt           string          `json:"created_at"`
	Links               DeploymentLinks `json:"_links"`
}

func ToDeploymentResponse(deployment *domain.Deployment, projectID uint) *DeploymentResponse {
	baseURL := fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/%d", projectID, deployment.DiagramID, deployment.ID)

	links := DeploymentLinks{
		Self:   baseURL,
		Status: baseURL + "/status",
		Logs:   baseURL + "/logs",
	}

	if deployment.Status == domain.DeploymentStatusPending || deployment.Status == domain.DeploymentStatusRunning {
		links.Cancel = baseURL + "/cancel"
	}
	return &DeploymentResponse{
		ID:                  deployment.ID,
		DiagramID:           deployment.DiagramID,
		TargetID:            deployment.TargetID,
		ProviderID:          deployment.ProviderID,
		ProviderOperationID: deployment.ProviderOperationID,
		Status:              string(deployment.Status),
		StatusReason:        deployment.StatusReason,
		CreatedAt:           deployment.CreatedAt.Format(time.RFC3339),
		Links:               links,
	}
}

func ToDeploymentResponseList(deployments []*domain.Deployment, projectID uint) []DeploymentResponse {
	list := make([]DeploymentResponse, len(deployments))
	for i, deployment := range deployments {
		list[i] = *ToDeploymentResponse(deployment, projectID)
	}
	return list
}

type LogEntryResponse struct {
	Timestamp string `json:"timestamp,omitempty"`
	Message   string `json:"message"`
	Level     string `json:"level,omitempty"`
}

func ToLogEntryResponseList(logs []domain.LogEntry) []LogEntryResponse {
	list := make([]LogEntryResponse, len(logs))
	for i, l := range logs {
		ts := ""
		if !l.Timestamp.IsZero() {
			ts = l.Timestamp.Format(time.RFC3339)
		}
		list[i] = LogEntryResponse{
			Timestamp: ts,
			Message:   l.Message,
			Level:     l.Level,
		}
	}
	return list
}
