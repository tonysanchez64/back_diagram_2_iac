package services_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tonysanchez64/diagram2iac/internal/database/models"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"github.com/tonysanchez64/diagram2iac/internal/repository"
	"github.com/tonysanchez64/diagram2iac/internal/services"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	testUserID    = "user-owner-123"
	attackerUserID = "user-attacker-456"
)

func setupTestDB(t *testing.T) *gorm.DB {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared&_busy_timeout=5000", hex.EncodeToString(b))

	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	assert.NoError(t, err)

	sqlDB, err := db.DB()
	if err == nil {
		sqlDB.SetMaxOpenConns(1)
	}

	err = db.AutoMigrate(&models.UserModel{}, &models.ProjectModel{}, &models.DiagramModel{}, &models.TargetModel{}, &models.DeploymentModel{})
	assert.NoError(t, err)

	return db
}

func TestProjectService_CreateProject(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormProjectRepo(db)
	service := services.NewProjectService(repo)
	ctx := context.Background()

	project := &domain.Project{
		UserID:      testUserID,
		Name:        "Test Project",
		Description: "Test Description",
	}

	created, err := service.Create(ctx, project)
	assert.NoError(t, err)
	assert.NotZero(t, created.ID)
	assert.Equal(t, testUserID, created.UserID)
	assert.Equal(t, "Test Project", created.Name)
	assert.Equal(t, "Test Description", created.Description)

	// Verify in DB
	var dbProject models.ProjectModel
	err = db.First(&dbProject, created.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, testUserID, dbProject.UserID)
	assert.Equal(t, created.Name, dbProject.Name)
}

func TestProjectService_GetProjectByID(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormProjectRepo(db)
	service := services.NewProjectService(repo)
	ctx := context.Background()

	// Try to get non-existing
	_, err := service.GetByID(ctx, 999, testUserID)
	assert.ErrorIs(t, err, domain.ErrNotFound)

	// Create one
	project := &domain.Project{
		UserID:      testUserID,
		Name:        "Retrieve Project",
		Description: "Retrieve Description",
	}
	err = repo.Create(ctx, project)
	assert.NoError(t, err)

	// Retrieve as legitimate owner
	retrieved, err := service.GetByID(ctx, project.ID, testUserID)
	assert.NoError(t, err)
	assert.Equal(t, project.ID, retrieved.ID)
	assert.Equal(t, "Retrieve Project", retrieved.Name)

	// Anti-IDOR: Retrieve as different user (attacker) -> 404/ErrNotFound
	_, err = service.GetByID(ctx, project.ID, attackerUserID)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestProjectService_UpdateProjectMetadata(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormProjectRepo(db)
	service := services.NewProjectService(repo)
	ctx := context.Background()

	// Create a project
	project := &domain.Project{
		UserID:      testUserID,
		Name:        "Original Name",
		Description: "Original Description",
	}
	err := repo.Create(ctx, project)
	assert.NoError(t, err)

	// 1. Partial update: Only Name
	newName := "Updated Name"
	updated, err := service.UpdateMetadata(ctx, project.ID, testUserID, &newName, nil)
	assert.NoError(t, err)
	assert.Equal(t, "Updated Name", updated.Name)
	assert.Equal(t, "Original Description", updated.Description)

	// 2. Anti-IDOR: Attacker attempts to update project
	hackedName := "Hacked Name"
	_, err = service.UpdateMetadata(ctx, project.ID, attackerUserID, &hackedName, nil)
	assert.ErrorIs(t, err, domain.ErrNotFound)

	// 3. Partial update: Only Description
	newDesc := "Updated Description"
	updated, err = service.UpdateMetadata(ctx, project.ID, testUserID, nil, &newDesc)
	assert.NoError(t, err)
	assert.Equal(t, "Updated Name", updated.Name)
	assert.Equal(t, "Updated Description", updated.Description)

	// Verify in DB
	var dbProject models.ProjectModel
	err = db.First(&dbProject, project.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, "Updated Name", dbProject.Name)
	assert.Equal(t, "Updated Description", dbProject.Description)

	// Update non-existing
	_, err = service.UpdateMetadata(ctx, 9999, testUserID, &newName, nil)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestProjectService_DeleteProject(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormProjectRepo(db)
	diagramRepo := repository.NewGormDiagramRepo(db)
	service := services.NewProjectService(repo)
	ctx := context.Background()

	// Create one
	project := &domain.Project{
		UserID:      testUserID,
		Name:        "Delete Project",
		Description: "To be deleted",
	}
	err := repo.Create(ctx, project)
	assert.NoError(t, err)

	// Create associated diagrams
	d1 := &domain.Diagram{Name: "Diag 1", ProjectID: project.ID, Status: domain.DiagramStatusDraft}
	d2 := &domain.Diagram{Name: "Diag 2", ProjectID: project.ID, Status: domain.DiagramStatusDraft}
	err = diagramRepo.Create(ctx, d1)
	assert.NoError(t, err)
	err = diagramRepo.Create(ctx, d2)
	assert.NoError(t, err)

	// Anti-IDOR: Attacker attempts to delete project
	err = service.Delete(ctx, project.ID, attackerUserID)
	assert.ErrorIs(t, err, domain.ErrNotFound)

	// Delete as owner
	err = service.Delete(ctx, project.ID, testUserID)
	assert.NoError(t, err)

	// Check it is deleted
	var dbProject models.ProjectModel
	err = db.First(&dbProject, project.ID).Error
	assert.Error(t, err)

	// Check associated diagrams are soft-deleted
	var count int64
	err = db.Model(&models.DiagramModel{}).Where("project_id = ?", project.ID).Count(&count).Error
	assert.NoError(t, err)
	assert.Equal(t, int64(0), count)

	// Delete non-existing
	err = service.Delete(ctx, 999, testUserID)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestProjectService_ListProjects(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormProjectRepo(db)
	service := services.NewProjectService(repo)
	ctx := context.Background()

	// List empty
	list, total, err := service.List(ctx, testUserID, 1, 10)
	assert.NoError(t, err)
	assert.Equal(t, int64(0), total)
	assert.Len(t, list, 0)

	// Create three projects for testUserID and one for attackerUserID
	p1 := &domain.Project{UserID: testUserID, Name: "Proj 1"}
	p2 := &domain.Project{UserID: testUserID, Name: "Proj 2"}
	p3 := &domain.Project{UserID: testUserID, Name: "Proj 3"}
	pOther := &domain.Project{UserID: attackerUserID, Name: "Victim Secret Proj"}
	_ = repo.Create(ctx, p1)
	_ = repo.Create(ctx, p2)
	_ = repo.Create(ctx, p3)
	_ = repo.Create(ctx, pOther)

	// List page 1, limit 2 for testUserID -> should only see 2 of testUser's projects, total 3 (not 4)
	list, total, err = service.List(ctx, testUserID, 1, 2)
	assert.NoError(t, err)
	assert.Equal(t, int64(3), total)
	assert.Len(t, list, 2)
	assert.Equal(t, "Proj 1", list[0].Name)
	assert.Equal(t, "Proj 2", list[1].Name)

	// List for attackerUserID -> only sees 1 project
	listOther, totalOther, err := service.List(ctx, attackerUserID, 1, 10)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), totalOther)
	assert.Len(t, listOther, 1)
	assert.Equal(t, "Victim Secret Proj", listOther[0].Name)
}
