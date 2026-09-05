package services_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tonysanchez64/diagram2iac/internal/crypto"
	"github.com/tonysanchez64/diagram2iac/internal/database/models"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"github.com/tonysanchez64/diagram2iac/internal/repository"
	"github.com/tonysanchez64/diagram2iac/internal/services"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupTestDB(t *testing.T) *gorm.DB {
	_ = crypto.Init("12345678901234567890123456789012")

	b := make([]byte, 8)
	_, _ = rand.Read(b)
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", hex.EncodeToString(b))

	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	assert.NoError(t, err)

	err = db.AutoMigrate(&models.ProjectModel{}, &models.DiagramModel{}, &models.TargetModel{}, &models.DeploymentModel{})
	assert.NoError(t, err)

	return db
}

func TestProjectService_CreateProject(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormProjectRepo(db)
	service := services.NewProjectService(repo)
	ctx := context.Background()

	project := &domain.Project{
		Name:        "Test Project",
		Description: "Test Description",
	}

	created, err := service.CreateProject(ctx, project)
	assert.NoError(t, err)
	assert.NotZero(t, created.ID)
	assert.Equal(t, "Test Project", created.Name)
	assert.Equal(t, "Test Description", created.Description)

	// Verify in DB
	var dbProject models.ProjectModel
	err = db.First(&dbProject, created.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, created.Name, dbProject.Name)
}

func TestProjectService_GetProjectByID(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormProjectRepo(db)
	service := services.NewProjectService(repo)
	ctx := context.Background()

	// Try to get non-existing
	_, err := service.GetProjectByID(ctx, "999")
	assert.ErrorIs(t, err, domain.ErrNotFound)

	// Create one
	project := &domain.Project{
		Name:        "Retrieve Project",
		Description: "Retrieve Description",
	}
	err = repo.CreateProject(ctx, project)
	assert.NoError(t, err)

	// Retrieve it
	retrieved, err := service.GetProjectByID(ctx, fmt.Sprintf("%d", project.ID))
	assert.NoError(t, err)
	assert.Equal(t, project.ID, retrieved.ID)
	assert.Equal(t, "Retrieve Project", retrieved.Name)
}

