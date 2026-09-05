package handlers_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/tonysanchez64/diagram2iac/internal/crypto"
	"github.com/tonysanchez64/diagram2iac/internal/database/models"
	"github.com/tonysanchez64/diagram2iac/internal/dto"
	"github.com/tonysanchez64/diagram2iac/internal/handlers"
	"github.com/tonysanchez64/diagram2iac/internal/repository"
	"github.com/tonysanchez64/diagram2iac/internal/services"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTargetTestRouter(t *testing.T) *gin.Engine {
	_ = crypto.Init("12345678901234567890123456789012")

	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	assert.NoError(t, err)

	err = db.AutoMigrate(&models.ProjectModel{}, &models.DiagramModel{}, &models.TargetModel{}, &models.DeploymentModel{})
	assert.NoError(t, err)

	targetRepo := repository.NewGormTargetRepo(db)
	targetService := services.NewTargetService(targetRepo)

	discardLogger := slog.New(slog.NewTextHandler(io.Discard, nil))
	targetHandler := handlers.NewTargetHandler(targetService, discardLogger)

	r := gin.New()
	api := r.Group("/api/v1")
	{
		targets := api.Group("/targets")
		{
			targets.POST("", targetHandler.CreateTarget)
			targets.GET("", targetHandler.ListTargets)
			targets.GET("/:id", targetHandler.GetTargetByID)
			targets.PUT("/:id", targetHandler.UpdateTarget)
			targets.POST("/:id/rotate-credentials", targetHandler.RotateCredentials)
			targets.DELETE("/:id", targetHandler.DeleteTarget)
		}
	}

	return r
}

func TestTargetHandler_CreateAndGet(t *testing.T) {
	router := setupTargetTestRouter(t)

	payload := dto.CreateTargetRequest{
		Name:     "Staging AWS",
		Provider: "aws",
		Credentials: map[string]interface{}{
			"auth_type":  "aws_access_key",
			"access_key": "AKIASTAGING",
			"secret_key": "SECRETSTAGING",
			"region":     "us-west-2",
		},
	}
	bodyBytes, _ := json.Marshal(payload)

	// Create
	req, _ := http.NewRequest("POST", "/api/v1/targets", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusCreated, resp.Code)

	var createdResp dto.TargetResponse
	err := json.Unmarshal(resp.Body.Bytes(), &createdResp)
	assert.NoError(t, err)
	assert.Equal(t, "Staging AWS", createdResp.Name)
	assert.Equal(t, "aws", string(createdResp.Provider))

	// Get
	reqGet, _ := http.NewRequest("GET", "/api/v1/targets/1", nil)
	respGet := httptest.NewRecorder()

	router.ServeHTTP(respGet, reqGet)
	assert.Equal(t, http.StatusOK, respGet.Code)

	// Update Name Only
	newName := "Production AWS Renamed"
	updatePayload := dto.UpdateTargetRequest{
		Name: &newName,
	}
	updateBytes, _ := json.Marshal(updatePayload)
	reqUpdate, _ := http.NewRequest("PUT", "/api/v1/targets/1", bytes.NewBuffer(updateBytes))
	reqUpdate.Header.Set("Content-Type", "application/json")
	respUpdate := httptest.NewRecorder()

	router.ServeHTTP(respUpdate, reqUpdate)
	assert.Equal(t, http.StatusOK, respUpdate.Code)

	var updateResp dto.TargetResponse
	err = json.Unmarshal(respUpdate.Body.Bytes(), &updateResp)
	assert.NoError(t, err)
	assert.Equal(t, "Production AWS Renamed", updateResp.Name)

	// Rotate Credentials
	rotatePayload := dto.RotateTargetCredentialsRequest{
		Credentials: map[string]interface{}{
			"auth_type":  "aws_access_key",
			"access_key": "AKIASTAGINGROTATED",
			"secret_key": "SECRETSTAGINGROTATED",
			"region":     "eu-central-1",
		},
	}
	rotateBytes, _ := json.Marshal(rotatePayload)
	reqRotate, _ := http.NewRequest("POST", "/api/v1/targets/1/rotate-credentials", bytes.NewBuffer(rotateBytes))
	reqRotate.Header.Set("Content-Type", "application/json")
	respRotate := httptest.NewRecorder()

	router.ServeHTTP(respRotate, reqRotate)
	assert.Equal(t, http.StatusOK, respRotate.Code)

	var rotateResp dto.TargetResponse
	err = json.Unmarshal(respRotate.Body.Bytes(), &rotateResp)
	assert.NoError(t, err)
	assert.Equal(t, "Production AWS Renamed", rotateResp.Name)
}
