package services_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tonysanchez64/diagram2iac/internal/database/models"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"github.com/tonysanchez64/diagram2iac/internal/repository"
	"github.com/tonysanchez64/diagram2iac/internal/services"
)

func TestTargetService_CRUD(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormTargetRepo(db)
	service := services.NewTargetService(repo)
	ctx := context.Background()

	// 1. Create Target
	creds := domain.AwsCredentials{
		AccessKey: "AKIAEXAMPLE",
		SecretKey: "SECRETEXAMPLE",
		Region:    "us-east-1",
	}
	target, err := domain.NewTarget("Production AWS", domain.ProviderAWS, creds)
	assert.NoError(t, err)

	created, err := service.CreateTarget(ctx, target)
	assert.NoError(t, err)
	assert.NotZero(t, created.ID)
	assert.Equal(t, "Production AWS", created.Name)
	assert.Equal(t, domain.ProviderAWS, created.Provider)

	// Verify DB insertion
	var model models.TargetModel
	err = db.First(&model, created.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, "Production AWS", model.Name)

	// 2. Get Target by ID
	fetched, err := service.GetTargetByID(ctx, "1")
	assert.NoError(t, err)
	assert.Equal(t, created.ID, fetched.ID)
	assert.Equal(t, "Production AWS", fetched.Name)

	// 3. Update Target
	newName := "Production AWS Primary"
	updatedCreds := domain.AwsCredentials{
		AccessKey: "AKIAEXAMPLEUPDATED",
		SecretKey: "SECRETEXAMPLEUPDATED",
		Region:    "eu-west-1",
	}
	updated, err := service.UpdateTarget(ctx, "1", &newName, updatedCreds)
	assert.NoError(t, err)
	assert.Equal(t, "Production AWS Primary", updated.Name)

	// 4. List Targets
	targets, total, err := service.ListTargets(ctx, 1, 10)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, targets, 1)

	// 5. Delete Target
	err = service.DeleteTarget(ctx, "1")
	assert.NoError(t, err)

	_, err = service.GetTargetByID(ctx, "1")
	assert.ErrorIs(t, err, domain.ErrNotFound)
}
