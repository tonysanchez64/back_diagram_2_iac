package services_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tonysanchez64/diagram2iac/internal/crypto"
	"github.com/tonysanchez64/diagram2iac/internal/database/models"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"github.com/tonysanchez64/diagram2iac/internal/repository"
	"github.com/tonysanchez64/diagram2iac/internal/services"
)

func TestTargetService_CRUD_And_Rotation(t *testing.T) {
	db := setupTestDB(t)
	enc, _ := crypto.NewAESGCMEncryptor("12345678901234567890123456789012")
	repo := repository.NewGormTargetRepo(db, enc)
	service := services.NewTargetService(repo)
	ctx := context.Background()

	testUserID := "user-test-123"
	otherUserID := "attacker-user-456"

	// 1. Create Target
	creds := domain.AwsAccessKeyCredentials{
		AuthType:  domain.AuthTypeAWSAccessKey,
		AccessKey: "AKIAEXAMPLE",
		SecretKey: "SECRETEXAMPLE",
		Region:    "us-east-1",
	}
	target, err := domain.NewTarget(testUserID, "Production AWS", domain.ProviderAWS, creds)
	assert.NoError(t, err)

	created, err := service.Create(ctx, target)
	assert.NoError(t, err)
	assert.NotZero(t, created.ID)
	assert.Equal(t, "Production AWS", created.Name)
	assert.Equal(t, domain.ProviderAWS, created.Provider)
	assert.Equal(t, testUserID, created.UserID)

	// Verify DB insertion
	var model models.TargetModel
	err = db.First(&model, created.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, "Production AWS", model.Name)
	assert.Equal(t, testUserID, model.UserID)

	// 2. Get Target by ID
	fetched, err := service.GetByID(ctx, created.ID, testUserID)
	assert.NoError(t, err)
	assert.Equal(t, created.ID, fetched.ID)
	assert.Equal(t, "Production AWS", fetched.Name)

	// Anti-IDOR: other user cannot get target
	_, err = service.GetByID(ctx, created.ID, otherUserID)
	assert.ErrorIs(t, err, domain.ErrNotFound)

	// 3. Update Target Name (credentials are not modified)
	newName := "Production AWS Primary"
	updated, err := service.Update(ctx, created.ID, testUserID, &newName)
	assert.NoError(t, err)
	assert.Equal(t, "Production AWS Primary", updated.Name)

	// Anti-IDOR: other user cannot update target
	_, err = service.Update(ctx, created.ID, otherUserID, &newName)
	assert.Error(t, err)

	// 4. Rotate Target Credentials
	rotatedCreds := domain.AwsAccessKeyCredentials{
		AuthType:  domain.AuthTypeAWSAccessKey,
		AccessKey: "AKIAEXAMPLEROTATED",
		SecretKey: "SECRETEXAMPLEROTATED",
		Region:    "eu-west-1",
	}
	rotated, err := service.RotateCredentials(ctx, created.ID, testUserID, rotatedCreds)
	assert.NoError(t, err)
	assert.Equal(t, "Production AWS Primary", rotated.Name)
	assert.Equal(t, "AKIAEXAMPLEROTATED", rotated.Credentials.(domain.AwsAccessKeyCredentials).AccessKey)

	// 5. List Targets
	targets, total, err := service.List(ctx, testUserID, 1, 10)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, targets, 1)

	// Other user sees 0 targets
	otherTargets, otherTotal, err := service.List(ctx, otherUserID, 1, 10)
	assert.NoError(t, err)
	assert.Equal(t, int64(0), otherTotal)
	assert.Empty(t, otherTargets)

	// 6. Delete Target
	err = service.Delete(ctx, created.ID, testUserID)
	assert.NoError(t, err)

	_, err = service.GetByID(ctx, created.ID, testUserID)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestAESGCMEncryptor_UnitTests(t *testing.T) {
	// 1. Invalid key size
	_, err := crypto.NewAESGCMEncryptor("too-short")
	assert.Error(t, err)

	// 2. Valid key
	key := "12345678901234567890123456789012"
	enc, err := crypto.NewAESGCMEncryptor(key)
	assert.NoError(t, err)
	assert.NotNil(t, enc)

	plaintext := []byte("secret-token-to-encrypt")
	ciphertext, err := enc.Encrypt(plaintext)
	assert.NoError(t, err)
	assert.NotEqual(t, plaintext, ciphertext)

	decrypted, err := enc.Decrypt(ciphertext)
	assert.NoError(t, err)
	assert.Equal(t, plaintext, decrypted)

	// 3. Short ciphertext error
	_, err = enc.Decrypt([]byte("short"))
	assert.Error(t, err)

	// 4. Corrupted ciphertext error
	ciphertext[len(ciphertext)-1] ^= 0xFF
	_, err = enc.Decrypt(ciphertext)
	assert.Error(t, err)
}

