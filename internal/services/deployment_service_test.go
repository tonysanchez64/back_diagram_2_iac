package services_test

import (
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"github.com/tonysanchez64/diagram2iac/internal/repository"
	"github.com/tonysanchez64/diagram2iac/internal/services"
)

func setupDeploymentTestServices(t *testing.T) (*services.DeploymentService, *repository.GormDeploymentRepo, *repository.GormDiagramRepo, *repository.GormProjectRepo) {
	db := setupTestDB(t)
	depRepo := repository.NewGormDeploymentRepo(db)
	diagRepo := repository.NewGormDiagramRepo(db)
	projRepo := repository.NewGormProjectRepo(db)
	targetRepo := repository.NewGormTargetRepo(db)

	projService := services.NewProjectService(projRepo)
	targetService := services.NewTargetService(targetRepo)
	diagService := services.NewDiagramService(diagRepo, projService, targetService, nil)
	depService := services.NewDeploymentService(depRepo, nil, diagService, targetService, slog.Default())

	return depService, depRepo, diagRepo, projRepo
}

func TestDeploymentService_Initialization(t *testing.T) {
	service, _, _, _ := setupDeploymentTestServices(t)
	assert.NotNil(t, service)
}

func TestDeploymentService_ListDeploymentsByDiagramID(t *testing.T) {
	service, depRepo, diagRepo, projRepo := setupDeploymentTestServices(t)
	ctx := context.Background()

	project := &domain.Project{Name: "Proj 1"}
	err := projRepo.CreateProject(ctx, project)
	assert.NoError(t, err)

	diagram := &domain.Diagram{Name: "Diag 1", ProjectID: project.ID, Status: domain.DiagramStatusDraft}
	err = diagRepo.CreateDiagram(ctx, diagram)
	assert.NoError(t, err)

	// Seed deployments
	for i := 1; i <= 3; i++ {
		d := domain.NewDeployment(diagram.ID, uint(i))
		err := depRepo.CreateDeployment(ctx, d)
		assert.NoError(t, err)
	}

	deployments, total, err := service.ListDeploymentsByDiagramID(ctx, project.ID, diagram.ID, 1, 10)
	assert.NoError(t, err)
	assert.Equal(t, int64(3), total)
	assert.Len(t, deployments, 3)
}

func TestDeploymentService_GetDeploymentByID(t *testing.T) {
	service, depRepo, diagRepo, projRepo := setupDeploymentTestServices(t)
	ctx := context.Background()

	project := &domain.Project{Name: "Proj 1"}
	err := projRepo.CreateProject(ctx, project)
	assert.NoError(t, err)

	diagram1 := &domain.Diagram{Name: "Diag 1", ProjectID: project.ID, Status: domain.DiagramStatusDraft}
	err = diagRepo.CreateDiagram(ctx, diagram1)
	assert.NoError(t, err)

	diagram2 := &domain.Diagram{Name: "Diag 2", ProjectID: project.ID, Status: domain.DiagramStatusDraft}
	err = diagRepo.CreateDiagram(ctx, diagram2)
	assert.NoError(t, err)

	d := domain.NewDeployment(diagram1.ID, 20)
	err = depRepo.CreateDeployment(ctx, d)
	assert.NoError(t, err)

	// 1. Success case matching diagram ID
	found, err := service.GetDeploymentByID(ctx, d.ID, project.ID, diagram1.ID)
	assert.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, d.ID, found.ID)

	// 2. Mismatch diagram ID (IDOR prevention)
	mismatch, err := service.GetDeploymentByID(ctx, d.ID, project.ID, diagram2.ID)
	assert.Error(t, err)
	assert.Nil(t, mismatch)
	assert.ErrorIs(t, err, domain.ErrAccessDenied)

	// 3. Not found
	notFound, err := service.GetDeploymentByID(ctx, 99999, project.ID, diagram1.ID)
	assert.Error(t, err)
	assert.Nil(t, notFound)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}
