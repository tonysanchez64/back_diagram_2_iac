package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/tonysanchez64/diagram2iac/internal/database/models"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"github.com/tonysanchez64/diagram2iac/internal/dto"
	"github.com/tonysanchez64/diagram2iac/internal/handlers"
	"github.com/tonysanchez64/diagram2iac/internal/repository"
	"github.com/tonysanchez64/diagram2iac/internal/services"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupProjectTestRouter(t *testing.T) (*gin.Engine, *gorm.DB, *repository.GormProjectRepo) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	assert.NoError(t, err)

	err = db.AutoMigrate(&models.UserModel{}, &models.ProjectModel{}, &models.DiagramModel{}, &models.TargetModel{}, &models.DeploymentModel{})
	assert.NoError(t, err)

	projectRepo := repository.NewGormProjectRepo(db)
	projectService := services.NewProjectService(projectRepo)

	discardLogger := slog.New(slog.NewTextHandler(io.Discard, nil))
	projectHandler := handlers.NewProjectHandler(projectService, discardLogger)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("userID", "user-test-123")
		c.Next()
	})
	api := r.Group("/api/v1")
	{
		projects := api.Group("/projects")
		{
			projects.POST("", projectHandler.Create)
			projects.GET("", projectHandler.List)
			projects.GET("/:project_id", projectHandler.GetByID)
			projects.PATCH("/:project_id", projectHandler.UpdateMetadata)
			projects.DELETE("/:project_id", projectHandler.Delete)
		}
	}

	return r, db, projectRepo
}

func TestCreateProject_Success(t *testing.T) {
	router, db, _ := setupProjectTestRouter(t)

	reqPayload := dto.CreateProjectRequest{
		Name:        "New IaC Project",
		Description: "AWS Infrastructure Design",
	}
	bodyBytes, _ := json.Marshal(reqPayload)

	req, _ := http.NewRequest("POST", "/api/v1/projects", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusCreated, resp.Code)

	var projectResp dto.ProjectResponse
	err := json.Unmarshal(resp.Body.Bytes(), &projectResp)
	assert.NoError(t, err)
	assert.Equal(t, "New IaC Project", projectResp.Name)
	assert.Equal(t, "AWS Infrastructure Design", projectResp.Description)
	assert.NotZero(t, projectResp.ID)

	// Verify persistence in DB
	var dbProject models.ProjectModel
	err = db.First(&dbProject, projectResp.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, "New IaC Project", dbProject.Name)
}

func TestCreateProject_BadRequest_EmptyName(t *testing.T) {
	router, _, _ := setupProjectTestRouter(t)

	reqPayload := dto.CreateProjectRequest{
		Name:        "", // Empty name fails validation
		Description: "Description",
	}
	bodyBytes, _ := json.Marshal(reqPayload)

	req, _ := http.NewRequest("POST", "/api/v1/projects", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusBadRequest, resp.Code)
}

func TestGetProjectByID_Success(t *testing.T) {
	router, _, projectRepo := setupProjectTestRouter(t)
	ctx := context.Background()

	project, err := domain.NewProject("user-test-123", "Existing Project", "Description")
	assert.NoError(t, err)
	err = projectRepo.Create(ctx, project)
	assert.NoError(t, err)

	req, _ := http.NewRequest("GET", "/api/v1/projects/1", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var projectResp dto.ProjectResponse
	err = json.Unmarshal(resp.Body.Bytes(), &projectResp)
	assert.NoError(t, err)
	assert.Equal(t, project.ID, projectResp.ID)
	assert.Equal(t, "Existing Project", projectResp.Name)
}

func TestGetProjectByID_NotFound(t *testing.T) {
	router, _, _ := setupProjectTestRouter(t)

	req, _ := http.NewRequest("GET", "/api/v1/projects/9999", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusNotFound, resp.Code)
}

func TestListProjects_Success(t *testing.T) {
	router, _, projectRepo := setupProjectTestRouter(t)
	ctx := context.Background()

	p1, _ := domain.NewProject("user-test-123", "Project A", "Desc A")
	p2, _ := domain.NewProject("user-test-123", "Project B", "Desc B")
	projectRepo.Create(ctx, p1)
	projectRepo.Create(ctx, p2)

	req, _ := http.NewRequest("GET", "/api/v1/projects?page=1&limit=10", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var paginatedResp dto.PaginatedResponse
	err := json.Unmarshal(resp.Body.Bytes(), &paginatedResp)
	assert.NoError(t, err)
	assert.Equal(t, int64(2), paginatedResp.Total)
	assert.Equal(t, 1, paginatedResp.Page)
}

func TestUpdateProjectMetadata_Success(t *testing.T) {
	router, _, projectRepo := setupProjectTestRouter(t)
	ctx := context.Background()

	project, _ := domain.NewProject("user-test-123", "Original Name", "Original Desc")
	projectRepo.Create(ctx, project)

	newName := "Updated Name"
	reqPayload := dto.UpdateProjectMetadataRequest{
		Name: &newName,
	}
	bodyBytes, _ := json.Marshal(reqPayload)

	req, _ := http.NewRequest("PATCH", "/api/v1/projects/1", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var projectResp dto.ProjectResponse
	err := json.Unmarshal(resp.Body.Bytes(), &projectResp)
	assert.NoError(t, err)
	assert.Equal(t, "Updated Name", projectResp.Name)
}

func TestDeleteProject_Success(t *testing.T) {
	router, db, projectRepo := setupProjectTestRouter(t)
	ctx := context.Background()

	project, _ := domain.NewProject("user-test-123", "To Be Deleted", "Desc")
	projectRepo.Create(ctx, project)

	req, _ := http.NewRequest("DELETE", "/api/v1/projects/1", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusNoContent, resp.Code)

	// Verify project was soft deleted in DB
	var count int64
	db.Model(&models.ProjectModel{}).Where("id = ?", project.ID).Count(&count)
	assert.Equal(t, int64(0), count)
}
