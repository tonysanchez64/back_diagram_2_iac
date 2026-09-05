package services_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tonysanchez64/diagram2iac/internal/repository"
	"github.com/tonysanchez64/diagram2iac/internal/services"
)

func TestDeploymentService_Initialization(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormDeploymentRepo(db)
	service := services.NewDeploymentService(repo, nil)

	assert.NotNil(t, service)
}
