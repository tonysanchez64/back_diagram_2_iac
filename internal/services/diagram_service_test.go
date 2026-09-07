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

func TestDiagramService_CreateDiagram(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormDiagramRepo(db)
	projectRepo := repository.NewGormProjectRepo(db)
	projectService := services.NewProjectService(projectRepo)
	enc, _ := crypto.NewAESGCMEncryptor("12345678901234567890123456789012")
	targetRepo := repository.NewGormTargetRepo(db, enc)
	targetService := services.NewTargetService(targetRepo)
	service := services.NewDiagramService(repo, projectService, targetService, nil)
	ctx := context.Background()
	testUserID := "user-diagram-test"

	// Create parent project
	project := &domain.Project{Name: "Parent Project", UserID: testUserID}
	err := projectRepo.Create(ctx, project)
	assert.NoError(t, err)

	diagram := &domain.Diagram{
		Name:      "Test Diagram",
		Status:    domain.DiagramStatusDraft,
		ProjectID: project.ID,
		Data: domain.DiagramData{
			Nodes: []domain.Node{
				{ID: "node-1", Type: domain.ResourceTypeAWSVPC, Position: domain.Position{X: 10, Y: 20}},
			},
			Edges: []domain.Edge{
				{SourceID: "node-1", TargetID: "node-2"},
			},
		},
	}

	created, err := service.Create(ctx, diagram, testUserID)
	assert.NoError(t, err)
	assert.NotZero(t, created.ID)
	assert.Equal(t, "Test Diagram", created.Name)
	assert.Equal(t, domain.DiagramStatusDraft, created.Status)
	assert.Len(t, created.Data.Nodes, 1)

	// Verify in DB
	var dbDiagram models.DiagramModel
	err = db.First(&dbDiagram, created.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, created.Name, dbDiagram.Name)
	assert.Len(t, dbDiagram.Data.Nodes, 1)

	// Anti-IDOR: Another user cannot create diagram in this project
	attackerDiagram := &domain.Diagram{
		Name:      "Attacker Diagram",
		Status:    domain.DiagramStatusDraft,
		ProjectID: project.ID,
	}
	_, err = service.Create(ctx, attackerDiagram, "attacker-user")
	assert.Error(t, err)
}

func TestDiagramService_CreateDiagram_ParentProjectNotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormDiagramRepo(db)
	projectRepo := repository.NewGormProjectRepo(db)
	projectService := services.NewProjectService(projectRepo)
	service := services.NewDiagramService(repo, projectService, nil, nil)
	ctx := context.Background()

	diagram := &domain.Diagram{
		Name:      "Test Diagram",
		Status:    domain.DiagramStatusDraft,
		ProjectID: 9999, // Non-existent ID
	}

	_, err := service.Create(ctx, diagram, "test-user-id")
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestDiagramService_GetDiagramByID(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormDiagramRepo(db)
	projectRepo := repository.NewGormProjectRepo(db)
	projectService := services.NewProjectService(projectRepo)
	service := services.NewDiagramService(repo, projectService, nil, nil)
	ctx := context.Background()
	testUserID := "user-diagram-test"

	// Create parent project
	project := &domain.Project{Name: "Parent Project", UserID: testUserID}
	err := projectRepo.Create(ctx, project)
	assert.NoError(t, err)

	// Retrieve non-existing
	_, err = service.GetByID(ctx, 999, project.ID, testUserID)
	assert.ErrorIs(t, err, domain.ErrNotFound)

	// Create one
	diagram := &domain.Diagram{
		Name:      "Retrieve Diagram",
		Status:    domain.DiagramStatusDraft,
		ProjectID: project.ID,
	}
	err = repo.Create(ctx, diagram)
	assert.NoError(t, err)

	// Retrieve correct association
	retrieved, err := service.GetByID(ctx, diagram.ID, project.ID, testUserID)
	assert.NoError(t, err)
	assert.Equal(t, diagram.ID, retrieved.ID)
	assert.Equal(t, "Retrieve Diagram", retrieved.Name)

	// Retrieve incorrect association (IDOR - wrong project)
	_, err = service.GetByID(ctx, diagram.ID, 9999, testUserID)
	assert.Error(t, err)

	// Retrieve incorrect user (IDOR - wrong user)
	_, err = service.GetByID(ctx, diagram.ID, project.ID, "attacker-user-id")
	assert.Error(t, err)
}

