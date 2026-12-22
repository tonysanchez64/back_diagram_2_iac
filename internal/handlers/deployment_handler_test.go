package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"github.com/tonysanchez64/diagram2iac/internal/dto"
	"github.com/tonysanchez64/diagram2iac/internal/handlers"
)

// mockDeploymentService implements handlers.DeploymentService for unit testing the HTTP layer.
type mockDeploymentService struct {
	deployFn          func(ctx context.Context, diagramID uint, targetID uint, projectID uint, userID string) (*domain.Deployment, error)
	getByIDFn         func(ctx context.Context, id uint, projectID uint, diagramID uint, userID string) (*domain.Deployment, error)
	listByDiagramIDFn func(ctx context.Context, projectID uint, diagramID uint, userID string, page, limit int) ([]*domain.Deployment, int64, error)
	syncStatusFn      func(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) (*domain.Deployment, error)
	cancelFn          func(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) error
	destroyFn         func(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) (*domain.Deployment, error)
	logsFn            func(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) ([]domain.LogEntry, error)
}

func (m *mockDeploymentService) Deploy(ctx context.Context, diagramID uint, targetID uint, projectID uint, userID string) (*domain.Deployment, error) {
	if m.deployFn != nil {
		return m.deployFn(ctx, diagramID, targetID, projectID, userID)
	}
	d := domain.NewDeployment(diagramID, targetID)
	d.ID = 1
	return d, nil
}

func (m *mockDeploymentService) GetByID(ctx context.Context, id uint, projectID uint, diagramID uint, userID string) (*domain.Deployment, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id, projectID, diagramID, userID)
	}
	d := domain.NewDeployment(diagramID, 10)
	d.ID = id
	return d, nil
}

func (m *mockDeploymentService) ListByDiagramID(ctx context.Context, projectID uint, diagramID uint, userID string, page, limit int) ([]*domain.Deployment, int64, error) {
	if m.listByDiagramIDFn != nil {
		return m.listByDiagramIDFn(ctx, projectID, diagramID, userID, page, limit)
	}
	return nil, 0, nil
}

func (m *mockDeploymentService) SyncStatus(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) (*domain.Deployment, error) {
	if m.syncStatusFn != nil {
		return m.syncStatusFn(ctx, deploymentID, projectID, diagramID, userID)
	}
	d := domain.NewDeployment(diagramID, 10)
	d.ID = deploymentID
	return d, nil
}

func (m *mockDeploymentService) Cancel(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) error {
	if m.cancelFn != nil {
		return m.cancelFn(ctx, deploymentID, projectID, diagramID, userID)
	}
	return nil
}

func (m *mockDeploymentService) Destroy(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) (*domain.Deployment, error) {
	if m.destroyFn != nil {
		return m.destroyFn(ctx, deploymentID, projectID, diagramID, userID)
	}
	d := domain.NewDeployment(diagramID, 10)
	d.ID = deploymentID
	return d, nil
}

func (m *mockDeploymentService) Logs(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) ([]domain.LogEntry, error) {
	if m.logsFn != nil {
		return m.logsFn(ctx, deploymentID, projectID, diagramID, userID)
	}
	return []domain.LogEntry{}, nil
}

func setupHandlerRouter(service handlers.DeploymentService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	discardLogger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := handlers.NewDeploymentHandler(service, discardLogger)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("userID", "user-test-123")
		c.Next()
	})
	api := r.Group("/api/v1")
	{
		diagramDeployments := api.Group("/projects/:project_id/diagrams/:diagram_id/deployments")
		{
			diagramDeployments.POST("", handler.Deploy)
			diagramDeployments.GET("", handler.ListByDiagramID)
			diagramDeployments.GET("/:deployment_id", handler.GetByID)
			diagramDeployments.GET("/:deployment_id/status", handler.SyncStatus)
			diagramDeployments.POST("/:deployment_id/cancel", handler.Cancel)
			diagramDeployments.POST("/:deployment_id/destroy", handler.Destroy)
			diagramDeployments.GET("/:deployment_id/logs", handler.Logs)
		}
	}
	return r
}

// -----------------------------------------------------------------------------
// Tests for Deploy
// -----------------------------------------------------------------------------

