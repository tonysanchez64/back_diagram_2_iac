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

type DiagramService interface {
	Create(ctx context.Context, diagram *domain.Diagram, userID string) (*domain.Diagram, error)
	GetByID(ctx context.Context, id uint, projectID uint, userID string) (*domain.Diagram, error)
	UpdateMetadata(ctx context.Context, id uint, projectID uint, userID string, name *string, targetID *uint) (*domain.Diagram, error)
	Delete(ctx context.Context, id uint, projectID uint, userID string) error
	ListByProjectID(ctx context.Context, projectID uint, userID string, page, limit int) ([]*domain.Diagram, int64, error)
	SaveData(ctx context.Context, id uint, projectID uint, userID string, data *domain.DiagramData) (*domain.Diagram, error)
	ValidateData(ctx context.Context, id uint, projectID uint, userID string, data *domain.DiagramData) (*domain.ValidationResult, error)
}

// Handler for Diagram-related HTTP requests
type DiagramHandler struct {
	diagramService DiagramService
	logger         *slog.Logger
}

func NewDiagramHandler(diagramService DiagramService, logger *slog.Logger) *DiagramHandler {
	return &DiagramHandler{
		diagramService: diagramService,
		logger:         logger,
	}
}

// Create handles the creation of a new Diagram
// @Summary Create a new diagram
// @Description Create a diagram for a project with nodes and edges
// @Tags diagrams
// @Accept json
// @Produce json
// @Param project_id path int true "Project ID"
// @Param diagram body dto.CreateDiagramRequest true "Diagram creation payload"
// @Success 201 {object} dto.DiagramResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id}/diagrams [post]
func (h *DiagramHandler) Create(c *gin.Context) {
	projectID, ok := h.parseProjectID(c)
	if !ok {
		return
	}

	userID, _ := c.Get("userID")
	userIDStr, ok := userID.(string)
	if !ok || userIDStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var createDTO dto.CreateDiagramRequest
	ctx := c.Request.Context()
	if err := c.ShouldBindJSON(&createDTO); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	diagram := createDTO.ToModel(projectID)

	createdDiagram, err := h.diagramService.Create(ctx, diagram, userIDStr)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrAccessDenied) {
			h.logger.Warn("Parent project not found for diagram creation", slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
			c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
			return
		}
		h.logger.Error("Failed to create diagram", slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	h.logger.Info("Diagram created successfully",
		slog.Uint64("diagram_id", uint64(createdDiagram.ID)),
		slog.Uint64("project_id", uint64(createdDiagram.ProjectID)),
	)

	c.JSON(http.StatusCreated, dto.ToDiagramResponse(createdDiagram))
}

// GetByID handles retrieving a Diagram by ID
// @Summary Get diagram by ID
// @Description Retrieve a diagram using its numeric ID and its parent project ID
// @Tags diagrams
// @Produce json
// @Param project_id path int true "Project ID"
// @Param diagram_id path int true "Diagram ID"
// @Success 200 {object} dto.DiagramResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id}/diagrams/{diagram_id} [get]
func (h *DiagramHandler) GetByID(c *gin.Context) {
	projectID, diagramID, ok := h.parsePathParams(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	userID, _ := c.Get("userID")
	userIDStr, ok := userID.(string)
	if !ok || userIDStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	diagram, err := h.diagramService.GetByID(ctx, diagramID, projectID, userIDStr)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrAccessDenied) {
			h.logger.Warn("Diagram not found or access denied", slog.Uint64("diagram_id", uint64(diagramID)), slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
			c.JSON(http.StatusNotFound, gin.H{"error": "Diagram not found"})
			return
		}
		h.logger.Error("Failed to get diagram", slog.Uint64("diagram_id", uint64(diagramID)), slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	c.JSON(http.StatusOK, dto.ToDiagramResponse(diagram))
}

// UpdateMetadata handles updating an existing Diagram's basic metadata
// @Summary Update diagram metadata by ID
// @Description Update basic metadata of a diagram (e.g. name)
// @Tags diagrams
// @Accept json
// @Produce json
// @Param project_id path int true "Project ID"
// @Param diagram_id path int true "Diagram ID"
// @Param diagram body dto.UpdateDiagramMetadataRequest true "Diagram update payload"
// @Success 200 {object} dto.DiagramResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id}/diagrams/{diagram_id} [patch]
func (h *DiagramHandler) UpdateMetadata(c *gin.Context) {
	projectID, diagramID, ok := h.parsePathParams(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	userID, _ := c.Get("userID")
	userIDStr, ok := userID.(string)
	if !ok || userIDStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var updateDTO dto.UpdateDiagramMetadataRequest
	if err := c.ShouldBindJSON(&updateDTO); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	updatedDiagram, err := h.diagramService.UpdateMetadata(ctx, diagramID, projectID, userIDStr, updateDTO.Name, updateDTO.TargetID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrAccessDenied) {
			h.logger.Warn("Diagram not found or access denied for update", slog.Uint64("diagram_id", uint64(diagramID)), slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
			c.JSON(http.StatusNotFound, gin.H{"error": "Diagram not found"})
			return
		}
		if errors.Is(err, domain.ErrInvalidStatusTransition) {
			h.logger.Warn("Diagram state conflicts with metadata update", slog.Uint64("diagram_id", uint64(diagramID)), slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		h.logger.Error("Failed to update diagram metadata", slog.Uint64("diagram_id", uint64(diagramID)), slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	h.logger.Info("Diagram metadata updated successfully", slog.Uint64("diagram_id", uint64(diagramID)), slog.Uint64("project_id", uint64(projectID)))

	c.JSON(http.StatusOK, dto.ToDiagramResponse(updatedDiagram))
}

// Delete handles deleting a Diagram by ID
// @Summary Delete diagram by ID
// @Description Delete a diagram and its elements
// @Tags diagrams
// @Param project_id path int true "Project ID"
// @Param diagram_id path int true "Diagram ID"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id}/diagrams/{diagram_id} [delete]
func (h *DiagramHandler) Delete(c *gin.Context) {
	projectID, diagramID, ok := h.parsePathParams(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	userID, _ := c.Get("userID")
	userIDStr, ok := userID.(string)
	if !ok || userIDStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	if err := h.diagramService.Delete(ctx, diagramID, projectID, userIDStr); err != nil {
		if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrAccessDenied) {
			h.logger.Warn("Diagram not found or access denied for deletion", slog.Uint64("diagram_id", uint64(diagramID)), slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
			c.JSON(http.StatusNotFound, gin.H{"error": "Diagram not found"})
			return
		}
		if errors.Is(err, domain.ErrInvalidStatusTransition) {
			h.logger.Warn("Diagram state conflicts with deletion", slog.Uint64("diagram_id", uint64(diagramID)), slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		h.logger.Error("Failed to delete diagram", slog.Uint64("diagram_id", uint64(diagramID)), slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	h.logger.Info("Diagram deleted successfully", slog.Uint64("diagram_id", uint64(diagramID)), slog.Uint64("project_id", uint64(projectID)))

	c.JSON(http.StatusNoContent, gin.H{})
}

// ListByProjectID handles listing all Diagrams for a project
// @Summary List all diagrams
// @Description Get all diagrams in the system for a project with pagination support
// @Tags diagrams
// @Produce json
// @Param project_id path int true "Project ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Page limit (max 100)" default(10)
// @Success 200 {object} dto.PaginatedResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id}/diagrams [get]
func (h *DiagramHandler) ListByProjectID(c *gin.Context) {
	projectID, ok := h.parseProjectID(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	userID, _ := c.Get("userID")
	userIDStr, ok := userID.(string)
	if !ok || userIDStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var query dto.PaginationQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid pagination parameters"})
		return
	}
	query.SetDefaults()

	diagrams, total, err := h.diagramService.ListByProjectID(ctx, projectID, userIDStr, query.Page, query.Limit)
	if err != nil {
		h.logger.Error("Failed to list diagrams", slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	c.JSON(http.StatusOK, dto.PaginatedResponse{
		Total: total,
		Page:  query.Page,
		Limit: query.Limit,
		Data:  dto.ToDiagramResponseList(diagrams),
	})
}

// SaveData handles saving the data of a diagram
// @Summary Save diagram data
// @Description Save the data of a diagram
// @Tags diagrams
// @Accept json
// @Produce json
// @Param project_id path int true "Project ID"
// @Param diagram_id path int true "Diagram ID"
// @Param diagram_data body dto.DiagramDataRequest true "Diagram data"
// @Success 200 {object} dto.DiagramResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id}/diagrams/{diagram_id}/data [put]
func (h *DiagramHandler) SaveData(c *gin.Context) {
	projectID, diagramID, ok := h.parsePathParams(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	userID, _ := c.Get("userID")
	userIDStr, ok := userID.(string)
	if !ok || userIDStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var dataDTO dto.DiagramDataRequest
	if err := c.ShouldBindJSON(&dataDTO); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	updatedDiagram, err := h.diagramService.SaveData(ctx, diagramID, projectID, userIDStr, dataDTO.ToModel())
	if err != nil {
		if errors.Is(err, domain.ErrInvalidData) {
			h.logger.Warn("Invalid diagram data provided", slog.Uint64("diagram_id", uint64(diagramID)), slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid diagram data"})
			return
		}
		if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrAccessDenied) {
			h.logger.Warn("Diagram not found or access denied for saving data", slog.Uint64("diagram_id", uint64(diagramID)), slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
			c.JSON(http.StatusNotFound, gin.H{"error": "Diagram not found"})
			return
		}
		if errors.Is(err, domain.ErrInvalidStatusTransition) {
			h.logger.Warn("Diagram state conflicts with save", slog.Uint64("diagram_id", uint64(diagramID)), slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		h.logger.Error("Failed to save diagram data", slog.Uint64("diagram_id", uint64(diagramID)), slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	h.logger.Info("Diagram data saved successfully", slog.Uint64("diagram_id", uint64(diagramID)), slog.Uint64("project_id", uint64(projectID)))

	c.JSON(http.StatusOK, dto.ToDiagramResponse(updatedDiagram))
}

// ValidateData handles validating the data of a diagram
// @Summary Validate diagram data
// @Description Validate the data of a diagram
// @Tags diagrams
// @Accept json
// @Produce json
// @Param project_id path int true "Project ID"
// @Param diagram_id path int true "Diagram ID"
// @Param diagram_data body dto.DiagramDataRequest true "Diagram data"
// @Success 200 {object} dto.ValidationResultRequest
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id}/diagrams/{diagram_id}/validate [put]
func (h *DiagramHandler) ValidateData(c *gin.Context) {
	projectID, diagramID, ok := h.parsePathParams(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	userID, _ := c.Get("userID")
	userIDStr, ok := userID.(string)
	if !ok || userIDStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var dataDTO dto.DiagramDataRequest
	if err := c.ShouldBindJSON(&dataDTO); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	validationResult, err := h.diagramService.ValidateData(ctx, diagramID, projectID, userIDStr, dataDTO.ToModel())
	if err != nil {
		if errors.Is(err, domain.ErrInvalidData) {
			h.logger.Warn("Invalid diagram data provided", slog.Uint64("diagram_id", uint64(diagramID)), slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid diagram data"})
			return
		}
		if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrAccessDenied) {
			h.logger.Warn("Diagram not found or access denied for validating data", slog.Uint64("diagram_id", uint64(diagramID)), slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
			c.JSON(http.StatusNotFound, gin.H{"error": "Diagram not found"})
			return
		}
		if errors.Is(err, domain.ErrInvalidStatusTransition) {
			h.logger.Warn("Diagram state conflicts with validation", slog.Uint64("diagram_id", uint64(diagramID)), slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		h.logger.Error("Failed to validate diagram data", slog.Uint64("diagram_id", uint64(diagramID)), slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	h.logger.Info("Diagram data validated successfully", slog.Uint64("diagram_id", uint64(diagramID)), slog.Uint64("project_id", uint64(projectID)))

	c.JSON(http.StatusOK, dto.ToValidationResult(validationResult))
}

func (h *DiagramHandler) parseProjectID(c *gin.Context) (projectID uint, ok bool) {
	projectIDStr := c.Param("project_id")
	pID, err := strconv.ParseUint(projectIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return 0, false
	}
	return uint(pID), true
}

func (h *DiagramHandler) parsePathParams(c *gin.Context) (projectID, diagramID uint, ok bool) {
	pID, ok := h.parseProjectID(c)
	if !ok {
		return 0, 0, false
	}

	idStr := c.Param("diagram_id")
	dID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid diagram ID"})
		return 0, 0, false
	}

	return pID, uint(dID), true
}
