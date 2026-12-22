package handlers_test

import (
	"bytes"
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
	"github.com/tonysanchez64/diagram2iac/internal/dto"
	"github.com/tonysanchez64/diagram2iac/internal/handlers"
	"github.com/tonysanchez64/diagram2iac/internal/repository"
	"github.com/tonysanchez64/diagram2iac/internal/services"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTargetTestRouter(t *testing.T) *gin.Engine {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	assert.NoError(t, err)

	err = db.AutoMigrate(&models.ProjectModel{}, &models.DiagramModel{}, &models.TargetModel{}, &models.DeploymentModel{})
	assert.NoError(t, err)

	enc, _ := crypto.NewAESGCMEncryptor("12345678901234567890123456789012")
	targetRepo := repository.NewGormTargetRepo(db, enc)
	targetService := services.NewTargetService(targetRepo)

	discardLogger := slog.New(slog.NewTextHandler(io.Discard, nil))
	targetHandler := handlers.NewTargetHandler(targetService, discardLogger)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("userID", "user-test-123")
		c.Next()
	})
	api := r.Group("/api/v1")
	{
		targets := api.Group("/targets")
		{
			targets.POST("", targetHandler.Create)
			targets.GET("", targetHandler.List)
			targets.GET("/:id", targetHandler.GetByID)
			targets.PUT("/:id", targetHandler.Update)
			targets.POST("/:id/rotate-credentials", targetHandler.RotateCredentials)
			targets.DELETE("/:id", targetHandler.Delete)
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
	assert.Equal(t, "us-west-2", createdResp.Region)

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
	assert.Equal(t, "eu-central-1", rotateResp.Region)
}

func TestTargetHandler_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	_ = db.AutoMigrate(&models.TargetModel{})
	enc, _ := crypto.NewAESGCMEncryptor("12345678901234567890123456789012")
	targetRepo := repository.NewGormTargetRepo(db, enc)
	targetService := services.NewTargetService(targetRepo)
	discardLogger := slog.New(slog.NewTextHandler(io.Discard, nil))
	targetHandler := handlers.NewTargetHandler(targetService, discardLogger)

	// Router WITHOUT auth middleware (no userID set in context)
	r := gin.New()
	r.GET("/targets", targetHandler.List)
	r.POST("/targets", targetHandler.Create)

	req, _ := http.NewRequest("GET", "/targets", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusUnauthorized, resp.Code)
}

func TestTargetHandler_AntiIDOR(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	_ = db.AutoMigrate(&models.TargetModel{})
	enc, _ := crypto.NewAESGCMEncryptor("12345678901234567890123456789012")
	targetRepo := repository.NewGormTargetRepo(db, enc)
	targetService := services.NewTargetService(targetRepo)
	discardLogger := slog.New(slog.NewTextHandler(io.Discard, nil))
	targetHandler := handlers.NewTargetHandler(targetService, discardLogger)

	var currentUserID string
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("userID", currentUserID)
		c.Next()
	})
	r.POST("/targets", targetHandler.Create)
	r.GET("/targets/:id", targetHandler.GetByID)
	r.DELETE("/targets/:id", targetHandler.Delete)

	// 1. User A creates target
	currentUserID = "user-A"
	payload := dto.CreateTargetRequest{
		Name:     "User A Target",
		Provider: "aws",
		Credentials: map[string]interface{}{
			"auth_type":  "aws_access_key",
			"access_key": "AKIAA",
			"secret_key": "SECRETA",
			"region":     "us-east-1",
		},
	}
	bodyBytes, _ := json.Marshal(payload)
	reqCreate, _ := http.NewRequest("POST", "/targets", bytes.NewBuffer(bodyBytes))
	reqCreate.Header.Set("Content-Type", "application/json")
	respCreate := httptest.NewRecorder()
	r.ServeHTTP(respCreate, reqCreate)
	assert.Equal(t, http.StatusCreated, respCreate.Code)

	var created dto.TargetResponse
	_ = json.Unmarshal(respCreate.Body.Bytes(), &created)

	// 2. User B tries to GET User A's target -> 404
	currentUserID = "user-B"
	reqGet, _ := http.NewRequest("GET", fmt.Sprintf("/targets/%d", created.ID), nil)
	respGet := httptest.NewRecorder()
	r.ServeHTTP(respGet, reqGet)
	assert.Equal(t, http.StatusNotFound, respGet.Code)

	// 3. User B tries to DELETE User A's target -> 404
	reqDelete, _ := http.NewRequest("DELETE", fmt.Sprintf("/targets/%d", created.ID), nil)
	respDelete := httptest.NewRecorder()
	r.ServeHTTP(respDelete, reqDelete)
	assert.Equal(t, http.StatusNotFound, respDelete.Code)
}