func TestDeploymentHandler_Deploy_Success(t *testing.T) {
	service := &mockDeploymentService{
		deployFn: func(ctx context.Context, diagramID uint, targetID uint, projectID uint, userID string) (*domain.Deployment, error) {
			assert.Equal(t, uint(5), diagramID)
			assert.Equal(t, uint(10), targetID)
			assert.Equal(t, uint(1), projectID)
			d := domain.NewDeployment(diagramID, targetID)
			d.ID = 42
			return d, nil
		},
	}
	router := setupHandlerRouter(service)

	body := bytes.NewBufferString(`{"target_id": 10}`)
	req, _ := http.NewRequest("POST", "/api/v1/projects/1/diagrams/5/deployments", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusCreated, resp.Code)

	var res dto.DeploymentResponse
	err := json.Unmarshal(resp.Body.Bytes(), &res)
	require.NoError(t, err)
	assert.Equal(t, uint(42), res.ID)
	assert.Equal(t, uint(5), res.DiagramID)
	assert.Equal(t, uint(10), res.TargetID)
	assert.Equal(t, string(domain.DeploymentStatusPending), res.Status)
}

func TestDeploymentHandler_Deploy_InvalidPayload(t *testing.T) {
	router := setupHandlerRouter(&mockDeploymentService{})

	body := bytes.NewBufferString(`{"invalid_key": true}`)
	req, _ := http.NewRequest("POST", "/api/v1/projects/1/diagrams/5/deployments", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusBadRequest, resp.Code)
}

func TestDeploymentHandler_Deploy_InvalidPathParams(t *testing.T) {
	router := setupHandlerRouter(&mockDeploymentService{})

	// Invalid diagram_id
	body := bytes.NewBufferString(`{"target_id": 10}`)
	req, _ := http.NewRequest("POST", "/api/v1/projects/1/diagrams/abc/deployments", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusBadRequest, resp.Code)

	// Invalid project_id
	req2, _ := http.NewRequest("POST", "/api/v1/projects/abc/diagrams/1/deployments", bytes.NewBufferString(`{"target_id": 10}`))
	req2.Header.Set("Content-Type", "application/json")
	resp2 := httptest.NewRecorder()
	router.ServeHTTP(resp2, req2)
	assert.Equal(t, http.StatusBadRequest, resp2.Code)
}

func TestDeploymentHandler_Deploy_NotFound(t *testing.T) {
	service := &mockDeploymentService{
		deployFn: func(ctx context.Context, diagramID uint, targetID uint, projectID uint, userID string) (*domain.Deployment, error) {
			return nil, domain.ErrNotFound
		},
	}
	router := setupHandlerRouter(service)

	body := bytes.NewBufferString(`{"target_id": 99}`)
	req, _ := http.NewRequest("POST", "/api/v1/projects/1/diagrams/1/deployments", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusNotFound, resp.Code)
}

func TestDeploymentHandler_Deploy_InvalidDiagramState(t *testing.T) {
	service := &mockDeploymentService{
		deployFn: func(ctx context.Context, diagramID uint, targetID uint, projectID uint, userID string) (*domain.Deployment, error) {
			return nil, fmt.Errorf("%w: diagram must be validated", domain.ErrInvalidStatusTransition)
		},
	}
	router := setupHandlerRouter(service)

	body := bytes.NewBufferString(`{"target_id": 10}`)
	req, _ := http.NewRequest("POST", "/api/v1/projects/1/diagrams/1/deployments", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusConflict, resp.Code)
}

func TestDeploymentHandler_Deploy_InternalError(t *testing.T) {
	service := &mockDeploymentService{
		deployFn: func(ctx context.Context, diagramID uint, targetID uint, projectID uint, userID string) (*domain.Deployment, error) {
			return nil, errors.New("database connection failed")
		},
	}
	router := setupHandlerRouter(service)

	body := bytes.NewBufferString(`{"target_id": 10}`)
	req, _ := http.NewRequest("POST", "/api/v1/projects/1/diagrams/1/deployments", body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusInternalServerError, resp.Code)
}

// -----------------------------------------------------------------------------
// Tests for GetByID
// -----------------------------------------------------------------------------