func TestProjectService_UpdateProjectMetadata(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormProjectRepo(db)
	service := services.NewProjectService(repo)
	ctx := context.Background()

	// Create a project
	project := &domain.Project{
		Name:        "Original Name",
		Description: "Original Description",
	}
	err := repo.CreateProject(ctx, project)
	assert.NoError(t, err)

	// 1. Partial update: Only Name
	newName := "Updated Name"
	updated, err := service.UpdateProjectMetadata(ctx, project.ID, &newName, nil)
	assert.NoError(t, err)
	assert.Equal(t, "Updated Name", updated.Name)
	assert.Equal(t, "Original Description", updated.Description) // Left unchanged

	// 2. Partial update: Only Description
	newDesc := "Updated Description"
	updated, err = service.UpdateProjectMetadata(ctx, project.ID, nil, &newDesc)
	assert.NoError(t, err)
	assert.Equal(t, "Updated Name", updated.Name) // Left as the previously updated name
	assert.Equal(t, "Updated Description", updated.Description)

	// Verify in DB
	var dbProject models.ProjectModel
	err = db.First(&dbProject, project.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, "Updated Name", dbProject.Name)
	assert.Equal(t, "Updated Description", dbProject.Description)

	// Update non-existing
	_, err = service.UpdateProjectMetadata(ctx, 9999, &newName, nil)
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
		Name:        "Delete Project",
		Description: "To be deleted",
	}
	err := repo.CreateProject(ctx, project)
	assert.NoError(t, err)

	// Create associated diagrams
	d1 := &domain.Diagram{Name: "Diag 1", ProjectID: project.ID, Status: domain.DiagramStatusDraft}
	d2 := &domain.Diagram{Name: "Diag 2", ProjectID: project.ID, Status: domain.DiagramStatusDraft}
	err = diagramRepo.CreateDiagram(ctx, d1)
	assert.NoError(t, err)
	err = diagramRepo.CreateDiagram(ctx, d2)
	assert.NoError(t, err)

	// Delete it
	err = service.DeleteProject(ctx, fmt.Sprintf("%d", project.ID))
	assert.NoError(t, err)

	// Check it is deleted (GORM soft deletes, so checking First fails)
	var dbProject models.ProjectModel
	err = db.First(&dbProject, project.ID).Error
	assert.Error(t, err)

	// Check associated diagrams are soft-deleted
	var count int64
	err = db.Model(&models.DiagramModel{}).Where("project_id = ?", project.ID).Count(&count).Error
	assert.NoError(t, err)
	assert.Equal(t, int64(0), count)

	// Check they are still physically present in the database
	err = db.Unscoped().Model(&models.DiagramModel{}).Where("project_id = ?", project.ID).Count(&count).Error
	assert.NoError(t, err)
	assert.Equal(t, int64(2), count)

	// Delete non-existing
	err = service.DeleteProject(ctx, "999")
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestProjectService_ListProjects(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormProjectRepo(db)
	service := services.NewProjectService(repo)
	ctx := context.Background()

	// List empty
	list, total, err := service.ListProjects(ctx, 1, 10)
	assert.NoError(t, err)
	assert.Equal(t, int64(0), total)
	assert.Len(t, list, 0)

	// Create three projects
	p1 := &domain.Project{Name: "Proj 1"}
	p2 := &domain.Project{Name: "Proj 2"}
	p3 := &domain.Project{Name: "Proj 3"}
	err = repo.CreateProject(ctx, p1)
	assert.NoError(t, err)
	err = repo.CreateProject(ctx, p2)
	assert.NoError(t, err)
	err = repo.CreateProject(ctx, p3)
	assert.NoError(t, err)

	// List page 1, limit 2 -> should return first two projects, but total 3
	list, total, err = service.ListProjects(ctx, 1, 2)
	assert.NoError(t, err)
	assert.Equal(t, int64(3), total)
	assert.Len(t, list, 2)
	assert.Equal(t, "Proj 1", list[0].Name)
	assert.Equal(t, "Proj 2", list[1].Name)

	// List page 2, limit 2 -> should return the third project, total 3
	list, total, err = service.ListProjects(ctx, 2, 2)
	assert.NoError(t, err)
	assert.Equal(t, int64(3), total)
	assert.Len(t, list, 1)
	assert.Equal(t, "Proj 3", list[0].Name)
}

func TestProjectService_CreateProject_EdgeCases(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormProjectRepo(db)
	service := services.NewProjectService(repo)
	ctx := context.Background()

	// Case 1: Empty strings
	emptyProj := &domain.Project{
		Name:        "",
		Description: "",
	}
	createdEmpty, err := service.CreateProject(ctx, emptyProj)
	assert.NoError(t, err)
	assert.Equal(t, "", createdEmpty.Name)

	// Case 2: Special characters & Emojis
	specialProj := &domain.Project{
		Name:        "🚀 Project @#$!123 汉字",
		Description: "Multi-line\ndescription with tabs\tand symbols: % & * ( ) _ + } { [ ]",
	}
	createdSpecial, err := service.CreateProject(ctx, specialProj)
	assert.NoError(t, err)
	assert.Equal(t, "🚀 Project @#$!123 汉字", createdSpecial.Name)

	// Verify in DB that it is stored correctly
	var dbProject models.ProjectModel
	err = db.First(&dbProject, createdSpecial.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, "🚀 Project @#$!123 汉字", dbProject.Name)
	assert.Equal(t, "Multi-line\ndescription with tabs\tand symbols: % & * ( ) _ + } { [ ]", dbProject.Description)
}