func TestDiagramService_UpdateDiagramMetadata(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormDiagramRepo(db)
	projectRepo := repository.NewGormProjectRepo(db)
	projectService := services.NewProjectService(projectRepo)
	service := services.NewDiagramService(repo, projectService, nil, nil)
	ctx := context.Background()
	testUserID := "user-diagram-test"

	// Create parent project
	project := &domain.Project{Name: "Parent Project", UserID: testUserID}
	err := projectRepo.Create(ctx, project)
	assert.NoError(t, err)

	// Create one
	diagram := &domain.Diagram{
		Name:      "Original Name",
		ProjectID: project.ID,
		Status:    domain.DiagramStatusDraft,
	}
	err = repo.Create(ctx, diagram)
	assert.NoError(t, err)

	// Update fields - correct association
	newName := "Updated Name"
	updated, err := service.UpdateMetadata(ctx, diagram.ID, project.ID, testUserID, &newName, nil)
	assert.NoError(t, err)
	assert.Equal(t, "Updated Name", updated.Name)

	// Update fields - incorrect association (IDOR - wrong project)
	_, err = service.UpdateMetadata(ctx, diagram.ID, 9999, testUserID, &newName, nil)
	assert.Error(t, err)

	// Update fields - incorrect user (IDOR - wrong user)
	_, err = service.UpdateMetadata(ctx, diagram.ID, project.ID, "attacker-user", &newName, nil)
	assert.Error(t, err)

	// Verify in DB
	var dbDiagram models.DiagramModel
	err = db.First(&dbDiagram, diagram.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, "Updated Name", dbDiagram.Name)

	// Update non-existing
	_, err = service.UpdateMetadata(ctx, 9999, project.ID, testUserID, &newName, nil)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestDiagramService_DeleteDiagram(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormDiagramRepo(db)
	projectRepo := repository.NewGormProjectRepo(db)
	projectService := services.NewProjectService(projectRepo)
	service := services.NewDiagramService(repo, projectService, nil, nil)
	ctx := context.Background()
	testUserID := "user-diagram-test"

	// Create parent project
	project := &domain.Project{Name: "Parent Project", UserID: testUserID}
	err := projectRepo.Create(ctx, project)
	assert.NoError(t, err)

	// Create one
	diagram := &domain.Diagram{
		Name:      "Delete Diagram",
		ProjectID: project.ID,
		Status:    domain.DiagramStatusDraft,
	}
	err = repo.Create(ctx, diagram)
	assert.NoError(t, err)

	// Delete - incorrect association (IDOR - wrong project)
	err = service.Delete(ctx, diagram.ID, 9999, testUserID)
	assert.Error(t, err)

	// Delete - incorrect user (IDOR - wrong user)
	err = service.Delete(ctx, diagram.ID, project.ID, "attacker-user")
	assert.Error(t, err)

	// Delete - correct association
	err = service.Delete(ctx, diagram.ID, project.ID, testUserID)
	assert.NoError(t, err)

	// Check it is deleted (GORM soft delete)
	var dbDiagram models.DiagramModel
	err = db.First(&dbDiagram, diagram.ID).Error
	assert.Error(t, err)

	// Delete non-existing
	err = service.Delete(ctx, 999, project.ID, testUserID)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestDiagramService_ListDiagrams(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormDiagramRepo(db)
	projectRepo := repository.NewGormProjectRepo(db)
	projectService := services.NewProjectService(projectRepo)
	service := services.NewDiagramService(repo, projectService, nil, nil)
	ctx := context.Background()
	testUserID := "user-diagram-test"

	p1 := &domain.Project{Name: "Project 1", UserID: testUserID}
	p2 := &domain.Project{Name: "Project 2", UserID: testUserID}
	assert.NoError(t, projectRepo.Create(ctx, p1))
	assert.NoError(t, projectRepo.Create(ctx, p2))

	// List empty
	list, total, err := service.ListByProjectID(ctx, p1.ID, testUserID, 1, 10)
	assert.NoError(t, err)
	assert.Equal(t, int64(0), total)
	assert.Len(t, list, 0)

	// Create three under project 1, and one under project 2
	d1 := &domain.Diagram{Name: "Diag 1", ProjectID: p1.ID, Status: domain.DiagramStatusDraft}
	d2 := &domain.Diagram{Name: "Diag 2", ProjectID: p1.ID, Status: domain.DiagramStatusDraft}
	d3 := &domain.Diagram{Name: "Diag 3", ProjectID: p1.ID, Status: domain.DiagramStatusDraft}
	d4 := &domain.Diagram{Name: "Diag 4", ProjectID: p2.ID, Status: domain.DiagramStatusDraft}
	err = repo.Create(ctx, d1)
	assert.NoError(t, err)
	err = repo.Create(ctx, d2)
	assert.NoError(t, err)
	err = repo.Create(ctx, d3)
	assert.NoError(t, err)
	err = repo.Create(ctx, d4)
	assert.NoError(t, err)

	// List project 1 - page 1, limit 2 -> should return first two diagrams, total 3
	list, total, err = service.ListByProjectID(ctx, p1.ID, testUserID, 1, 2)
	assert.NoError(t, err)
	assert.Equal(t, int64(3), total)
	assert.Len(t, list, 2)
	assert.Equal(t, "Diag 1", list[0].Name)
	assert.Equal(t, "Diag 2", list[1].Name)

	// List project 1 - page 2, limit 2 -> should return the third diagram, total 3
	list, total, err = service.ListByProjectID(ctx, p1.ID, testUserID, 2, 2)
	assert.NoError(t, err)
	assert.Equal(t, int64(3), total)
	assert.Len(t, list, 1)
	assert.Equal(t, "Diag 3", list[0].Name)

	// List project 2 - page 1, limit 10 -> should return one diagram, total 1
	list, total, err = service.ListByProjectID(ctx, p2.ID, testUserID, 1, 10)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, list, 1)
	assert.Equal(t, "Diag 4", list[0].Name)

	// Anti-IDOR: attacker cannot list diagrams of p1
	_, _, err = service.ListByProjectID(ctx, p1.ID, "attacker-user", 1, 10)
	assert.Error(t, err)
}

func TestDiagramService_CreateDiagram_SpecialPayloads(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormDiagramRepo(db)
	projectRepo := repository.NewGormProjectRepo(db)
	projectService := services.NewProjectService(projectRepo)
	service := services.NewDiagramService(repo, projectService, nil, nil)
	ctx := context.Background()
	testUserID := "user-diagram-test"

	// Create parent project
	project := &domain.Project{Name: "Parent Project", UserID: testUserID}
	err := projectRepo.Create(ctx, project)
	assert.NoError(t, err)

	// Case 1: Complex JSON nested payload
	diagram := &domain.Diagram{
		Name:      "Complex Infrastructure",
		Status:    domain.DiagramStatusDraft,
		ProjectID: project.ID,
		Data: domain.DiagramData{
			Nodes: []domain.Node{
				{
					ID:       "vpc-1",
					Type:     domain.ResourceTypeAWSVPC,
					Position: domain.Position{X: 100.5, Y: 200.75},
					Properties: map[domain.PropertyKey]interface{}{
						domain.PropKeyCIDRBlock: "10.0.0.0/16",
					},
				},
				{
					ID:       "subnet-1",
					Type:     domain.ResourceTypeAWSSubnet,
					Position: domain.Position{X: 400, Y: 150},
					Properties: map[domain.PropertyKey]interface{}{
						domain.PropKeyCIDRBlock: "10.0.1.0/24",
					},
				},
			},
			Edges: []domain.Edge{
				{SourceID: "subnet-1", TargetID: "vpc-1"},
			},
		},
	}

	created, err := service.Create(ctx, diagram, testUserID)
	assert.NoError(t, err)
	assert.NotZero(t, created.ID)
	assert.Len(t, created.Data.Nodes, 2)
	assert.Len(t, created.Data.Edges, 1)

	// Fetch from DB and check GORM JSON Deserialization
	var dbDiagram models.DiagramModel
	err = db.First(&dbDiagram, created.ID).Error
	assert.NoError(t, err)
	assert.Len(t, dbDiagram.Data.Nodes, 2)

	// Check properties of first node (EC2)
	ec2Node := dbDiagram.Data.Nodes[0]
	assert.Equal(t, "ec2-1", ec2Node.ID)
	assert.Equal(t, domain.ResourceType("aws_instance"), ec2Node.Type)
	assert.Equal(t, "t3.medium", ec2Node.Properties["instance_type"])

	// Case 2: SQL Injection Attempt in Name
	sqlInjectDiag := &domain.Diagram{
		Name:      "'); DROP TABLE diagrams; --",
		Status:    domain.DiagramStatusDraft,
		ProjectID: project.ID,
	}
	createdInject, err := service.Create(ctx, sqlInjectDiag, testUserID)
	assert.NoError(t, err)
	assert.Equal(t, "'); DROP TABLE diagrams; --", createdInject.Name)

	// Verify that table exists and records are still retrievable (parameters were escaped correctly)
	var count int64
	err = db.Model(&models.DiagramModel{}).Count(&count).Error
	assert.NoError(t, err)
	assert.Equal(t, int64(2), count) // Complex diagram + SQL inject diagram
}

func TestDiagramService_SaveDiagramData(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormDiagramRepo(db)
	projectRepo := repository.NewGormProjectRepo(db)
	projectService := services.NewProjectService(projectRepo)
	service := services.NewDiagramService(repo, projectService, nil, nil)
	ctx := context.Background()
	testUserID := "user-diagram-test"

	// Create parent project
	project := &domain.Project{Name: "Project 1", UserID: testUserID}
	err := projectRepo.Create(ctx, project)
	assert.NoError(t, err)

	// Create diagram
	diagram := &domain.Diagram{
		Name:      "Save Data Diagram",
		ProjectID: project.ID,
		Status:    domain.DiagramStatusDraft,
	}
	err = repo.Create(ctx, diagram)
	assert.NoError(t, err)

	newData := &domain.DiagramData{
		Nodes: []domain.Node{
			{
				ID:       "n1",
				Type:     "aws_vpc",
				Position: domain.Position{X: 10, Y: 20},
			},
			{
				ID:       "n2",
				Type:     "aws_subnet",
				Position: domain.Position{X: 30, Y: 40},
			},
		},
		Edges: []domain.Edge{
			{
				SourceID: "n1",
				TargetID: "n2",
			},
		},
	}

	// 1. Success case
	updated, err := service.SaveData(ctx, diagram.ID, project.ID, testUserID, newData)
	if err != nil {
		t.Fatalf("unexpected error saving diagram data: %v", err)
	}
	assert.Equal(t, domain.DiagramStatusDraft, updated.Status)
	assert.Len(t, updated.Data.Nodes, 2)
	assert.Equal(t, "n1", updated.Data.Nodes[0].ID)

	// 2. IDOR / Incorrect project association
	_, err = service.SaveData(ctx, diagram.ID, 9999, testUserID, newData)
	assert.Error(t, err)

	// 3. IDOR / Incorrect user association
	_, err = service.SaveData(ctx, diagram.ID, project.ID, "attacker-user", newData)
	assert.Error(t, err)

	// 4. Non-existent diagram
	_, err = service.SaveData(ctx, 9999, project.ID, testUserID, newData)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestDiagramService_TargetAssignment_And_IDOR(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormDiagramRepo(db)
	projectRepo := repository.NewGormProjectRepo(db)
	projectService := services.NewProjectService(projectRepo)
	enc, _ := crypto.NewAESGCMEncryptor("12345678901234567890123456789012")
	targetRepo := repository.NewGormTargetRepo(db, enc)
	targetService := services.NewTargetService(targetRepo)
	service := services.NewDiagramService(repo, projectService, targetService, nil)
	ctx := context.Background()
	testUserID := "user-diagram-test"

	// Create project
	project := &domain.Project{Name: "Target Project", UserID: testUserID}
	err := projectRepo.Create(ctx, project)
	assert.NoError(t, err)

	// Create target
	target, err := domain.NewTarget(testUserID, "Prod AWS", domain.ProviderAWS, domain.AwsAccessKeyCredentials{
		AuthType:  domain.AuthTypeAWSAccessKey,
		AccessKey: "AKIAKEY",
		SecretKey: "SECRETKEY",
		Region:    "us-east-1",
	})
	assert.NoError(t, err)
	createdTarget, err := targetService.Create(ctx, target)
	assert.NoError(t, err)

	// Cross-tenant Anti-IDOR test: target belonging to another user cannot be used
	otherUserTarget, err := domain.NewTarget("other-user", "Other AWS", domain.ProviderAWS, domain.AwsAccessKeyCredentials{
		AuthType:  domain.AuthTypeAWSAccessKey,
		AccessKey: "AKIAOTHER",
		SecretKey: "SECRETOTHER",
		Region:    "us-east-1",
	})
	assert.NoError(t, err)
	createdOtherTarget, err := targetService.Create(ctx, otherUserTarget)
	assert.NoError(t, err)

	invalidDiagram := &domain.Diagram{
		Name:      "Unauthorized Target Diagram",
		ProjectID: project.ID,
		TargetID:  &createdOtherTarget.ID,
		Status:    domain.DiagramStatusDraft,
	}
	_, err = service.Create(ctx, invalidDiagram, testUserID)
	assert.Error(t, err)

	// 1. Create diagram with valid TargetID
	diagram := &domain.Diagram{
		Name:      "Target Bound Diagram",
		ProjectID: project.ID,
		TargetID:  &createdTarget.ID,
		Status:    domain.DiagramStatusDraft,
	}
	createdDiagram, err := service.Create(ctx, diagram, testUserID)
	assert.NoError(t, err)
	assert.NotNil(t, createdDiagram.TargetID)
	assert.Equal(t, createdTarget.ID, *createdDiagram.TargetID)

	// 2. Create diagram with non-existent TargetID (fails)
	nonExistentTargetID := uint(9999)
	invalidDiagram = &domain.Diagram{
		Name:      "Invalid Target Diagram",
		ProjectID: project.ID,
		TargetID:  &nonExistentTargetID,
		Status:    domain.DiagramStatusDraft,
	}
	_, err = service.Create(ctx, invalidDiagram, testUserID)
	assert.Error(t, err)

	// 3. Update diagram with non-existent TargetID (fails)
	_, err = service.UpdateMetadata(ctx, createdDiagram.ID, project.ID, testUserID, nil, &nonExistentTargetID)
	assert.Error(t, err)
}

func TestDiagramService_StatusLocking_ValidatingAndDeploying(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormDiagramRepo(db)
	projectRepo := repository.NewGormProjectRepo(db)
	projectService := services.NewProjectService(projectRepo)
	service := services.NewDiagramService(repo, projectService, nil, nil)
	ctx := context.Background()
	testUserID := "user-diagram-test"

	project := &domain.Project{Name: "Project 1", UserID: testUserID}
	err := projectRepo.Create(ctx, project)
	assert.NoError(t, err)

	diagram := &domain.Diagram{
		Name:      "Locked Diagram",
		ProjectID: project.ID,
		Status:    domain.DiagramStatusValidating,
	}
	err = repo.Create(ctx, diagram)
	assert.NoError(t, err)

	// Attempt to edit metadata while VALIDATING should fail
	newName := "New Name"
	_, err = service.UpdateMetadata(ctx, diagram.ID, project.ID, testUserID, &newName, nil)
	assert.ErrorIs(t, err, domain.ErrInvalidStatusTransition)

	// Attempt to edit payload data while VALIDATING should fail
	_, err = service.SaveData(ctx, diagram.ID, project.ID, testUserID, &domain.DiagramData{})
	assert.ErrorIs(t, err, domain.ErrInvalidStatusTransition)

	// Attempt to delete diagram while VALIDATING should fail
	err = service.Delete(ctx, diagram.ID, project.ID, testUserID)
	assert.ErrorIs(t, err, domain.ErrInvalidStatusTransition)
}

func TestDiagramService_TransitionStatus(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormDiagramRepo(db)
	projectRepo := repository.NewGormProjectRepo(db)
	projectService := services.NewProjectService(projectRepo)
	service := services.NewDiagramService(repo, projectService, nil, nil)
	ctx := context.Background()
	userID := "diagram-lifecycle-user"

	project := &domain.Project{Name: "Lifecycle project", UserID: userID}
	assert.NoError(t, projectRepo.Create(ctx, project))

	diagram := &domain.Diagram{
		Name:      "Lifecycle diagram",
		ProjectID: project.ID,
		Status:    domain.DiagramStatusValidated,
	}
	assert.NoError(t, repo.Create(ctx, diagram))

	deploying, err := service.TransitionStatus(ctx, diagram.ID, project.ID, userID, domain.DiagramStatusDeploying)
	assert.NoError(t, err)
	assert.Equal(t, domain.DiagramStatusDeploying, deploying.Status)

	deployed, err := service.TransitionStatus(ctx, diagram.ID, project.ID, userID, domain.DiagramStatusDeployed)
	assert.NoError(t, err)
	assert.Equal(t, domain.DiagramStatusDeployed, deployed.Status)

	stored, err := repo.GetByID(ctx, diagram.ID, project.ID)
	assert.NoError(t, err)
	assert.Equal(t, domain.DiagramStatusDeployed, stored.Status)
}
