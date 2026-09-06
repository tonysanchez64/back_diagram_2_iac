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

type TargetService interface {
	CreateTarget(ctx context.Context, target *domain.Target) (*domain.Target, error)
	GetTargetByID(ctx context.Context, id uint) (*domain.Target, error)
	UpdateTarget(ctx context.Context, id uint, name *string) (*domain.Target, error)
	RotateCredentials(ctx context.Context, id uint, creds domain.Credentials) (*domain.Target, error)
	DeleteTarget(ctx context.Context, id uint) error
	ListTargets(ctx context.Context, page, limit int) ([]*domain.Target, int64, error)
}

type TargetHandler struct {
	targetService TargetService
	logger        *slog.Logger
}

func NewTargetHandler(targetService TargetService, logger *slog.Logger) *TargetHandler {
	return &TargetHandler{
		targetService: targetService,
		logger:        logger,
	}
}

// CreateTarget handles the creation of a new deployment target
// @Summary Create a new deployment target
// @Tags targets
// @Accept json
// @Produce json
// @Param target body dto.CreateTargetRequest true "Target payload"
// @Success 201 {object} dto.TargetResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /targets [post]
func (h *TargetHandler) CreateTarget(c *gin.Context) {
	var req dto.CreateTargetRequest
	ctx := c.Request.Context()

	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("TargetHandler.CreateTarget - invalid payload", slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	model, err := req.ToModel()
	if err != nil {
		h.logger.Warn("TargetHandler.CreateTarget - invalid model transformation", slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	created, err := h.targetService.CreateTarget(ctx, model)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidData) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		h.logger.Error("TargetHandler.CreateTarget - failed to create target", slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create target"})
		return
	}

	c.JSON(http.StatusCreated, dto.ToTargetResponse(created))
}

// GetTargetByID retrieves a target by ID
// @Summary Get target by ID
// @Tags targets
// @Produce json
// @Param id path string true "Target ID"
// @Success 200 {object} dto.TargetResponse
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /targets/{id} [get]
func (h *TargetHandler) GetTargetByID(c *gin.Context) {
	idStr := c.Param("id")
	targetID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid target ID"})
		return
	}
	ctx := c.Request.Context()

	target, err := h.targetService.GetTargetByID(ctx, uint(targetID))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "target not found"})
			return
		}
		h.logger.Error("TargetHandler.GetTargetByID - error fetching target", slog.Uint64("id", targetID), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch target"})
		return
	}

	c.JSON(http.StatusOK, dto.ToTargetResponse(target))
}

// UpdateTarget handles updating a target's name or credentials
// @Summary Update a target
// @Tags targets
// @Accept json
// @Produce json
// @Param id path string true "Target ID"
// @Param target body dto.UpdateTargetRequest true "Update payload"
// @Success 200 {object} dto.TargetResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /targets/{id} [put]
func (h *TargetHandler) UpdateTarget(c *gin.Context) {
	idStr := c.Param("id")
	targetID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid target ID"})
		return
	}
	ctx := c.Request.Context()

	var req dto.UpdateTargetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("TargetHandler.UpdateTarget - invalid payload", slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.targetService.UpdateTarget(ctx, uint(targetID), req.Name)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "target not found"})
			return
		}
		h.logger.Error("TargetHandler.UpdateTarget - error updating target", slog.Uint64("id", targetID), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update target"})
		return
	}

	c.JSON(http.StatusOK, dto.ToTargetResponse(updated))
}

// RotateCredentials rotates credentials for an existing target
// @Summary Rotate target credentials
// @Tags targets
// @Accept json
// @Produce json
// @Param id path string true "Target ID"
// @Param request body dto.RotateTargetCredentialsRequest true "New credentials payload"
// @Success 200 {object} dto.TargetResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /targets/{id}/rotate-credentials [post]
func (h *TargetHandler) RotateCredentials(c *gin.Context) {
	idStr := c.Param("id")
	targetID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid target ID"})
		return
	}
	ctx := c.Request.Context()

	var req dto.RotateTargetCredentialsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("TargetHandler.RotateCredentials - invalid payload", slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	parsedCreds, err := req.ToCredentials()
	if err != nil {
		h.logger.Warn("TargetHandler.RotateCredentials - invalid credentials format", slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.targetService.RotateCredentials(ctx, uint(targetID), parsedCreds)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "target not found"})
			return
		}
		if errors.Is(err, domain.ErrInvalidData) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		h.logger.Error("TargetHandler.RotateCredentials - error rotating credentials", slog.Uint64("id", targetID), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to rotate credentials"})
		return
	}

	c.JSON(http.StatusOK, dto.ToTargetResponse(updated))
}

// DeleteTarget deletes a target by ID
// @Summary Delete target
// @Tags targets
// @Param id path string true "Target ID"
// @Success 200 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /targets/{id} [delete]
func (h *TargetHandler) DeleteTarget(c *gin.Context) {
	idStr := c.Param("id")
	targetID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid target ID"})
		return
	}
	ctx := c.Request.Context()

	if err := h.targetService.DeleteTarget(ctx, uint(targetID)); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "target not found"})
			return
		}
		h.logger.Error("TargetHandler.DeleteTarget - error deleting target", slog.Uint64("id", targetID), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete target"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "target deleted successfully"})
}

// ListTargets lists all deployment targets with pagination
// @Summary List targets
// @Tags targets
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} dto.PaginatedResponse
// @Failure 500 {object} map[string]string
// @Router /targets [get]
func (h *TargetHandler) ListTargets(c *gin.Context) {
	ctx := c.Request.Context()
	var pagination dto.PaginationQuery
	if err := c.ShouldBindQuery(&pagination); err != nil {
		h.logger.Warn("TargetHandler.ListTargets - invalid pagination params", slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pagination parameters"})
		return
	}

	pagination.SetDefaults()

	targets, total, err := h.targetService.ListTargets(ctx, pagination.Page, pagination.Limit)
	if err != nil {
		h.logger.Error("TargetHandler.ListTargets - error listing targets", slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list targets"})
		return
	}

	targetResponses := dto.ToTargetResponseList(targets)
	response := dto.PaginatedResponse{
		Total: total,
		Page:  pagination.Page,
		Limit: pagination.Limit,
		Data:  targetResponses,
	}

	c.JSON(http.StatusOK, response)
}
