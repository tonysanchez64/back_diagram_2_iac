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
	CreateDiagram(ctx context.Context, diagram *domain.Diagram) (*domain.Diagram, error)
	GetDiagramByID(ctx context.Context, id uint, projectID uint) (*domain.Diagram, error)
	UpdateDiagramMetadata(ctx context.Context, id uint, projectID uint, name *string, targetID *uint) (*domain.Diagram, error)
	DeleteDiagram(ctx context.Context, id uint, projectID uint) error
	ListDiagramsByProjectID(ctx context.Context, projectID uint, page, limit int) ([]*domain.Diagram, int64, error)
	SaveDiagramData(ctx context.Context, id uint, projectID uint, data *domain.DiagramData) (*domain.Diagram, error)
	ValidateDiagramData(ctx context.Context, id uint, projectID uint, data *domain.DiagramData) (*domain.ValidationResult, error)
}

// Handler for Diagram-related HTTP requests
type DiagramHandler struct {
	DiagramService DiagramService
	logger         *slog.Logger
}

func NewDiagramHandler(DiagramService DiagramService, logger *slog.Logger) *DiagramHandler {
	return &DiagramHandler{
		DiagramService: DiagramService,
		logger:         logger,
	}
}

// CreateDiagram handles the creation of a new Diagram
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
func (h *DiagramHandler) CreateDiagram(c *gin.Context) {
	var createDTO dto.CreateDiagramRequest
	ctx := c.Request.Context()
	if err := c.ShouldBindJSON(&createDTO); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	projectIDStr := c.Param("project_id")
	var projectID uint
	if projectIDStr != "" {
		pID, err := strconv.ParseUint(projectIDStr, 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
			return
		}
		projectID = uint(pID)
	}

	diagram := createDTO.ToModel(projectID)

	createdDiagram, err := h.DiagramService.CreateDiagram(ctx, diagram)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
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

// GetDiagramByID handles retrieving a Diagram by ID
// @Summary Get diagram by ID
// @Description Retrieve a diagram using its numeric ID and its parent project ID
// @Tags diagrams
// @Produce json
// @Param project_id path int true "Project ID"
// @Param diagram_id path int true "Diagram ID"
// @Success 200 {object} dto.DiagramResponse
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id}/diagrams/{diagram_id} [get]
func (h *DiagramHandler) GetDiagramByID(c *gin.Context) {
	projectIDStr := c.Param("project_id")
	ctx := c.Request.Context()
	projectID, err := strconv.ParseUint(projectIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	idStr := c.Param("diagram_id")
	diagramID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid diagram ID"})
		return
	}
	Diagram, err := h.DiagramService.GetDiagramByID(ctx, uint(diagramID), uint(projectID))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrAccessDenied) {
			h.logger.Warn("Diagram not found or access denied", slog.Uint64("diagram_id", diagramID), slog.Uint64("project_id", projectID), slog.String("error", err.Error()))
			c.JSON(http.StatusNotFound, gin.H{"error": "Diagram not found"})
			return
		}
		h.logger.Error("Failed to get diagram", slog.Uint64("diagram_id", diagramID), slog.Uint64("project_id", projectID), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	c.JSON(http.StatusOK, dto.ToDiagramResponse(Diagram))
}

