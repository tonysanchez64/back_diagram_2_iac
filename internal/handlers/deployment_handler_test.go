package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/tonysanchez64/diagram2iac/internal/crypto"
	"github.com/tonysanchez64/diagram2iac/internal/database/models"
	"github.com/tonysanchez64/diagram2iac/internal/deployer"
	"github.com/tonysanchez64/diagram2iac/internal/deployer/aws"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"github.com/tonysanchez64/diagram2iac/internal/dto"
	"github.com/tonysanchez64/diagram2iac/internal/handlers"
	"github.com/tonysanchez64/diagram2iac/internal/repository"
	"github.com/tonysanchez64/diagram2iac/internal/services"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupDeploymentTestRouter(t *testing.T) (*gin.Engine, *gorm.DB, *repository.GormDeploymentRepo, *domain.Project, *domain.Diagram) {
	_ = crypto.Init("12345678901234567890123456789012")
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	assert.NoError(t, err)

	err = db.AutoMigrate(&models.ProjectModel{}, &models.DiagramModel{}, &models.TargetModel{}, &models.DeploymentModel{})
	assert.NoError(t, err)

	projectRepo := repository.NewGormProjectRepo(db)
	diagramRepo := repository.NewGormDiagramRepo(db)
	targetRepo := repository.NewGormTargetRepo(db)
	deploymentRepo := repository.NewGormDeploymentRepo(db)

	projectService := services.NewProjectService(projectRepo)
	targetService := services.NewTargetService(targetRepo)
	diagramService := services.NewDiagramService(diagramRepo, projectService, targetService, nil)
	discardLogger := slog.New(slog.NewTextHandler(io.Discard, nil))
	awsDeployer := aws.NewAwsCfnDeployer()
	deployerRouter := deployer.NewDeployerRouter(awsDeployer)
	deploymentService := services.NewDeploymentService(deploymentRepo, deployerRouter, diagramService, targetService, discardLogger)

	deploymentHandler := handlers.NewDeploymentHandler(deploymentService, discardLogger)

	ctx := context.Background()
	project := &domain.Project{Name: "Test Project"}
	err = projectRepo.CreateProject(ctx, project)
	assert.NoError(t, err)

	creds := domain.AwsAccessKeyCredentials{
		AuthType:  domain.AuthTypeAWSAccessKey,
		AccessKey: "test",
		SecretKey: "test",
		Region:    "us-east-1",
	}
	target, _ := domain.NewTarget("Test Target", domain.ProviderAWS, creds)
	_ = targetRepo.CreateTarget(ctx, target)

	diagram := &domain.Diagram{Name: "Test Diagram", ProjectID: project.ID, Status: domain.DiagramStatusDraft}
	err = diagramRepo.CreateDiagram(ctx, diagram)
	assert.NoError(t, err)

	r := gin.New()
	api := r.Group("/api/v1")
	{
		diagramDeployments := api.Group("/projects/:project_id/diagrams/:diagram_id/deployments")
		{
			diagramDeployments.POST("", deploymentHandler.Deploy)
			diagramDeployments.GET("", deploymentHandler.ListDeploymentsByDiagramID)
			diagramDeployments.GET("/:deployment_id", deploymentHandler.GetDeploymentByID)
			diagramDeployments.GET("/:deployment_id/status", deploymentHandler.SyncStatus)
			diagramDeployments.POST("/:deployment_id/cancel", deploymentHandler.Cancel)
			diagramDeployments.POST("/:deployment_id/destroy", deploymentHandler.Destroy)
			diagramDeployments.GET("/:deployment_id/logs", deploymentHandler.Logs)
		}
	}

	return r, db, deploymentRepo, project, diagram
}

