package services_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tonysanchez64/diagram2iac/internal/crypto"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"github.com/tonysanchez64/diagram2iac/internal/repository"
	"github.com/tonysanchez64/diagram2iac/internal/services"
)

type lifecycleTestTargetReader struct {
	target *domain.Target
}

func (r *lifecycleTestTargetReader) GetByID(_ context.Context, _ uint, _ string) (*domain.Target, error) {
	return r.target, nil
}

type lifecycleTestDeployerFactory struct {
	deployer *lifecycleTestDeployer
}

func (f *lifecycleTestDeployerFactory) GetDeployer(_ domain.Provider) (services.Deployer, error) {
	return f.deployer, nil
}

type lifecycleTestDeployer struct {
	status        domain.DeploymentStatus
	deployCalled  chan struct{}
	destroyCalled chan struct{}
}

func (d *lifecycleTestDeployer) Deploy(_ context.Context, _ *domain.Diagram, _ *domain.Target) (string, string, error) {
	d.deployCalled <- struct{}{}
	return "stack-123", "operation-123", nil
}

func (d *lifecycleTestDeployer) Status(_ context.Context, _ string, _ *domain.Target) (domain.DeploymentStatus, string, error) {
	return d.status, "", nil
}

func (d *lifecycleTestDeployer) Destroy(_ context.Context, _ string, _ *domain.Diagram, _ *domain.Target) error {
	d.destroyCalled <- struct{}{}
	return nil
}

func (d *lifecycleTestDeployer) Logs(_ context.Context, _, _ string, _ *domain.Target) ([]domain.LogEntry, error) {
	return nil, nil
}

func (d *lifecycleTestDeployer) Cancel(_ context.Context, _ string, _ *domain.Target) error {
	return nil
}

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

func TestDeploymentService_Deploy_RejectsUnvalidatedDiagram(t *testing.T) {
	service, depRepo, diagRepo, projRepo := setupDeploymentTestServices(t)
	ctx := context.Background()
	userID := "diagram-owner"

	project := &domain.Project{Name: "Owner Proj", UserID: userID}
	err := projRepo.Create(ctx, project)
	assert.NoError(t, err)

	diagram := &domain.Diagram{
		Name:      "Draft Diagram",
		ProjectID: project.ID,
		Status:    domain.DiagramStatusDraft,
	}
	err = diagRepo.Create(ctx, diagram)
	assert.NoError(t, err)

	deployment, err := service.Deploy(ctx, diagram.ID, 1, project.ID, userID)

	assert.Nil(t, deployment)
	assert.ErrorIs(t, err, domain.ErrInvalidStatusTransition)

	deployments, total, listErr := depRepo.ListByDiagramID(ctx, diagram.ID, 1, 10)
	assert.NoError(t, listErr)
	assert.Zero(t, total)
	assert.Empty(t, deployments)
}

func TestDeploymentService_Destroy_StateTransition(t *testing.T) {
	service, depRepo, diagRepo, projRepo := setupDeploymentTestServices(t)
	ctx := context.Background()
	testUserID := "destroy-test-user"

	project := &domain.Project{Name: "Destroy Proj", UserID: testUserID}
	err := projRepo.Create(ctx, project)
	assert.NoError(t, err)

	diagram := &domain.Diagram{Name: "Destroy Diag", ProjectID: project.ID, Status: domain.DiagramStatusDeployed}
	err = diagRepo.Create(ctx, diagram)
	assert.NoError(t, err)

	// Test Destroy from SUCCESS state
	dep := domain.NewDeployment(diagram.ID, 1)
	dep.ProviderID = "stack-deployed"
	dep.Status = domain.DeploymentStatusSuccess
	err = depRepo.Create(ctx, dep)
	assert.NoError(t, err)

	destroyed, err := service.Destroy(ctx, dep.ID, project.ID, diagram.ID, testUserID)
	assert.NoError(t, err)
	assert.Equal(t, domain.DeploymentStatusDestroying, destroyed.Status)

	diagram.Status = domain.DiagramStatusDraft
	err = diagRepo.Update(ctx, diagram, project.ID)
	assert.NoError(t, err)

	depDraft := domain.NewDeployment(diagram.ID, 1)
	depDraft.ProviderID = "stack-draft"
	depDraft.Status = domain.DeploymentStatusSuccess
	err = depRepo.Create(ctx, depDraft)
	assert.NoError(t, err)

	destroyedFromDraft, err := service.Destroy(ctx, depDraft.ID, project.ID, diagram.ID, testUserID)
	assert.NoError(t, err)
	assert.Equal(t, domain.DeploymentStatusDestroying, destroyedFromDraft.Status)
}

