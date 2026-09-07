package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/tonysanchez64/diagram2iac/internal/crypto"
	"github.com/tonysanchez64/diagram2iac/internal/database/models"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"github.com/tonysanchez64/diagram2iac/internal/dto"
	"github.com/tonysanchez64/diagram2iac/internal/engine/validator"
	"github.com/tonysanchez64/diagram2iac/internal/engine/validator/provider/static"
	"github.com/tonysanchez64/diagram2iac/internal/handlers"
	"github.com/tonysanchez64/diagram2iac/internal/repository"
	"github.com/tonysanchez64/diagram2iac/internal/services"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func setupTestRouter(t *testing.T) (*gin.Engine, *gorm.DB, *domain.Project, *domain.Diagram) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	assert.NoError(t, err)

	err = db.AutoMigrate(&models.UserModel{}, &models.ProjectModel{}, &models.DiagramModel{}, &models.TargetModel{}, &models.DeploymentModel{})
	assert.NoError(t, err)

	projectRepo := repository.NewGormProjectRepo(db)
	diagramRepo := repository.NewGormDiagramRepo(db)
	enc, _ := crypto.NewAESGCMEncryptor("12345678901234567890123456789012")
	targetRepo := repository.NewGormTargetRepo(db, enc)

	ruleProvider := static.NewStaticProvider()
	valEngine := validator.NewValidationEngine(ruleProvider)

	projectService := services.NewProjectService(projectRepo)
	targetService := services.NewTargetService(targetRepo)
	diagramService := services.NewDiagramService(diagramRepo, projectService, targetService, valEngine)

	discardLogger := slog.New(slog.NewTextHandler(io.Discard, nil))
	diagramHandler := handlers.NewDiagramHandler(diagramService, discardLogger)

	ctx := context.Background()

	// Create test Project and Diagram
	project, err := domain.NewProject("user-test-123", "Test Project", "Description")
	assert.NoError(t, err)
	err = projectRepo.Create(ctx, project)
	assert.NoError(t, err)

	diagram := domain.NewDiagram("Test Diagram", domain.DiagramStatusDraft, domain.DiagramData{})
	diagram.ProjectID = project.ID
	err = diagramRepo.Create(ctx, diagram)
	assert.NoError(t, err)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("userID", "user-test-123")
		c.Next()
	})
	api := r.Group("/api/v1")
	{
		diagrams := api.Group("/projects/:project_id/diagrams")
		{
			diagrams.PUT("/:diagram_id/validate", diagramHandler.ValidateData)
		}
	}

	return r, db, project, diagram
}

func TestValidateDiagramData_Success_ValidDiagram(t *testing.T) {
	router, db, _, diagram := setupTestRouter(t)

	validPayload := dto.DiagramDataRequest{
		Nodes: []dto.NodeDTO{
			{
				ID:       "vpc-1",
				Type:     "aws_vpc",
				Position: dto.PositionDTO{X: 10, Y: 20},
				Properties: map[string]interface{}{
					"cidr_block": "10.0.0.0/16",
				},
			},
			{
				ID:       "subnet-1",
				Type:     "aws_subnet",
				Position: dto.PositionDTO{X: 30, Y: 40},
				Properties: map[string]interface{}{
					"cidr_block": "10.0.1.0/24",
				},
			},
		},
		Edges: []dto.EdgeDTO{
			{SourceID: "subnet-1", TargetID: "vpc-1"},
		},
	}

	bodyBytes, err := json.Marshal(validPayload)
	assert.NoError(t, err)

	req, _ := http.NewRequest("PUT", "/api/v1/projects/1/diagrams/1/validate", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var res dto.ValidationResultRequest
	err = json.Unmarshal(resp.Body.Bytes(), &res)
	assert.NoError(t, err)
	assert.True(t, res.Valid)
	assert.Empty(t, res.Errors)

	// Check that Diagram status in DB was updated to validated
	var updatedDiagram models.DiagramModel
	err = db.First(&updatedDiagram, diagram.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, domain.DiagramStatusValidated, updatedDiagram.Status)
}

func TestValidateDiagramData_AcceptsZeroCoordinates(t *testing.T) {
	router, _, _, _ := setupTestRouter(t)

	payload := dto.DiagramDataRequest{
		Nodes: []dto.NodeDTO{
			{
				ID:       "vpc-at-origin",
				Type:     domain.ResourceTypeAWSVPC,
				Position: dto.PositionDTO{X: 0, Y: 0},
				Properties: map[string]interface{}{
					"cidr_block": "10.0.0.0/16",
				},
			},
		},
		Edges: []dto.EdgeDTO{},
	}
	bodyBytes, err := json.Marshal(payload)
	assert.NoError(t, err)

	req, _ := http.NewRequest("PUT", "/api/v1/projects/1/diagrams/1/validate", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)
}

func TestValidateDiagramData_Success_InvalidDiagram(t *testing.T) {
	router, db, _, diagram := setupTestRouter(t)

	// Invalid Diagram Payload: Subnet missing required "cidr_block"
	invalidPayload := dto.DiagramDataRequest{
		Nodes: []dto.NodeDTO{
			{
				ID:       "subnet-1",
				Type:     "aws_subnet",
				Position: dto.PositionDTO{X: 30, Y: 40},
				Properties: map[string]interface{}{
					"cidr_block": "", // Empty required property
				},
			},
		},
		Edges: []dto.EdgeDTO{},
	}

	bodyBytes, err := json.Marshal(invalidPayload)
	assert.NoError(t, err)

	req, _ := http.NewRequest("PUT", "/api/v1/projects/1/diagrams/1/validate", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var res dto.ValidationResultRequest
	err = json.Unmarshal(resp.Body.Bytes(), &res)
	assert.NoError(t, err)
	assert.False(t, res.Valid)
	assert.NotEmpty(t, res.Errors)

	// Check that Diagram status in DB was updated to FAILED
	var updatedDiagram models.DiagramModel
	err = db.First(&updatedDiagram, diagram.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, domain.DiagramStatusFailed, updatedDiagram.Status)
}

func TestValidateDiagramData_BadRequest_InvalidJSON(t *testing.T) {
	router, _, _, _ := setupTestRouter(t)

	req, _ := http.NewRequest("PUT", "/api/v1/projects/1/diagrams/1/validate", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusBadRequest, resp.Code)
}

func TestValidateDiagramData_BadRequest_InvalidID(t *testing.T) {
	router, _, _, _ := setupTestRouter(t)

	validPayload := dto.DiagramDataRequest{Nodes: []dto.NodeDTO{}, Edges: []dto.EdgeDTO{}}
	bodyBytes, _ := json.Marshal(validPayload)

	req, _ := http.NewRequest("PUT", "/api/v1/projects/abc/diagrams/1/validate", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusBadRequest, resp.Code)
}

func TestValidateDiagramData_NotFound_DiagramDoesNotExist(t *testing.T) {
	router, _, _, _ := setupTestRouter(t)

	validPayload := dto.DiagramDataRequest{Nodes: []dto.NodeDTO{}, Edges: []dto.EdgeDTO{}}
	bodyBytes, _ := json.Marshal(validPayload)

	req, _ := http.NewRequest("PUT", "/api/v1/projects/1/diagrams/9999/validate", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusNotFound, resp.Code)
}
