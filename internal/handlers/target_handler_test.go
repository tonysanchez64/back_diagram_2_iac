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

	err = db.AutoMigrate(&models.ProjectModel{}, &models.DiagramModel{}, &models.TargetModel{})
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
}
