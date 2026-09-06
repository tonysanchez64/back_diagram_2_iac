package services_test

import (
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tonysanchez64/diagram2iac/internal/crypto"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"github.com/tonysanchez64/diagram2iac/internal/repository"
	"github.com/tonysanchez64/diagram2iac/internal/services"
)

func setupDeploymentTestServices(t *testing.T) (*services.DeploymentService, *repository.GormDeploymentRepo, *repository.GormDiagramRepo, *repository.GormProjectRepo) {
	db := setupTestDB(t)
	depRepo := repository.NewGormDeploymentRepo(db)
	diagRepo := repository.NewGormDiagramRepo(db)
	projRepo := repository.NewGormProjectRepo(db)
	enc, _ := crypto.NewAESGCMEncryptor("12345678901234567890123456789012")
	targetRepo := repository.NewGormTargetRepo(db, enc)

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
	testUserID := "user-dep-test"

	project := &domain.Project{Name: "Proj 1", UserID: testUserID}
	err := projRepo.Create(ctx, project)
	assert.NoError(t, err)

	diagram := &domain.Diagram{Name: "Diag 1", ProjectID: project.ID, Status: domain.DiagramStatusDraft}
	err = diagRepo.Create(ctx, diagram)
	assert.NoError(t, err)

	// Seed deployments
	for i := 1; i <= 3; i++ {
		d := domain.NewDeployment(diagram.ID, uint(i))
		err := depRepo.Create(ctx, d)
		assert.NoError(t, err)
	}

	deployments, total, err := service.ListByDiagramID(ctx, project.ID, diagram.ID, testUserID, 1, 10)
	assert.NoError(t, err)
	assert.Equal(t, int64(3), total)
	assert.Len(t, deployments, 3)

	// User-level Anti-IDOR: another user cannot list deployments of this project
	_, _, err = service.ListByDiagramID(ctx, project.ID, diagram.ID, "attacker-user", 1, 10)
	assert.Error(t, err)
}

func TestDeploymentService_GetDeploymentByID(t *testing.T) {
	service, depRepo, diagRepo, projRepo := setupDeploymentTestServices(t)
	ctx := context.Background()
	testUserID := "user-dep-test"

	project := &domain.Project{Name: "Proj 1", UserID: testUserID}
	err := projRepo.Create(ctx, project)
	assert.NoError(t, err)

	diagram1 := &domain.Diagram{Name: "Diag 1", ProjectID: project.ID, Status: domain.DiagramStatusDraft}
	err = diagRepo.Create(ctx, diagram1)
	assert.NoError(t, err)

	diagram2 := &domain.Diagram{Name: "Diag 2", ProjectID: project.ID, Status: domain.DiagramStatusDraft}
	err = diagRepo.Create(ctx, diagram2)
	assert.NoError(t, err)

	d := domain.NewDeployment(diagram1.ID, 20)
	err = depRepo.Create(ctx, d)
	assert.NoError(t, err)

	// 1. Success case matching diagram ID and owner user
	found, err := service.GetByID(ctx, d.ID, project.ID, diagram1.ID, testUserID)
	assert.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, d.ID, found.ID)

	// 2. Mismatch diagram ID (Diagram-level IDOR prevention)
	mismatch, err := service.GetByID(ctx, d.ID, project.ID, diagram2.ID, testUserID)
	assert.Error(t, err)
	assert.Nil(t, mismatch)
	assert.ErrorIs(t, err, domain.ErrAccessDenied)

	// 3. Mismatch user ID (User-level IDOR prevention)
	unauthorized, err := service.GetByID(ctx, d.ID, project.ID, diagram1.ID, "attacker-user")
	assert.Error(t, err)
	assert.Nil(t, unauthorized)

	// 4. Not found
	notFound, err := service.GetByID(ctx, 99999, project.ID, diagram1.ID, testUserID)
	assert.Error(t, err)
	assert.Nil(t, notFound)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestDeployment_StateTransitions(t *testing.T) {
	dep := domain.NewDeployment(1, 1)
	assert.Equal(t, domain.DeploymentStatusPending, dep.Status)

	// Valid: Pending -> Running
	err := dep.TransitionTo(domain.DeploymentStatusRunning)
	assert.NoError(t, err)
	assert.Equal(t, domain.DeploymentStatusRunning, dep.Status)

	// Valid: Running -> Success
	err = dep.TransitionTo(domain.DeploymentStatusSuccess)
	assert.NoError(t, err)
	assert.Equal(t, domain.DeploymentStatusSuccess, dep.Status)

	// Valid: Success -> Destroying
	err = dep.TransitionTo(domain.DeploymentStatusDestroying)
	assert.NoError(t, err)
	assert.Equal(t, domain.DeploymentStatusDestroying, dep.Status)

	// Valid: Destroying -> Destroyed
	err = dep.TransitionTo(domain.DeploymentStatusDestroyed)
	assert.NoError(t, err)
	assert.Equal(t, domain.DeploymentStatusDestroyed, dep.Status)

	// Invalid: Destroyed -> Running (terminal state)
	err = dep.TransitionTo(domain.DeploymentStatusRunning)
	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrInvalidStatusTransition)
}