func TestDeploymentService_Destroy_RejectsHistoricalDeployment(t *testing.T) {
	service, depRepo, diagRepo, projRepo := setupDeploymentTestServices(t)
	ctx := context.Background()
	testUserID := "historical-destroy-user"

	project := &domain.Project{Name: "Historical Destroy", UserID: testUserID}
	require.NoError(t, projRepo.Create(ctx, project))

	diagram := &domain.Diagram{
		Name:      "Historical Diagram",
		ProjectID: project.ID,
		Status:    domain.DiagramStatusDraft,
	}
	require.NoError(t, diagRepo.Create(ctx, diagram))

	historical := domain.NewDeployment(diagram.ID, 1)
	historical.ProviderID = "shared-stack"
	historical.Status = domain.DeploymentStatusSuccess
	require.NoError(t, depRepo.Create(ctx, historical))

	time.Sleep(time.Millisecond)

	current := domain.NewDeployment(diagram.ID, 1)
	current.ProviderID = "shared-stack"
	current.Status = domain.DeploymentStatusSuccess
	require.NoError(t, depRepo.Create(ctx, current))

	destroyed, err := service.Destroy(
		ctx,
		historical.ID,
		project.ID,
		diagram.ID,
		testUserID,
	)
	assert.Nil(t, destroyed)
	assert.ErrorIs(t, err, domain.ErrInvalidStatusTransition)
}

func TestDeploymentService_DiagramLifecycle(t *testing.T) {
	db := setupTestDB(t)
	depRepo := repository.NewGormDeploymentRepo(db)
	diagRepo := repository.NewGormDiagramRepo(db)
	projRepo := repository.NewGormProjectRepo(db)
	projectService := services.NewProjectService(projRepo)
	diagramService := services.NewDiagramService(diagRepo, projectService, nil, nil)
	deployer := &lifecycleTestDeployer{
		status:        domain.DeploymentStatusRunning,
		deployCalled:  make(chan struct{}, 1),
		destroyCalled: make(chan struct{}, 1),
	}
	targetReader := &lifecycleTestTargetReader{
		target: &domain.Target{ID: 7, Provider: domain.ProviderAWS},
	}
	service := services.NewDeploymentService(
		depRepo,
		&lifecycleTestDeployerFactory{deployer: deployer},
		diagramService,
		targetReader,
		slog.Default(),
	)

	ctx := context.Background()
	userID := "lifecycle-user"
	project := &domain.Project{Name: "Lifecycle project", UserID: userID}
	require.NoError(t, projRepo.Create(ctx, project))
	diagram := &domain.Diagram{
		Name:      "Lifecycle diagram",
		ProjectID: project.ID,
		Status:    domain.DiagramStatusValidated,
	}
	require.NoError(t, diagRepo.Create(ctx, diagram))

	deployment, err := service.Deploy(ctx, diagram.ID, targetReader.target.ID, project.ID, userID)
	require.NoError(t, err)

	storedDiagram, err := diagramService.GetByID(ctx, diagram.ID, project.ID, userID)
	require.NoError(t, err)
	assert.Equal(t, domain.DiagramStatusDeploying, storedDiagram.Status)

	select {
	case <-deployer.deployCalled:
	case <-time.After(time.Second):
		t.Fatal("deployment process did not start")
	}

	require.Eventually(t, func() bool {
		storedDeployment, getErr := depRepo.GetByID(ctx, deployment.ID)
		return getErr == nil &&
			storedDeployment.ProviderID == "stack-123" &&
			storedDeployment.ProviderOperationID == "operation-123"
	}, time.Second, 10*time.Millisecond)

	deployer.status = domain.DeploymentStatusSuccess
	synced, err := service.SyncStatus(ctx, deployment.ID, project.ID, diagram.ID, userID)
	require.NoError(t, err)
	assert.Equal(t, domain.DeploymentStatusSuccess, synced.Status)

	storedDiagram, err = diagramService.GetByID(ctx, diagram.ID, project.ID, userID)
	require.NoError(t, err)
	assert.Equal(t, domain.DiagramStatusDeployed, storedDiagram.Status)

	destroying, err := service.Destroy(ctx, deployment.ID, project.ID, diagram.ID, userID)
	require.NoError(t, err)
	assert.Equal(t, domain.DeploymentStatusDestroying, destroying.Status)

	select {
	case <-deployer.destroyCalled:
	case <-time.After(time.Second):
		t.Fatal("destroy process did not start")
	}

	deployer.status = domain.DeploymentStatusDestroyed
	synced, err = service.SyncStatus(ctx, deployment.ID, project.ID, diagram.ID, userID)
	require.NoError(t, err)
	assert.Equal(t, domain.DeploymentStatusDestroyed, synced.Status)

	storedDiagram, err = diagramService.GetByID(ctx, diagram.ID, project.ID, userID)
	require.NoError(t, err)
	assert.Equal(t, domain.DiagramStatusDraft, storedDiagram.Status)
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
