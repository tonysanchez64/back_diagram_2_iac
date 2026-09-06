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

func TestTargetService_CRUD_And_Rotation(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormTargetRepo(db)
	service := services.NewTargetService(repo)
	ctx := context.Background()

	// 1. Create Target
	creds := domain.AwsAccessKeyCredentials{
		AuthType:  domain.AuthTypeAWSAccessKey,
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
	fetched, err := service.GetTargetByID(ctx, created.ID)
	assert.NoError(t, err)
	assert.Equal(t, created.ID, fetched.ID)
	assert.Equal(t, "Production AWS", fetched.Name)

	// 3. Update Target Name (credentials are not modified)
	newName := "Production AWS Primary"
	updated, err := service.UpdateTarget(ctx, created.ID, &newName)
	assert.NoError(t, err)
	assert.Equal(t, "Production AWS Primary", updated.Name)

	// 4. Rotate Target Credentials
	rotatedCreds := domain.AwsAccessKeyCredentials{
		AuthType:  domain.AuthTypeAWSAccessKey,
		AccessKey: "AKIAEXAMPLEROTATED",
		SecretKey: "SECRETEXAMPLEROTATED",
		Region:    "eu-west-1",
	}
	rotated, err := service.RotateCredentials(ctx, created.ID, rotatedCreds)
	assert.NoError(t, err)
	assert.Equal(t, "Production AWS Primary", rotated.Name)
	assert.Equal(t, "AKIAEXAMPLEROTATED", rotated.Credentials.(domain.AwsAccessKeyCredentials).AccessKey)

	// 5. List Targets
	targets, total, err := service.ListTargets(ctx, 1, 10)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, targets, 1)

	// 6. Delete Target
	err = service.DeleteTarget(ctx, created.ID)
	assert.NoError(t, err)

	_, err = service.GetTargetByID(ctx, created.ID)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}
