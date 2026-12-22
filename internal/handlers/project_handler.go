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

type ProjectService interface {
	Create(ctx context.Context, project *domain.Project) (*domain.Project, error)
	GetByID(ctx context.Context, id uint, userID string) (*domain.Project, error)
	UpdateMetadata(ctx context.Context, id uint, userID string, name *string, description *string) (*domain.Project, error)
	Delete(ctx context.Context, id uint, userID string) error
	List(ctx context.Context, userID string, page, limit int) ([]*domain.Project, int64, error)
}

// Handler for project-related HTTP requests
type ProjectHandler struct {
	projectService ProjectService
	logger         *slog.Logger
}

func NewProjectHandler(projectService ProjectService, logger *slog.Logger) *ProjectHandler {
	return &ProjectHandler{
		projectService: projectService,
		logger:         logger,
	}
}

// Create handles the creation of a new project
// @Summary Create a new project
// @Description Create a project logical container with name and description
// @Tags projects
// @Accept json
// @Produce json
// @Param project body dto.CreateProjectRequest true "Project creation payload"
// @Success 201 {object} dto.ProjectResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects [post]
func (h *ProjectHandler) Create(c *gin.Context) {
	var createDTO dto.CreateProjectRequest
	ctx := c.Request.Context()
	if err := c.ShouldBindJSON(&createDTO); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	userID, _ := c.Get("userID")
	userIDStr, ok := userID.(string)
	if !ok || userIDStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	project := createDTO.ToModel()
	project.UserID = userIDStr

	createdProject, err := h.projectService.Create(ctx, project)
	if err != nil {
		h.logger.Error("Failed to create project", slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	h.logger.Info("Project created successfully",
		slog.Uint64("project_id", uint64(createdProject.ID)),
		slog.String("name", createdProject.Name),
	)

	c.JSON(http.StatusCreated, dto.ToProjectResponse(createdProject))
}

// GetByID handles retrieving a project by ID
// @Summary Get project by ID
// @Description Retrieve a project using its numeric ID
// @Tags projects
// @Produce json
// @Param project_id path int true "Project ID"
// @Success 200 {object} dto.ProjectResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id} [get]
func (h *ProjectHandler) GetByID(c *gin.Context) {
	projectID, ok := h.parsePathParams(c)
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

	project, err := h.projectService.GetByID(ctx, projectID, userIDStr)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			h.logger.Warn("Project not found", slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
			c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
			return
		}
		h.logger.Error("Failed to get project", slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	c.JSON(http.StatusOK, dto.ToProjectResponse(project))
}

// UpdateMetadata handles updating an existing project's basic metadata
// @Summary Update project metadata by ID
// @Description Update project name and description dynamically (PATCH)
// @Tags projects
// @Accept json
// @Produce json
// @Param project_id path int true "Project ID"
// @Param project body dto.UpdateProjectMetadataRequest true "Project update payload"
// @Success 200 {object} dto.ProjectResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id} [patch]
func (h *ProjectHandler) UpdateMetadata(c *gin.Context) {
	projectID, ok := h.parsePathParams(c)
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

	var updateDTO dto.UpdateProjectMetadataRequest
	if err := c.ShouldBindJSON(&updateDTO); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	updatedProject, err := h.projectService.UpdateMetadata(ctx, projectID, userIDStr, updateDTO.Name, updateDTO.Description)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			h.logger.Warn("Project not found for update", slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
			c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
			return
		}
		h.logger.Error("Failed to update project metadata", slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	h.logger.Info("Project metadata updated successfully", slog.Uint64("project_id", uint64(projectID)))

	c.JSON(http.StatusOK, dto.ToProjectResponse(updatedProject))
}

// Delete handles deleting a project by ID
// @Summary Delete project by ID
// @Description Delete a project and all associated resource states
// @Tags projects
// @Param project_id path int true "Project ID"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects/{project_id} [delete]
func (h *ProjectHandler) Delete(c *gin.Context) {
	projectID, ok := h.parsePathParams(c)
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

	if err := h.projectService.Delete(ctx, projectID, userIDStr); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			h.logger.Warn("Project not found for deletion", slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
			c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
			return
		}
		h.logger.Error("Failed to delete project", slog.Uint64("project_id", uint64(projectID)), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	h.logger.Info("Project deleted successfully", slog.Uint64("project_id", uint64(projectID)))

	c.JSON(http.StatusNoContent, gin.H{})
}

// List handles listing all projects
// @Summary List all projects
// @Description Get all projects for the authenticated user with pagination support
// @Tags projects
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Page limit (max 100)" default(10)
// @Success 200 {object} dto.PaginatedResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /projects [get]
func (h *ProjectHandler) List(c *gin.Context) {
	var query dto.PaginationQuery
	ctx := c.Request.Context()
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid pagination parameters"})
		return
	}
	query.SetDefaults()

	userID, _ := c.Get("userID")
	userIDStr, ok := userID.(string)
	if !ok || userIDStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	projects, total, err := h.projectService.List(ctx, userIDStr, query.Page, query.Limit)
	if err != nil {
		h.logger.Error("Failed to list projects", slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An unexpected error occurred"})
		return
	}

	c.JSON(http.StatusOK, dto.PaginatedResponse{
		Total: total,
		Page:  query.Page,
		Limit: query.Limit,
		Data:  dto.ToProjectResponseList(projects),
	})
}

func (h *ProjectHandler) parsePathParams(c *gin.Context) (projectID uint, ok bool) {
	idStr := c.Param("project_id")
	pID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return 0, false
	}
	return uint(pID), true
}