// UpdateDiagramMetadata handles updating an existing Diagram's basic metadata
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
func (h *DiagramHandler) UpdateDiagramMetadata(c *gin.Context) {
	projectIDStr := c.Param("project_id")
	ctx := c.Request.Context()
	projectID, err := strconv.ParseUint(projectIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	idStr := c.Param("diagram_id")
	diagramID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid diagram ID"})
		return
	}

	var updateDTO dto.UpdateDiagramMetadataRequest
	if err := c.ShouldBindJSON(&updateDTO); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	updatedDiagram, err := h.DiagramService.UpdateDiagramMetadata(ctx, uint(diagramID), uint(projectID), updateDTO.Name, updateDTO.TargetID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrAccessDenied) {
			h.logger.Warn("Diagram not found or access denied for update", slog.Uint64("diagram_id", diagramID), slog.Uint64("project_id", projectID), slog.String("error", err.Error()))
			c.JSON(http.StatusNotFound, gin.H{"error": "Diagram not found"})
			return
		}
		h.logger.Error("Failed to update diagram metadata", slog.Uint64("diagram_id", diagramID), slog.Uint64("project_id", projectID), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	h.logger.Info("Diagram metadata updated successfully", slog.Uint64("diagram_id", diagramID), slog.Uint64("project_id", projectID))

	c.JSON(http.StatusOK, dto.ToDiagramResponse(updatedDiagram))
}

// DeleteDiagram handles deleting a Diagram by ID
// @Summary Delete diagram by ID
// @Description Delete a diagram and its elements
// @Tags diagrams
// @Param project_id path int true "Project ID"
// @Param diagram_id path int true "Diagram ID"
// @Success 204 "No Content"
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id}/diagrams/{diagram_id} [delete]
func (h *DiagramHandler) DeleteDiagram(c *gin.Context) {
	projectIDStr := c.Param("project_id")
	ctx := c.Request.Context()
	projectID, err := strconv.ParseUint(projectIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	idStr := c.Param("diagram_id")
	diagramID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid diagram ID"})
		return
	}
	if err := h.DiagramService.DeleteDiagram(ctx, uint(diagramID), uint(projectID)); err != nil {
		if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrAccessDenied) {
			h.logger.Warn("Diagram not found or access denied for deletion", slog.Uint64("diagram_id", diagramID), slog.Uint64("project_id", projectID), slog.String("error", err.Error()))
			c.JSON(http.StatusNotFound, gin.H{"error": "Diagram not found"})
			return
		}
		h.logger.Error("Failed to delete diagram", slog.Uint64("diagram_id", diagramID), slog.Uint64("project_id", projectID), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	h.logger.Info("Diagram deleted successfully", slog.Uint64("diagram_id", diagramID), slog.Uint64("project_id", projectID))

	c.JSON(http.StatusNoContent, gin.H{})
}

// ListDiagrams handles listing all Diagrams
// @Summary List all diagrams
// @Description Get all diagrams in the system with pagination support
// @Tags diagrams
// @Produce json
// @Param project_id path int true "Project ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Page limit (max 100)" default(10)
// @Success 200 {object} dto.PaginatedResponse
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id}/diagrams [get]
func (h *DiagramHandler) ListDiagrams(c *gin.Context) {
	projectIDStr := c.Param("project_id")
	ctx := c.Request.Context()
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

	Diagrams, total, err := h.DiagramService.ListDiagramsByProjectID(ctx, uint(projectID), query.Page, query.Limit)
	if err != nil {
		h.logger.Error("Failed to list diagrams", slog.Uint64("project_id", projectID), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	c.JSON(http.StatusOK, dto.PaginatedResponse{
		Total: total,
		Page:  query.Page,
		Limit: query.Limit,
		Data:  dto.ToDiagramResponseList(Diagrams),
	})
}

// SaveDiagramData handles saving the data of a diagram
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
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id}/diagrams/{diagram_id}/data [put]
func (h *DiagramHandler) SaveDiagramData(c *gin.Context) {
	projectIDStr := c.Param("project_id")
	ctx := c.Request.Context()
	projectID, err := strconv.ParseUint(projectIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	idStr := c.Param("diagram_id")
	diagramID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid diagram ID"})
		return
	}

	var dataDTO dto.DiagramDataRequest
	if err := c.ShouldBindJSON(&dataDTO); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	updatedDiagram, err := h.DiagramService.SaveDiagramData(ctx, uint(diagramID), uint(projectID), dataDTO.ToModel())
	if err != nil {
		if errors.Is(err, domain.ErrInvalidData) {
			h.logger.Warn("Invalid diagram data provided", slog.Uint64("diagram_id", diagramID), slog.Uint64("project_id", projectID), slog.String("error", err.Error()))
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid diagram data"})
			return
		}
		if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrAccessDenied) {
			h.logger.Warn("Diagram not found or access denied for saving data", slog.Uint64("diagram_id", diagramID), slog.Uint64("project_id", projectID), slog.String("error", err.Error()))
			c.JSON(http.StatusNotFound, gin.H{"error": "Diagram not found"})
			return
		}
		h.logger.Error("Failed to save diagram data", slog.Uint64("diagram_id", diagramID), slog.Uint64("project_id", projectID), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	h.logger.Info("Diagram data saved successfully", slog.Uint64("diagram_id", diagramID), slog.Uint64("project_id", projectID))

	c.JSON(http.StatusOK, dto.ToDiagramResponse(updatedDiagram))
}

// ValidateDiagramData handles validating the data of a diagram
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
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id}/diagrams/{diagram_id}/validate [put]
func (h *DiagramHandler) ValidateDiagramData(c *gin.Context) {
	projectIDStr := c.Param("project_id")
	ctx := c.Request.Context()
	projectID, err := strconv.ParseUint(projectIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	idStr := c.Param("diagram_id")
	diagramID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid diagram ID"})
		return
	}

	var dataDTO dto.DiagramDataRequest
	if err := c.ShouldBindJSON(&dataDTO); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	validationResult, err := h.DiagramService.ValidateDiagramData(ctx, uint(diagramID), uint(projectID), dataDTO.ToModel())
	if err != nil {
		if errors.Is(err, domain.ErrInvalidData) {
			h.logger.Warn("Invalid diagram data provided", slog.Uint64("diagram_id", diagramID), slog.Uint64("project_id", projectID), slog.String("error", err.Error()))
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid diagram data"})
			return
		}
		if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrAccessDenied) {
			h.logger.Warn("Diagram not found or access denied for validating data", slog.Uint64("diagram_id", diagramID), slog.Uint64("project_id", projectID), slog.String("error", err.Error()))
			c.JSON(http.StatusNotFound, gin.H{"error": "Diagram not found"})
			return
		}
		h.logger.Error("Failed to validate diagram data", slog.Uint64("diagram_id", diagramID), slog.Uint64("project_id", projectID), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	h.logger.Info("Diagram data validated successfully", slog.Uint64("diagram_id", diagramID), slog.Uint64("project_id", projectID))

	c.JSON(http.StatusOK, dto.ToValidationResult(validationResult))
}