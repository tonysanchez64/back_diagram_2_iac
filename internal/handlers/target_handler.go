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
	Create(ctx context.Context, target *domain.Target) (*domain.Target, error)
	GetByID(ctx context.Context, id uint, userID string) (*domain.Target, error)
	Update(ctx context.Context, id uint, userID string, name *string) (*domain.Target, error)
	RotateCredentials(ctx context.Context, id uint, userID string, creds domain.Credentials) (*domain.Target, error)
	Delete(ctx context.Context, id uint, userID string) error
	List(ctx context.Context, userID string, page, limit int) ([]*domain.Target, int64, error)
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

func (h *TargetHandler) getUserID(c *gin.Context) (string, bool) {
	val, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return "", false
	}
	s, ok := val.(string)
	if !ok || s == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return "", false
	}
	return s, true
}

// Create handles the creation of a new deployment target
// @Summary Create a new deployment target
// @Tags targets
// @Accept json
// @Produce json
// @Param target body dto.CreateTargetRequest true "Target payload"
// @Success 201 {object} dto.TargetResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /targets [post]
func (h *TargetHandler) Create(c *gin.Context) {
	var req dto.CreateTargetRequest
	ctx := c.Request.Context()

	userID, ok := h.getUserID(c)
	if !ok {
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("TargetHandler.Create - invalid payload", slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	model, err := req.ToModel(userID)
	if err != nil {
		h.logger.Warn("TargetHandler.Create - invalid model transformation", slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	created, err := h.targetService.Create(ctx, model)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidData) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		h.logger.Error("TargetHandler.Create - failed to create target", slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create target"})
		return
	}

	c.JSON(http.StatusCreated, dto.ToTargetResponse(created))
}

// GetByID retrieves a target by ID
// @Summary Get target by ID
// @Tags targets
// @Produce json
// @Param id path string true "Target ID"
// @Success 200 {object} dto.TargetResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /targets/{id} [get]
func (h *TargetHandler) GetByID(c *gin.Context) {
	targetID, ok := h.parsePathParams(c)
	if !ok {
		return
	}
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	target, err := h.targetService.GetByID(ctx, targetID, userID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "target not found"})
			return
		}
		h.logger.Error("TargetHandler.GetByID - error fetching target", slog.Uint64("id", uint64(targetID)), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch target"})
		return
	}

	c.JSON(http.StatusOK, dto.ToTargetResponse(target))
}

// Update handles updating a target's name or credentials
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
func (h *TargetHandler) Update(c *gin.Context) {
	targetID, ok := h.parsePathParams(c)
	if !ok {
		return
	}
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	var req dto.UpdateTargetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("TargetHandler.Update - invalid payload", slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.targetService.Update(ctx, targetID, userID, req.Name)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "target not found"})
			return
		}
		h.logger.Error("TargetHandler.Update - error updating target", slog.Uint64("id", uint64(targetID)), slog.String("error", err.Error()))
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
	targetID, ok := h.parsePathParams(c)
	if !ok {
		return
	}
	userID, ok := h.getUserID(c)
	if !ok {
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

	updated, err := h.targetService.RotateCredentials(ctx, targetID, userID, parsedCreds)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "target not found"})
			return
		}
		if errors.Is(err, domain.ErrInvalidData) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		h.logger.Error("TargetHandler.RotateCredentials - error rotating credentials", slog.Uint64("id", uint64(targetID)), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to rotate credentials"})
		return
	}

	c.JSON(http.StatusOK, dto.ToTargetResponse(updated))
}

// Delete deletes a target by ID
// @Summary Delete target
// @Tags targets
// @Param id path string true "Target ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /targets/{id} [delete]
func (h *TargetHandler) Delete(c *gin.Context) {
	targetID, ok := h.parsePathParams(c)
	if !ok {
		return
	}
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	if err := h.targetService.Delete(ctx, targetID, userID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "target not found"})
			return
		}
		h.logger.Error("TargetHandler.Delete - error deleting target", slog.Uint64("id", uint64(targetID)), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete target"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "target deleted successfully"})
}

// List lists all deployment targets with pagination
// @Summary List targets
// @Tags targets
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} dto.PaginatedResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /targets [get]
func (h *TargetHandler) List(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var pagination dto.PaginationQuery
	if err := c.ShouldBindQuery(&pagination); err != nil {
		h.logger.Warn("TargetHandler.List - invalid pagination params", slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pagination parameters"})
		return
	}

	pagination.SetDefaults()

	targets, total, err := h.targetService.List(ctx, userID, pagination.Page, pagination.Limit)
	if err != nil {
		h.logger.Error("TargetHandler.List - error listing targets", slog.String("error", err.Error()))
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

func (h *TargetHandler) parsePathParams(c *gin.Context) (id uint, ok bool) {
	idStr := c.Param("id")
	targetID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid target ID"})
		return 0, false
	}
	return uint(targetID), true
}