func TestDeploymentHandler_GetByID_Success(t *testing.T) {
	service := &mockDeploymentService{
		getByIDFn: func(ctx context.Context, id uint, projectID uint, diagramID uint, userID string) (*domain.Deployment, error) {
			d := domain.NewDeployment(diagramID, 10)
			d.ID = id
			d.StatusReason = "Provisioning resources"
			return d, nil
		},
	}
	router := setupHandlerRouter(service)

	req, _ := http.NewRequest("GET", "/api/v1/projects/1/diagrams/2/deployments/100", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var res dto.DeploymentResponse
	err := json.Unmarshal(resp.Body.Bytes(), &res)
	require.NoError(t, err)
	assert.Equal(t, uint(100), res.ID)
	assert.Equal(t, uint(2), res.DiagramID)
	assert.Equal(t, "Provisioning resources", res.StatusReason)
}

func TestDeploymentHandler_GetByID_NotFound(t *testing.T) {
	service := &mockDeploymentService{
		getByIDFn: func(ctx context.Context, id uint, projectID uint, diagramID uint, userID string) (*domain.Deployment, error) {
			return nil, domain.ErrNotFound
		},
	}
	router := setupHandlerRouter(service)

	req, _ := http.NewRequest("GET", "/api/v1/projects/1/diagrams/2/deployments/999", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusNotFound, resp.Code)
}

func TestDeploymentHandler_GetByID_InvalidIDs(t *testing.T) {
	router := setupHandlerRouter(&mockDeploymentService{})

	// Invalid deployment_id
	req, _ := http.NewRequest("GET", "/api/v1/projects/1/diagrams/2/deployments/abc", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusBadRequest, resp.Code)
}

func TestDeploymentHandler_GetByID_InternalError(t *testing.T) {
	service := &mockDeploymentService{
		getByIDFn: func(ctx context.Context, id uint, projectID uint, diagramID uint, userID string) (*domain.Deployment, error) {
			return nil, errors.New("db error")
		},
	}
	router := setupHandlerRouter(service)

	req, _ := http.NewRequest("GET", "/api/v1/projects/1/diagrams/2/deployments/1", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusInternalServerError, resp.Code)
}

// -----------------------------------------------------------------------------
// Tests for ListByDiagramID
// -----------------------------------------------------------------------------

func TestDeploymentHandler_ListByDiagramID_Success(t *testing.T) {
	d1 := domain.NewDeployment(2, 1)
	d1.ID = 1
	d2 := domain.NewDeployment(2, 2)
	d2.ID = 2

	service := &mockDeploymentService{
		listByDiagramIDFn: func(ctx context.Context, projectID uint, diagramID uint, userID string, page, limit int) ([]*domain.Deployment, int64, error) {
			assert.Equal(t, 1, page)
			assert.Equal(t, 2, limit)
			return []*domain.Deployment{d1, d2}, 2, nil
		},
	}
	router := setupHandlerRouter(service)

	req, _ := http.NewRequest("GET", "/api/v1/projects/1/diagrams/2/deployments?page=1&limit=2", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var paginatedResp dto.PaginatedResponse
	err := json.Unmarshal(resp.Body.Bytes(), &paginatedResp)
	require.NoError(t, err)
	assert.Equal(t, int64(2), paginatedResp.Total)
	assert.Equal(t, 1, paginatedResp.Page)
	assert.Equal(t, 2, paginatedResp.Limit)
}

func TestDeploymentHandler_ListByDiagramID_InvalidPagination(t *testing.T) {
	router := setupHandlerRouter(&mockDeploymentService{})

	// Limit > 100 violates binding validation
	req, _ := http.NewRequest("GET", "/api/v1/projects/1/diagrams/2/deployments?limit=101", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusBadRequest, resp.Code)
}

func TestDeploymentHandler_ListByDiagramID_EmptyList(t *testing.T) {
	service := &mockDeploymentService{
		listByDiagramIDFn: func(ctx context.Context, projectID uint, diagramID uint, userID string, page, limit int) ([]*domain.Deployment, int64, error) {
			return []*domain.Deployment{}, 0, nil
		},
	}
	router := setupHandlerRouter(service)

	req, _ := http.NewRequest("GET", "/api/v1/projects/1/diagrams/2/deployments", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var paginatedResp dto.PaginatedResponse
	err := json.Unmarshal(resp.Body.Bytes(), &paginatedResp)
	require.NoError(t, err)
	assert.Equal(t, int64(0), paginatedResp.Total)
}

func TestDeploymentHandler_ListByDiagramID_InternalError(t *testing.T) {
	service := &mockDeploymentService{
		listByDiagramIDFn: func(ctx context.Context, projectID uint, diagramID uint, userID string, page, limit int) ([]*domain.Deployment, int64, error) {
			return nil, 0, errors.New("db error")
		},
	}
	router := setupHandlerRouter(service)

	req, _ := http.NewRequest("GET", "/api/v1/projects/1/diagrams/2/deployments", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusInternalServerError, resp.Code)
}

// -----------------------------------------------------------------------------
// Tests for SyncStatus
// -----------------------------------------------------------------------------

func TestDeploymentHandler_SyncStatus_Success(t *testing.T) {
	service := &mockDeploymentService{
		syncStatusFn: func(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) (*domain.Deployment, error) {
			d := domain.NewDeployment(diagramID, 1)
			d.ID = deploymentID
			d.Status = domain.DeploymentStatusSuccess
			d.StatusReason = "Stack creation completed"
			return d, nil
		},
	}
	router := setupHandlerRouter(service)

	req, _ := http.NewRequest("GET", "/api/v1/projects/1/diagrams/2/deployments/50/status", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var res dto.DeploymentResponse
	err := json.Unmarshal(resp.Body.Bytes(), &res)
	require.NoError(t, err)
	assert.Equal(t, uint(50), res.ID)
	assert.Equal(t, string(domain.DeploymentStatusSuccess), res.Status)
	assert.Equal(t, "Stack creation completed", res.StatusReason)
}

func TestDeploymentHandler_SyncStatus_NotFound(t *testing.T) {
	service := &mockDeploymentService{
		syncStatusFn: func(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) (*domain.Deployment, error) {
			return nil, domain.ErrNotFound
		},
	}
	router := setupHandlerRouter(service)

	req, _ := http.NewRequest("GET", "/api/v1/projects/1/diagrams/2/deployments/999/status", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusNotFound, resp.Code)
}

func TestDeploymentHandler_SyncStatus_InternalError(t *testing.T) {
	service := &mockDeploymentService{
		syncStatusFn: func(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) (*domain.Deployment, error) {
			return nil, errors.New("sync failed")
		},
	}
	router := setupHandlerRouter(service)

	req, _ := http.NewRequest("GET", "/api/v1/projects/1/diagrams/2/deployments/1/status", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusInternalServerError, resp.Code)
}

// -----------------------------------------------------------------------------
// Tests for Cancel
// -----------------------------------------------------------------------------

func TestDeploymentHandler_Cancel_Success(t *testing.T) {
	called := false
	service := &mockDeploymentService{
		cancelFn: func(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) error {
			assert.Equal(t, uint(10), deploymentID)
			called = true
			return nil
		},
	}
	router := setupHandlerRouter(service)

	req, _ := http.NewRequest("POST", "/api/v1/projects/1/diagrams/2/deployments/10/cancel", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)
	assert.True(t, called)

	var res map[string]string
	err := json.Unmarshal(resp.Body.Bytes(), &res)
	require.NoError(t, err)
	assert.Equal(t, "Deployment cancelled successfully", res["message"])
}

func TestDeploymentHandler_Cancel_InvalidState(t *testing.T) {
	service := &mockDeploymentService{
		cancelFn: func(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) error {
			return fmt.Errorf("%w: cannot cancel finished deployment", domain.ErrInvalidStatusTransition)
		},
	}
	router := setupHandlerRouter(service)

	req, _ := http.NewRequest("POST", "/api/v1/projects/1/diagrams/2/deployments/10/cancel", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusConflict, resp.Code)
}

func TestDeploymentHandler_Cancel_NotFound(t *testing.T) {
	service := &mockDeploymentService{
		cancelFn: func(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) error {
			return domain.ErrNotFound
		},
	}
	router := setupHandlerRouter(service)

	req, _ := http.NewRequest("POST", "/api/v1/projects/1/diagrams/2/deployments/999/cancel", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusNotFound, resp.Code)
}

func TestDeploymentHandler_Cancel_InternalError(t *testing.T) {
	service := &mockDeploymentService{
		cancelFn: func(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) error {
			return errors.New("unexpected error")
		},
	}
	router := setupHandlerRouter(service)

	req, _ := http.NewRequest("POST", "/api/v1/projects/1/diagrams/2/deployments/10/cancel", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusInternalServerError, resp.Code)
}

// -----------------------------------------------------------------------------
// Tests for Destroy
// -----------------------------------------------------------------------------

func TestDeploymentHandler_Destroy_Success(t *testing.T) {
	service := &mockDeploymentService{
		destroyFn: func(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) (*domain.Deployment, error) {
			d := domain.NewDeployment(diagramID, 1)
			d.ID = deploymentID
			d.Status = domain.DeploymentStatusPending
			d.StatusReason = "Destroy requested"
			return d, nil
		},
	}
	router := setupHandlerRouter(service)

	req, _ := http.NewRequest("POST", "/api/v1/projects/1/diagrams/2/deployments/15/destroy", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var res dto.DeploymentResponse
	err := json.Unmarshal(resp.Body.Bytes(), &res)
	require.NoError(t, err)
	assert.Equal(t, uint(15), res.ID)
}

func TestDeploymentHandler_Destroy_InvalidState(t *testing.T) {
	service := &mockDeploymentService{
		destroyFn: func(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) (*domain.Deployment, error) {
			return nil, fmt.Errorf("%w: cannot destroy in current status", domain.ErrInvalidStatusTransition)
		},
	}
	router := setupHandlerRouter(service)

	req, _ := http.NewRequest("POST", "/api/v1/projects/1/diagrams/2/deployments/15/destroy", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusConflict, resp.Code)
}

func TestDeploymentHandler_Destroy_NotFound(t *testing.T) {
	service := &mockDeploymentService{
		destroyFn: func(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) (*domain.Deployment, error) {
			return nil, domain.ErrNotFound
		},
	}
	router := setupHandlerRouter(service)

	req, _ := http.NewRequest("POST", "/api/v1/projects/1/diagrams/2/deployments/999/destroy", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusNotFound, resp.Code)
}

func TestDeploymentHandler_Destroy_InternalError(t *testing.T) {
	service := &mockDeploymentService{
		destroyFn: func(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) (*domain.Deployment, error) {
			return nil, errors.New("destroy failure")
		},
	}
	router := setupHandlerRouter(service)

	req, _ := http.NewRequest("POST", "/api/v1/projects/1/diagrams/2/deployments/15/destroy", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusInternalServerError, resp.Code)
}

// -----------------------------------------------------------------------------
// Tests for Logs
// -----------------------------------------------------------------------------

func TestDeploymentHandler_Logs_Success(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	service := &mockDeploymentService{
		logsFn: func(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) ([]domain.LogEntry, error) {
			return []domain.LogEntry{
				{Timestamp: now, Message: "[AWS::EC2::VPC] Resvpc1: CREATE_COMPLETE"},
			}, nil
		},
	}
	router := setupHandlerRouter(service)

	req, _ := http.NewRequest("GET", "/api/v1/projects/1/diagrams/2/deployments/10/logs", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var res []dto.LogEntryResponse
	err := json.Unmarshal(resp.Body.Bytes(), &res)
	require.NoError(t, err)
	require.Len(t, res, 1)
	assert.Equal(t, "[AWS::EC2::VPC] Resvpc1: CREATE_COMPLETE", res[0].Message)
}

func TestDeploymentHandler_Logs_Empty(t *testing.T) {
	service := &mockDeploymentService{
		logsFn: func(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) ([]domain.LogEntry, error) {
			return []domain.LogEntry{}, nil
		},
	}
	router := setupHandlerRouter(service)

	req, _ := http.NewRequest("GET", "/api/v1/projects/1/diagrams/2/deployments/10/logs", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var res []dto.LogEntryResponse
	err := json.Unmarshal(resp.Body.Bytes(), &res)
	require.NoError(t, err)
	assert.Empty(t, res)
}

func TestDeploymentHandler_Logs_NotFound(t *testing.T) {
	service := &mockDeploymentService{
		logsFn: func(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) ([]domain.LogEntry, error) {
			return nil, domain.ErrNotFound
		},
	}
	router := setupHandlerRouter(service)

	req, _ := http.NewRequest("GET", "/api/v1/projects/1/diagrams/2/deployments/999/logs", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusNotFound, resp.Code)
}

func TestDeploymentHandler_Logs_InternalError(t *testing.T) {
	service := &mockDeploymentService{
		logsFn: func(ctx context.Context, deploymentID, projectID, diagramID uint, userID string) ([]domain.LogEntry, error) {
			return nil, errors.New("logs error")
		},
	}
	router := setupHandlerRouter(service)

	req, _ := http.NewRequest("GET", "/api/v1/projects/1/diagrams/2/deployments/10/logs", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusInternalServerError, resp.Code)
}
