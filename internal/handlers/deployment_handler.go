package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"github.com/tonysanchez64/diagram2iac/internal/dto"
)

type DeploymentService interface {
	Deploy(ctx context.Context, diagramID uint, targetID uint, projectID uint) (*domain.Deployment, error)
	GetDeploymentByID(ctx context.Context, id uint, projectID uint, diagramID uint) (*domain.Deployment, error)
	ListDeploymentsByDiagramID(ctx context.Context, projectID uint, diagramID uint, page, limit int) ([]*domain.Deployment, int64, error)
	SyncStatus(ctx context.Context, deploymentID, projectID, diagramID uint) (*domain.Deployment, error)
	Cancel(ctx context.Context, deploymentID, projectID, diagramID uint) error
	Destroy(ctx context.Context, deploymentID, projectID, diagramID uint) (*domain.Deployment, error)
	Logs(ctx context.Context, deploymentID, projectID, diagramID uint) ([]domain.LogEntry, error)
}

type DeploymentHandler struct {
	deploymentService DeploymentService
	logger            *slog.Logger
}

func NewDeploymentHandler(deploymentService DeploymentService, logger *slog.Logger) *DeploymentHandler {
	return &DeploymentHandler{
		deploymentService: deploymentService,
		logger:            logger,
	}
}