func TestDeploymentHandler_ListDeploymentsByDiagramID_Success(t *testing.T) {
	router, db, repo, project, diagram := setupDeploymentTestRouter(t)
	ctx := context.Background()

	// Seed 3 deployments for diagram
	for i := 1; i <= 3; i++ {
		d := domain.NewDeployment(diagram.ID, uint(i))
		err := repo.CreateDeployment(ctx, d)
		assert.NoError(t, err)
	}

	// Seed 1 deployment for diagram 2
	diagRepo := repository.NewGormDiagramRepo(db)
	d2Diag := &domain.Diagram{Name: "Diag 2", ProjectID: project.ID, Status: domain.DiagramStatusDraft}
	err := diagRepo.CreateDiagram(ctx, d2Diag)
	assert.NoError(t, err)

	d2 := domain.NewDeployment(d2Diag.ID, 1)
	err = repo.CreateDeployment(ctx, d2)
	assert.NoError(t, err)

	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments?page=1&limit=2", project.ID, diagram.ID)
	req, _ := http.NewRequest("GET", url, nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var paginatedResp dto.PaginatedResponse
	err = json.Unmarshal(resp.Body.Bytes(), &paginatedResp)
	assert.NoError(t, err)
	assert.Equal(t, int64(3), paginatedResp.Total)
	assert.Equal(t, 1, paginatedResp.Page)
	assert.Equal(t, 2, paginatedResp.Limit)

	dataList, ok := paginatedResp.Data.([]interface{})
	assert.True(t, ok)
	assert.Len(t, dataList, 2)
}

func TestDeploymentHandler_ListDeploymentsByDiagramID_InvalidDiagramID(t *testing.T) {
	router, _, _, project, _ := setupDeploymentTestRouter(t)

	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/invalid-id/deployments", project.ID)
	req, _ := http.NewRequest("GET", url, nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusBadRequest, resp.Code)
}

func TestDeploymentHandler_ListDeploymentsByDiagramID_InvalidPagination(t *testing.T) {
	router, _, _, project, diagram := setupDeploymentTestRouter(t)

	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments?limit=101", project.ID, diagram.ID)
	req, _ := http.NewRequest("GET", url, nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusBadRequest, resp.Code)
}

func TestDeploymentHandler_ListDeploymentsByDiagramID_EmptyList(t *testing.T) {
	router, db, _, project, _ := setupDeploymentTestRouter(t)
	ctx := context.Background()

	diagRepo := repository.NewGormDiagramRepo(db)
	emptyDiag := &domain.Diagram{Name: "Empty Diag", ProjectID: project.ID, Status: domain.DiagramStatusDraft}
	err := diagRepo.CreateDiagram(ctx, emptyDiag)
	assert.NoError(t, err)

	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments", project.ID, emptyDiag.ID)
	req, _ := http.NewRequest("GET", url, nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var paginatedResp dto.PaginatedResponse
	err = json.Unmarshal(resp.Body.Bytes(), &paginatedResp)
	assert.NoError(t, err)
	assert.Equal(t, int64(0), paginatedResp.Total)

	dataList, ok := paginatedResp.Data.([]interface{})
	assert.True(t, ok)
	assert.Empty(t, dataList)
}

func TestDeploymentHandler_GetDeploymentByID_Success(t *testing.T) {
	router, _, repo, project, diagram := setupDeploymentTestRouter(t)
	ctx := context.Background()

	d := domain.NewDeployment(diagram.ID, 10)
	d.StatusReason = "Provisioning resources"
	err := repo.CreateDeployment(ctx, d)
	assert.NoError(t, err)

	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/%d", project.ID, diagram.ID, d.ID)
	req, _ := http.NewRequest("GET", url, nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var res dto.DeploymentResponse
	err = json.Unmarshal(resp.Body.Bytes(), &res)
	assert.NoError(t, err)
	assert.Equal(t, d.ID, res.ID)
	assert.Equal(t, diagram.ID, res.DiagramID)
	assert.Equal(t, uint(10), res.TargetID)
	assert.Equal(t, "Provisioning resources", res.StatusReason)
}

func TestDeploymentHandler_GetDeploymentByID_NotFound(t *testing.T) {
	router, _, _, project, diagram := setupDeploymentTestRouter(t)

	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/9999", project.ID, diagram.ID)
	req, _ := http.NewRequest("GET", url, nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusNotFound, resp.Code)
}

func TestDeploymentHandler_GetDeploymentByID_DiagramMismatch_IDOR(t *testing.T) {
	router, db, repo, project, diagram := setupDeploymentTestRouter(t)
	ctx := context.Background()

	diagRepo := repository.NewGormDiagramRepo(db)
	diagram2 := &domain.Diagram{Name: "Diag 2", ProjectID: project.ID, Status: domain.DiagramStatusDraft}
	err := diagRepo.CreateDiagram(ctx, diagram2)
	assert.NoError(t, err)

	// Deployment belongs to diagram 1
	d := domain.NewDeployment(diagram.ID, 10)
	err = repo.CreateDeployment(ctx, d)
	assert.NoError(t, err)

	// Attempt to access via diagram 2
	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/%d", project.ID, diagram2.ID, d.ID)
	req, _ := http.NewRequest("GET", url, nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusNotFound, resp.Code)
}

func TestDeploymentHandler_GetDeploymentByID_InvalidDiagramID(t *testing.T) {
	router, _, _, project, _ := setupDeploymentTestRouter(t)

	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/invalid-diagram/deployments/1", project.ID)
	req, _ := http.NewRequest("GET", url, nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusBadRequest, resp.Code)
}

func TestDeploymentHandler_GetDeploymentByID_InvalidDeploymentID(t *testing.T) {
	router, _, _, project, diagram := setupDeploymentTestRouter(t)

	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/invalid-deployment", project.ID, diagram.ID)
	req, _ := http.NewRequest("GET", url, nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusBadRequest, resp.Code)
}

func TestDeploymentHandler_Deploy_Success(t *testing.T) {
	router, _, _, project, diagram := setupDeploymentTestRouter(t)

	body := bytes.NewBufferString(`{"target_id": 10}`)
	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments", project.ID, diagram.ID)
	req, _ := http.NewRequest("POST", url, body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusCreated, resp.Code)

	var res dto.DeploymentResponse
	err := json.Unmarshal(resp.Body.Bytes(), &res)
	assert.NoError(t, err)
	assert.NotZero(t, res.ID)
	assert.Equal(t, diagram.ID, res.DiagramID)
	assert.Equal(t, uint(10), res.TargetID)
	assert.Equal(t, string(domain.DeploymentStatusPending), res.Status)
}

func TestDeploymentHandler_Deploy_InvalidPayload(t *testing.T) {
	router, _, _, project, diagram := setupDeploymentTestRouter(t)

	body := bytes.NewBufferString(`{"invalid": true}`)
	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments", project.ID, diagram.ID)
	req, _ := http.NewRequest("POST", url, body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusBadRequest, resp.Code)
}

func TestDeploymentHandler_Deploy_InvalidDiagramID(t *testing.T) {
	router, _, _, project, _ := setupDeploymentTestRouter(t)

	body := bytes.NewBufferString(`{"target_id": 10}`)
	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/invalid-id/deployments", project.ID)
	req, _ := http.NewRequest("POST", url, body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusBadRequest, resp.Code)
}

func TestDeploymentHandler_Deploy_InvalidProjectID(t *testing.T) {
	router, _, _, _, diagram := setupDeploymentTestRouter(t)

	body := bytes.NewBufferString(`{"target_id": 10}`)
	url := fmt.Sprintf("/api/v1/projects/invalid-id/diagrams/%d/deployments", diagram.ID)
	req, _ := http.NewRequest("POST", url, body)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusBadRequest, resp.Code)
}

func TestDeploymentHandler_SyncStatus_Success(t *testing.T) {
	router, _, repo, project, diagram := setupDeploymentTestRouter(t)
	ctx := context.Background()

	d := domain.NewDeployment(diagram.ID, 1)
	d.Status = domain.DeploymentStatusRunning
	d.ProviderID = "cfn-123"
	err := repo.CreateDeployment(ctx, d)
	assert.NoError(t, err)

	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/%d/status", project.ID, diagram.ID, d.ID)
	req, _ := http.NewRequest("GET", url, nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var res dto.DeploymentResponse
	err = json.Unmarshal(resp.Body.Bytes(), &res)
	assert.NoError(t, err)
	assert.Equal(t, d.ID, res.ID)
}

func TestDeploymentHandler_SyncStatus_NotFound(t *testing.T) {
	router, _, _, project, diagram := setupDeploymentTestRouter(t)

	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/9999/status", project.ID, diagram.ID)
	req, _ := http.NewRequest("GET", url, nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusNotFound, resp.Code)
}

func TestDeploymentHandler_Cancel_Success(t *testing.T) {
	router, _, repo, project, diagram := setupDeploymentTestRouter(t)
	ctx := context.Background()

	d := domain.NewDeployment(diagram.ID, 1)
	d.Status = domain.DeploymentStatusRunning
	d.ProviderID = "cfn-123"
	err := repo.CreateDeployment(ctx, d)
	assert.NoError(t, err)

	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/%d/cancel", project.ID, diagram.ID, d.ID)
	req, _ := http.NewRequest("POST", url, nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var res map[string]string
	err = json.Unmarshal(resp.Body.Bytes(), &res)
	assert.NoError(t, err)
	assert.Equal(t, "Deployment cancelled successfully", res["message"])
}

func TestDeploymentHandler_Cancel_InvalidState(t *testing.T) {
	router, _, repo, project, diagram := setupDeploymentTestRouter(t)
	ctx := context.Background()

	d := domain.NewDeployment(diagram.ID, 1)
	d.Status = domain.DeploymentStatusCancelled
	err := repo.CreateDeployment(ctx, d)
	assert.NoError(t, err)

	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/%d/cancel", project.ID, diagram.ID, d.ID)
	req, _ := http.NewRequest("POST", url, nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusBadRequest, resp.Code)
}

func TestDeploymentHandler_Cancel_NotFound(t *testing.T) {
	router, _, _, project, diagram := setupDeploymentTestRouter(t)

	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/9999/cancel", project.ID, diagram.ID)
	req, _ := http.NewRequest("POST", url, nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusNotFound, resp.Code)
}

func TestDeploymentHandler_Destroy_Success(t *testing.T) {
	router, _, repo, project, diagram := setupDeploymentTestRouter(t)
	ctx := context.Background()

	d := domain.NewDeployment(diagram.ID, 1)
	d.Status = domain.DeploymentStatusSuccess
	d.ProviderID = "cfn-123"
	err := repo.CreateDeployment(ctx, d)
	assert.NoError(t, err)

	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/%d/destroy", project.ID, diagram.ID, d.ID)
	req, _ := http.NewRequest("POST", url, nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var res dto.DeploymentResponse
	err = json.Unmarshal(resp.Body.Bytes(), &res)
	assert.NoError(t, err)
	assert.Equal(t, d.ID, res.ID)
}

func TestDeploymentHandler_Destroy_NotFound(t *testing.T) {
	router, _, _, project, diagram := setupDeploymentTestRouter(t)

	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/9999/destroy", project.ID, diagram.ID)
	req, _ := http.NewRequest("POST", url, nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusNotFound, resp.Code)
}

func TestDeploymentHandler_Logs_Success(t *testing.T) {
	router, _, repo, project, diagram := setupDeploymentTestRouter(t)
	ctx := context.Background()

	d := domain.NewDeployment(diagram.ID, 1)
	d.Status = domain.DeploymentStatusRunning
	d.ProviderID = "cfn-123"
	err := repo.CreateDeployment(ctx, d)
	assert.NoError(t, err)

	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/%d/logs", project.ID, diagram.ID, d.ID)
	req, _ := http.NewRequest("GET", url, nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var res []dto.LogEntryResponse
	err = json.Unmarshal(resp.Body.Bytes(), &res)
	assert.NoError(t, err)
}

func TestDeploymentHandler_Logs_Pending(t *testing.T) {
	router, _, repo, project, diagram := setupDeploymentTestRouter(t)
	ctx := context.Background()

	d := domain.NewDeployment(diagram.ID, 1)
	d.Status = domain.DeploymentStatusPending
	err := repo.CreateDeployment(ctx, d)
	assert.NoError(t, err)

	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/%d/logs", project.ID, diagram.ID, d.ID)
	req, _ := http.NewRequest("GET", url, nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var res []dto.LogEntryResponse
	err = json.Unmarshal(resp.Body.Bytes(), &res)
	assert.NoError(t, err)
	assert.Empty(t, res)
}

func TestDeploymentHandler_Logs_NotFound(t *testing.T) {
	router, _, _, project, diagram := setupDeploymentTestRouter(t)

	url := fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/9999/logs", project.ID, diagram.ID)
	req, _ := http.NewRequest("GET", url, nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusNotFound, resp.Code)
}