func TestDeployment_CanCancelAndIsTerminal(t *testing.T) {
	dep := domain.NewDeployment(1, 1)

	// In Pending: CanCancel true, IsTerminal false
	assert.True(t, dep.CanCancel())
	assert.False(t, dep.IsTerminal())

	// In Running: CanCancel true, IsTerminal false
	_ = dep.TransitionTo(domain.DeploymentStatusRunning)
	assert.True(t, dep.CanCancel())
	assert.False(t, dep.IsTerminal())

	// In Cancelled: CanCancel false, IsTerminal true
	_ = dep.TransitionTo(domain.DeploymentStatusCancelled)
	assert.False(t, dep.CanCancel())
	assert.True(t, dep.IsTerminal())
}

func TestDeploymentService_Deploy_AntiIDOR(t *testing.T) {
	service, depRepo, diagRepo, projRepo := setupDeploymentTestServices(t)
	ctx := context.Background()
	ownerUser := "owner-user-123"
	attackerUser := "attacker-user-456"

	project := &domain.Project{Name: "Owner Proj", UserID: ownerUser}
	err := projRepo.Create(ctx, project)
	assert.NoError(t, err)

	diagram := &domain.Diagram{Name: "Owner Diag", ProjectID: project.ID, Status: domain.DiagramStatusDraft}
	err = diagRepo.Create(ctx, diagram)
	assert.NoError(t, err)

	// Attempting to deploy on owner's diagram by attacker should be rejected
	_, err = service.Deploy(ctx, diagram.ID, 1, project.ID, attackerUser)
	assert.Error(t, err)

	// Verify no deployment was persisted to DB
	deployments, total, err := depRepo.ListByDiagramID(ctx, diagram.ID, 1, 10)
	assert.NoError(t, err)
	assert.Equal(t, int64(0), total)
	assert.Empty(t, deployments)
}

func TestDeploymentService_Destroy_StateTransition(t *testing.T) {
	service, depRepo, diagRepo, projRepo := setupDeploymentTestServices(t)
	ctx := context.Background()
	testUserID := "destroy-test-user"

	project := &domain.Project{Name: "Destroy Proj", UserID: testUserID}
	err := projRepo.Create(ctx, project)
	assert.NoError(t, err)

	diagram := &domain.Diagram{Name: "Destroy Diag", ProjectID: project.ID, Status: domain.DiagramStatusDraft}
	err = diagRepo.Create(ctx, diagram)
	assert.NoError(t, err)

	// Test Destroy from SUCCESS state
	dep := domain.NewDeployment(diagram.ID, 1)
	dep.Status = domain.DeploymentStatusSuccess
	err = depRepo.Create(ctx, dep)
	assert.NoError(t, err)

	destroyed, err := service.Destroy(ctx, dep.ID, project.ID, diagram.ID, testUserID)
	assert.NoError(t, err)
	assert.Equal(t, domain.DeploymentStatusDestroying, destroyed.Status)

	// Test Destroy from RUNNING state
	depRunning := domain.NewDeployment(diagram.ID, 1)
	depRunning.Status = domain.DeploymentStatusRunning
	err = depRepo.Create(ctx, depRunning)
	assert.NoError(t, err)

	destroyedRunning, err := service.Destroy(ctx, depRunning.ID, project.ID, diagram.ID, testUserID)
	assert.NoError(t, err)
	assert.Equal(t, domain.DeploymentStatusDestroying, destroyedRunning.Status)
}

func TestDeploymentService_SyncStatus_EmptyProviderID(t *testing.T) {
	service, depRepo, diagRepo, projRepo := setupDeploymentTestServices(t)
	ctx := context.Background()
	testUserID := "sync-test-user"

	project := &domain.Project{Name: "Sync Proj", UserID: testUserID}
	err := projRepo.Create(ctx, project)
	assert.NoError(t, err)

	diagram := &domain.Diagram{Name: "Sync Diag", ProjectID: project.ID, Status: domain.DiagramStatusDraft}
	err = diagRepo.Create(ctx, diagram)
	assert.NoError(t, err)

	dep := domain.NewDeployment(diagram.ID, 1)
	dep.ProviderID = ""
	dep.Status = domain.DeploymentStatusPending
	err = depRepo.Create(ctx, dep)
	assert.NoError(t, err)

	// Should not error and should return pending without calling cloud deployer
	synced, err := service.SyncStatus(ctx, dep.ID, project.ID, diagram.ID, testUserID)
	assert.NoError(t, err)
	assert.Equal(t, domain.DeploymentStatusPending, synced.Status)
}