// Deploy handles triggering a new deployment for a diagram
// @Summary Create and trigger a deployment
// @Description Trigger deployment of a diagram to a specified target
// @Tags deployments
// @Accept json
// @Produce json
// @Param project_id path int true "Project ID"
// @Param diagram_id path int true "Diagram ID"
// @Param request body dto.CreateDeploymentRequest true "Deployment payload"
// @Success 201 {object} dto.DeploymentResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id}/diagrams/{diagram_id}/deployments [post]
func (h *DeploymentHandler) Deploy(c *gin.Context) {
	ctx := c.Request.Context()

	diagramIDStr := c.Param("diagram_id")
	diagramID, err := strconv.ParseUint(diagramIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid diagram ID"})
		return
	}

	projectIDStr := c.Param("project_id")
	projectID, err := strconv.ParseUint(projectIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	var req dto.CreateDeploymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("DeploymentHandler.Deploy - invalid request payload", slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	deployment, err := h.deploymentService.Deploy(ctx, uint(diagramID), req.TargetID, uint(projectID))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrAccessDenied) {
			h.logger.Warn("Deployment diagram or target not found or access denied",
				slog.Uint64("project_id", projectID),
				slog.Uint64("diagram_id", diagramID),
				slog.Uint64("target_id", uint64(req.TargetID)),
				slog.String("error", err.Error()),
			)
			c.JSON(http.StatusNotFound, gin.H{"error": "Resource not found"})
			return
		}
		h.logger.Error("Failed to trigger deployment",
			slog.Uint64("project_id", projectID),
			slog.Uint64("diagram_id", diagramID),
			slog.Uint64("target_id", uint64(req.TargetID)),
			slog.String("error", err.Error()),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	h.logger.Info("Deployment triggered successfully",
		slog.Uint64("deployment_id", uint64(deployment.ID)),
		slog.Uint64("diagram_id", diagramID),
		slog.Uint64("project_id", projectID),
	)

	c.JSON(http.StatusCreated, dto.ToDeploymentResponse(deployment, uint(projectID)))
}

// GetDeploymentByID handles retrieving a Deployment by ID
// @Summary Get deployment by ID
// @Description Retrieve a deployment using its ID, diagram ID, and project ID
// @Tags deployments
// @Produce json
// @Param project_id path int true "Project ID"
// @Param diagram_id path int true "Diagram ID"
// @Param deployment_id path int true "Deployment ID"
// @Success 200 {object} dto.DeploymentResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id}/diagrams/{diagram_id}/deployments/{deployment_id} [get]
func (h *DeploymentHandler) GetDeploymentByID(c *gin.Context) {
	projectID, diagramID, deploymentID, ok := h.parsePathParams(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	deployment, err := h.deploymentService.GetDeploymentByID(ctx, uint(deploymentID), uint(projectID), uint(diagramID))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrAccessDenied) {
			h.logger.Warn("Deployment not found or access denied", slog.Uint64("deployment_id", uint64(deploymentID)), slog.Uint64("diagram_id", uint64(diagramID)), slog.String("error", err.Error()))
			c.JSON(http.StatusNotFound, gin.H{"error": "Deployment not found"})
			return
		}
		h.logger.Error("Failed to get deployment", slog.Uint64("deployment_id", uint64(deploymentID)), slog.Uint64("diagram_id", uint64(diagramID)), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	c.JSON(http.StatusOK, dto.ToDeploymentResponse(deployment, uint(projectID)))
}

// ListDeploymentsByDiagramID handles listing all deployments for a given diagram ID
// @Summary List deployments for a diagram
// @Description Get all deployments associated with a diagram ID and project ID with pagination support
// @Tags deployments
// @Produce json
// @Param project_id path int true "Project ID"
// @Param diagram_id path int true "Diagram ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Page limit (max 100)" default(10)
// @Success 200 {object} dto.PaginatedResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id}/diagrams/{diagram_id}/deployments [get]
func (h *DeploymentHandler) ListDeploymentsByDiagramID(c *gin.Context) {
	ctx := c.Request.Context()
	diagramIDStr := c.Param("diagram_id")
	diagramID, err := strconv.ParseUint(diagramIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid diagram ID"})
		return
	}

	projectIDStr := c.Param("project_id")
	projectID, err := strconv.ParseUint(projectIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	var query dto.PaginationQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid pagination parameters"})
		return
	}
	query.SetDefaults()

	deployments, total, err := h.deploymentService.ListDeploymentsByDiagramID(ctx, uint(projectID), uint(diagramID), query.Page, query.Limit)
	if err != nil {
		h.logger.Error("Failed to list deployments", slog.Uint64("diagram_id", diagramID), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	c.JSON(http.StatusOK, dto.PaginatedResponse{
		Total: total,
		Page:  query.Page,
		Limit: query.Limit,
		Data:  dto.ToDeploymentResponseList(deployments, uint(projectID)),
	})
}

// SyncStatus synchronizes and retrieves the latest deployment status from the cloud provider
// @Summary Sync deployment status
// @Description Query provider status and update deployment status in database if changed
// @Tags deployments
// @Produce json
// @Param project_id path int true "Project ID"
// @Param diagram_id path int true "Diagram ID"
// @Param deployment_id path int true "Deployment ID"
// @Success 200 {object} dto.DeploymentResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id}/diagrams/{diagram_id}/deployments/{deployment_id}/status [get]
func (h *DeploymentHandler) SyncStatus(c *gin.Context) {
	projectID, diagramID, deploymentID, ok := h.parsePathParams(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	deployment, err := h.deploymentService.SyncStatus(ctx, deploymentID, projectID, diagramID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrAccessDenied) {
			h.logger.Warn("Deployment not found or access denied for sync status",
				slog.Uint64("deployment_id", uint64(deploymentID)),
				slog.Uint64("diagram_id", uint64(diagramID)),
				slog.Uint64("project_id", uint64(projectID)),
				slog.String("error", err.Error()),
			)
			c.JSON(http.StatusNotFound, gin.H{"error": "Deployment not found"})
			return
		}
		h.logger.Error("Failed to sync deployment status",
			slog.Uint64("deployment_id", uint64(deploymentID)),
			slog.Uint64("diagram_id", uint64(diagramID)),
			slog.Uint64("project_id", uint64(projectID)),
			slog.String("error", err.Error()),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	c.JSON(http.StatusOK, dto.ToDeploymentResponse(deployment, projectID))
}

// Cancel cancels an in-progress or pending deployment
// @Summary Cancel deployment
// @Description Request cancellation of a pending or running deployment
// @Tags deployments
// @Produce json
// @Param project_id path int true "Project ID"
// @Param diagram_id path int true "Diagram ID"
// @Param deployment_id path int true "Deployment ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id}/diagrams/{diagram_id}/deployments/{deployment_id}/cancel [post]
func (h *DeploymentHandler) Cancel(c *gin.Context) {
	projectID, diagramID, deploymentID, ok := h.parsePathParams(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	err := h.deploymentService.Cancel(ctx, deploymentID, projectID, diagramID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrAccessDenied) {
			h.logger.Warn("Deployment not found or access denied for cancel",
				slog.Uint64("deployment_id", uint64(deploymentID)),
				slog.Uint64("diagram_id", uint64(diagramID)),
				slog.Uint64("project_id", uint64(projectID)),
				slog.String("error", err.Error()),
			)
			c.JSON(http.StatusNotFound, gin.H{"error": "Deployment not found"})
			return
		}
		if errors.Is(err, domain.ErrInvalidData) {
			h.logger.Warn("Invalid deployment state for cancellation",
				slog.Uint64("deployment_id", uint64(deploymentID)),
				slog.String("error", err.Error()),
			)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		h.logger.Error("Failed to cancel deployment",
			slog.Uint64("deployment_id", uint64(deploymentID)),
			slog.Uint64("diagram_id", uint64(diagramID)),
			slog.Uint64("project_id", uint64(projectID)),
			slog.String("error", err.Error()),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	h.logger.Info("Deployment cancelled successfully",
		slog.Uint64("deployment_id", uint64(deploymentID)),
		slog.Uint64("diagram_id", uint64(diagramID)),
		slog.Uint64("project_id", uint64(projectID)),
	)

	c.JSON(http.StatusOK, gin.H{"message": "Deployment cancelled successfully"})
}

// Destroy triggers the teardown/destruction of deployed infrastructure
// @Summary Destroy deployment infrastructure
// @Description Initiate destruction of resources created by a deployment
// @Tags deployments
// @Produce json
// @Param project_id path int true "Project ID"
// @Param diagram_id path int true "Diagram ID"
// @Param deployment_id path int true "Deployment ID"
// @Success 200 {object} dto.DeploymentResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id}/diagrams/{diagram_id}/deployments/{deployment_id}/destroy [post]
func (h *DeploymentHandler) Destroy(c *gin.Context) {
	projectID, diagramID, deploymentID, ok := h.parsePathParams(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	deployment, err := h.deploymentService.Destroy(ctx, deploymentID, projectID, diagramID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrAccessDenied) {
			h.logger.Warn("Deployment not found or access denied for destroy",
				slog.Uint64("deployment_id", uint64(deploymentID)),
				slog.Uint64("diagram_id", uint64(diagramID)),
				slog.Uint64("project_id", uint64(projectID)),
				slog.String("error", err.Error()),
			)
			c.JSON(http.StatusNotFound, gin.H{"error": "Deployment not found"})
			return
		}
		if errors.Is(err, domain.ErrInvalidData) || errors.Is(err, domain.ErrInvalidStatusTransition) {
			h.logger.Warn("Invalid deployment state for destroy",
				slog.Uint64("deployment_id", uint64(deploymentID)),
				slog.String("error", err.Error()),
			)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		h.logger.Error("Failed to destroy deployment",
			slog.Uint64("deployment_id", uint64(deploymentID)),
			slog.Uint64("diagram_id", uint64(diagramID)),
			slog.Uint64("project_id", uint64(projectID)),
			slog.String("error", err.Error()),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	h.logger.Info("Deployment destroy initiated successfully",
		slog.Uint64("deployment_id", uint64(deployment.ID)),
		slog.Uint64("diagram_id", uint64(diagramID)),
		slog.Uint64("project_id", uint64(projectID)),
	)

	c.JSON(http.StatusOK, dto.ToDeploymentResponse(deployment, projectID))
}

// Logs retrieves log entries for a deployment
// @Summary Get deployment logs
// @Description Retrieve deployment execution logs from the provider or system
// @Tags deployments
// @Produce json
// @Param project_id path int true "Project ID"
// @Param diagram_id path int true "Diagram ID"
// @Param deployment_id path int true "Deployment ID"
// @Success 200 {array} dto.LogEntryResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id}/diagrams/{diagram_id}/deployments/{deployment_id}/logs [get]
func (h *DeploymentHandler) Logs(c *gin.Context) {
	projectID, diagramID, deploymentID, ok := h.parsePathParams(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	logs, err := h.deploymentService.Logs(ctx, deploymentID, projectID, diagramID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrAccessDenied) {
			h.logger.Warn("Deployment not found or access denied for logs",
				slog.Uint64("deployment_id", uint64(deploymentID)),
				slog.Uint64("diagram_id", uint64(diagramID)),
				slog.Uint64("project_id", uint64(projectID)),
				slog.String("error", err.Error()),
			)
			c.JSON(http.StatusNotFound, gin.H{"error": "Deployment not found"})
			return
		}
		h.logger.Error("Failed to get deployment logs",
			slog.Uint64("deployment_id", uint64(deploymentID)),
			slog.Uint64("diagram_id", uint64(diagramID)),
			slog.Uint64("project_id", uint64(projectID)),
			slog.String("error", err.Error()),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	c.JSON(http.StatusOK, dto.ToLogEntryResponseList(logs))
}

func (h *DeploymentHandler) parsePathParams(c *gin.Context) (projectID, diagramID, deploymentID uint, ok bool) {
	diagramIDStr := c.Param("diagram_id")
	dID, err := strconv.ParseUint(diagramIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid diagram ID"})
		return 0, 0, 0, false
	}

	projectIDStr := c.Param("project_id")
	pID, err := strconv.ParseUint(projectIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return 0, 0, 0, false
	}

	deploymentIDStr := c.Param("deployment_id")
	depID, err := strconv.ParseUint(deploymentIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid deployment ID"})
		return 0, 0, 0, false
	}

	return uint(pID), uint(dID), uint(depID), true
}