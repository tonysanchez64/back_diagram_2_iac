package integration_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudformation"
	"github.com/aws/aws-sdk-go-v2/service/cloudformation/types"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tonysanchez64/diagram2iac/internal/crypto"
	"github.com/tonysanchez64/diagram2iac/internal/database/models"
	"github.com/tonysanchez64/diagram2iac/internal/deployer"
	"github.com/tonysanchez64/diagram2iac/internal/deployer/aws/cfn"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"github.com/tonysanchez64/diagram2iac/internal/dto"
	"github.com/tonysanchez64/diagram2iac/internal/engine/validator"
	"github.com/tonysanchez64/diagram2iac/internal/engine/validator/provider/static"
	"github.com/tonysanchez64/diagram2iac/internal/handlers"
	"github.com/tonysanchez64/diagram2iac/internal/middleware"
	"github.com/tonysanchez64/diagram2iac/internal/repository"
	"github.com/tonysanchez64/diagram2iac/internal/services"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// mockCfnClient implements cfn.CloudFormationClient for integration tests without real AWS credentials.
type mockCfnClient struct {
	mu          sync.Mutex
	stacks      map[string]*types.Stack
	events      map[string][]types.StackEvent
	createCalls int
	updateCalls int
	deleteCalls int
}

func newMockCfnClient() *mockCfnClient {
	return &mockCfnClient{
		stacks: make(map[string]*types.Stack),
		events: make(map[string][]types.StackEvent),
	}
}

func (m *mockCfnClient) CreateStack(ctx context.Context, params *cloudformation.CreateStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.CreateStackOutput, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.createCalls++

	stackName := aws.ToString(params.StackName)
	stackID := fmt.Sprintf("arn:aws:cloudformation:us-east-1:123456789012:stack/%s/test-uuid", stackName)
	stack := &types.Stack{
		StackName:   aws.String(stackName),
		StackId:     aws.String(stackID),
		StackStatus: types.StackStatusCreateComplete,
	}
	m.stacks[stackName] = stack
	m.stacks[stackID] = stack

	now := time.Now()
	opID := aws.ToString(params.ClientRequestToken)
	event := types.StackEvent{
		ClientRequestToken: aws.String(opID),
		LogicalResourceId:  aws.String("ResVPC"),
		ResourceType:       aws.String("AWS::EC2::VPC"),
		ResourceStatus:     types.ResourceStatusCreateComplete,
		Timestamp:          &now,
	}
	m.events[stackName] = append(m.events[stackName], event)
	m.events[stackID] = append(m.events[stackID], event)

	return &cloudformation.CreateStackOutput{
		StackId: aws.String(stackID),
	}, nil
}

func (m *mockCfnClient) UpdateStack(ctx context.Context, params *cloudformation.UpdateStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.UpdateStackOutput, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.updateCalls++

	stackKey := aws.ToString(params.StackName)
	stack, exists := m.stacks[stackKey]
	if !exists {
		stack = &types.Stack{
			StackName:   params.StackName,
			StackId:     aws.String(stackKey),
			StackStatus: types.StackStatusUpdateComplete,
		}
		m.stacks[stackKey] = stack
	} else {
		stack.StackStatus = types.StackStatusUpdateComplete
	}

	now := time.Now()
	opID := aws.ToString(params.ClientRequestToken)
	event := types.StackEvent{
		ClientRequestToken: aws.String(opID),
		LogicalResourceId:  aws.String("ResSubnet"),
		ResourceType:       aws.String("AWS::EC2::Subnet"),
		ResourceStatus:     types.ResourceStatusUpdateComplete,
		Timestamp:          &now,
	}
	m.events[stackKey] = append(m.events[stackKey], event)
	if stack.StackName != nil && aws.ToString(stack.StackName) != stackKey {
		m.events[aws.ToString(stack.StackName)] = append(m.events[aws.ToString(stack.StackName)], event)
	}

	return &cloudformation.UpdateStackOutput{
		StackId: aws.String(stackKey),
	}, nil
}

func (m *mockCfnClient) DescribeStacks(ctx context.Context, params *cloudformation.DescribeStacksInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DescribeStacksOutput, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	stackKey := aws.ToString(params.StackName)
	if stack, exists := m.stacks[stackKey]; exists {
		return &cloudformation.DescribeStacksOutput{
			Stacks: []types.Stack{*stack},
		}, nil
	}

	return nil, fmt.Errorf("Stack with id %s does not exist", stackKey)
}

func (m *mockCfnClient) DeleteStack(ctx context.Context, params *cloudformation.DeleteStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DeleteStackOutput, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.deleteCalls++

	stackKey := aws.ToString(params.StackName)
	if stack, exists := m.stacks[stackKey]; exists {
		stack.StackStatus = types.StackStatusDeleteComplete
	}

	return &cloudformation.DeleteStackOutput{}, nil
}

func (m *mockCfnClient) DescribeStackEvents(ctx context.Context, params *cloudformation.DescribeStackEventsInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DescribeStackEventsOutput, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	stackKey := aws.ToString(params.StackName)
	if events, exists := m.events[stackKey]; exists && len(events) > 0 {
		return &cloudformation.DescribeStackEventsOutput{
			StackEvents: events,
		}, nil
	}

	now := time.Now()
	return &cloudformation.DescribeStackEventsOutput{
		StackEvents: []types.StackEvent{
			{
				LogicalResourceId: aws.String("ResVPC"),
				ResourceType:      aws.String("AWS::EC2::VPC"),
				ResourceStatus:    types.ResourceStatusCreateComplete,
				Timestamp:         &now,
			},
		},
	}, nil
}

func (m *mockCfnClient) CancelUpdateStack(ctx context.Context, params *cloudformation.CancelUpdateStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.CancelUpdateStackOutput, error) {
	return &cloudformation.CancelUpdateStackOutput{}, nil
}

func setupIntegrationApp(t *testing.T) (*gin.Engine, *rsa.PrivateKey, string, string, *mockCfnClient) {
	gin.SetMode(gin.TestMode)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	// 1. Database in-memory with AutoMigrate
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	require.NoError(t, err)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)

	err = db.AutoMigrate(
		&models.UserModel{},
		&models.ProjectModel{},
		&models.DiagramModel{},
		&models.TargetModel{},
		&models.DeploymentModel{},
	)
	require.NoError(t, err)

	// 2. Encryption
	encryptor, err := crypto.NewAESGCMEncryptor("12345678901234567890123456789012")
	require.NoError(t, err)

	// 3. Repositories
	projectRepo := repository.NewGormProjectRepo(db)
	diagramRepo := repository.NewGormDiagramRepo(db)
	targetRepo := repository.NewGormTargetRepo(db, encryptor)
	deploymentRepo := repository.NewGormDeploymentRepo(db)

	// 4. Rule Provider & Validator Engine
	ruleProvider := static.NewStaticProvider()
	valEngine := validator.NewValidationEngine(ruleProvider)

	// 5. Deployer Router with Mock CFN Client
	mockClient := newMockCfnClient()
	cfnDeployer := cfn.NewCfnDeployerWithClientFactory(func(ctx context.Context, target *domain.Target) (cfn.CloudFormationClient, error) {
		return mockClient, nil
	})
	deployerRouter := deployer.NewDeployerRouter(cfnDeployer)

	// 6. Services
	projectService := services.NewProjectService(projectRepo)
	targetService := services.NewTargetService(targetRepo)
	diagramService := services.NewDiagramService(diagramRepo, projectService, targetService, valEngine)
	deploymentService := services.NewDeploymentService(deploymentRepo, deployerRouter, diagramService, targetService, logger)

	// 7. Handlers
	projectHandler := handlers.NewProjectHandler(projectService, logger)
	diagramHandler := handlers.NewDiagramHandler(diagramService, logger)
	targetHandler := handlers.NewTargetHandler(targetService, logger)
	deploymentHandler := handlers.NewDeploymentHandler(deploymentService, logger)

	// 8. Auth Middleware with Test RSA Keypair
	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	issuer := "https://auth.diagram2iac.com"
	audience := "diagram2iac-api"

	customKeyfunc := func(token *jwt.Token) (interface{}, error) {
		return &privKey.PublicKey, nil
	}
	authMw := middleware.NewAuthMiddlewareWithKeyfunc(customKeyfunc, issuer, audience, logger)

	// 9. Routes (matches setupRoutes from cmd/api/main.go)
	r := gin.New()
	api := r.Group("/api/v1")
	api.Use(authMw.RequireAuth())
	{
		projects := api.Group("/projects")
		{
			projects.POST("", projectHandler.Create)
			projects.GET("", projectHandler.List)
			projects.GET("/:project_id", projectHandler.GetByID)
			projects.PATCH("/:project_id", projectHandler.UpdateMetadata)
			projects.DELETE("/:project_id", projectHandler.Delete)
		}

		diagrams := api.Group("/projects/:project_id/diagrams")
		{
			diagrams.POST("", diagramHandler.Create)
			diagrams.GET("", diagramHandler.ListByProjectID)
			diagrams.GET("/:diagram_id", diagramHandler.GetByID)
			diagrams.PATCH("/:diagram_id", diagramHandler.UpdateMetadata)
			diagrams.PUT("/:diagram_id/data", diagramHandler.SaveData)
			diagrams.PUT("/:diagram_id/validate", diagramHandler.ValidateData)
			diagrams.DELETE("/:diagram_id", diagramHandler.Delete)
		}

		targets := api.Group("/targets")
		{
			targets.POST("", targetHandler.Create)
			targets.GET("", targetHandler.List)
			targets.GET("/:id", targetHandler.GetByID)
			targets.PUT("/:id", targetHandler.Update)
			targets.POST("/:id/rotate-credentials", targetHandler.RotateCredentials)
			targets.DELETE("/:id", targetHandler.Delete)
		}

		deployments := api.Group("/projects/:project_id/diagrams/:diagram_id/deployments")
		{
			deployments.POST("", deploymentHandler.Deploy)
			deployments.GET("", deploymentHandler.ListByDiagramID)
			deployments.GET("/:deployment_id", deploymentHandler.GetByID)
			deployments.GET("/:deployment_id/status", deploymentHandler.SyncStatus)
			deployments.POST("/:deployment_id/cancel", deploymentHandler.Cancel)
			deployments.POST("/:deployment_id/destroy", deploymentHandler.Destroy)
			deployments.GET("/:deployment_id/logs", deploymentHandler.Logs)
		}
	}

	return r, privKey, issuer, audience, mockClient
}

func generateToken(t *testing.T, privKey *rsa.PrivateKey, sub, issuer, audience string) string {
	claims := jwt.MapClaims{
		"sub": sub,
		"iss": issuer,
		"aud": audience,
		"iat": time.Now().Unix(),
		"exp": time.Now().Add(1 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tokenStr, err := token.SignedString(privKey)
	require.NoError(t, err)
	return tokenStr
}

func doRequest(t *testing.T, router *gin.Engine, method, url, token string, body interface{}) *httptest.ResponseRecorder {
	var bodyReader io.Reader
	if body != nil {
		jsonBytes, err := json.Marshal(body)
		require.NoError(t, err)
		bodyReader = bytes.NewReader(jsonBytes)
	}

	req, err := http.NewRequest(method, url, bodyReader)
	require.NoError(t, err)

	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestE2E_FullUserLifecycle_And_AntiIDOR(t *testing.T) {
	router, privKey, issuer, audience, mockClient := setupIntegrationApp(t)

	userAToken := generateToken(t, privKey, "user-alice-100", issuer, audience)
	userBToken := generateToken(t, privKey, "user-bob-200", issuer, audience)

	// Step 1: Unauthenticated request should be rejected with 401
	t.Run("Security - Unauthenticated Request Returns 401", func(t *testing.T) {
		rec := doRequest(t, router, http.MethodGet, "/api/v1/projects", "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	// Step 2: Alice creates a Project
	var aliceProjectID uint
	t.Run("Alice creates Project", func(t *testing.T) {
		payload := dto.CreateProjectRequest{
			Name:        "Production Infrastructure",
			Description: "Main production AWS cloud stack",
		}
		rec := doRequest(t, router, http.MethodPost, "/api/v1/projects", userAToken, payload)
		require.Equal(t, http.StatusCreated, rec.Code)

		var resp dto.ProjectResponse
		err := json.Unmarshal(rec.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, "Production Infrastructure", resp.Name)
		assert.NotZero(t, resp.ID)
		aliceProjectID = resp.ID
	})

	// Step 3: Alice creates a Deployment Target with AWS Credentials
	var aliceTargetID uint
	t.Run("Alice creates Target (encrypted credentials)", func(t *testing.T) {
		payload := dto.CreateTargetRequest{
			Name:     "AWS Prod Account",
			Provider: domain.ProviderAWS,
			Credentials: map[string]interface{}{
				"auth_type":  "aws_access_key",
				"access_key": "AKIAALICEPROD12345",
				"secret_key": "SECRETALICEPROD98765",
				"region":     "us-east-1",
			},
		}
		rec := doRequest(t, router, http.MethodPost, "/api/v1/targets", userAToken, payload)
		require.Equal(t, http.StatusCreated, rec.Code)

		var resp dto.TargetResponse
		err := json.Unmarshal(rec.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, "AWS Prod Account", resp.Name)
		assert.Equal(t, domain.ProviderAWS, resp.Provider)
		assert.NotZero(t, resp.ID)
		aliceTargetID = resp.ID
	})

	// Step 4: Bob (Attacker) tries to access Alice's Target -> 404 Not Found
	t.Run("Security Anti-IDOR - Bob cannot access or mutate Alice's Target", func(t *testing.T) {
		// GET
		rec := doRequest(t, router, http.MethodGet, fmt.Sprintf("/api/v1/targets/%d", aliceTargetID), userBToken, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code)

		// PUT (Update)
		newName := "Hijacked Target"
		rec = doRequest(t, router, http.MethodPut, fmt.Sprintf("/api/v1/targets/%d", aliceTargetID), userBToken, dto.UpdateTargetRequest{Name: &newName})
		assert.Equal(t, http.StatusNotFound, rec.Code)

		// DELETE
		rec = doRequest(t, router, http.MethodDelete, fmt.Sprintf("/api/v1/targets/%d", aliceTargetID), userBToken, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	// Step 5: Alice creates a Diagram under her Project referencing her Target
	var aliceDiagramID uint
	t.Run("Alice creates Diagram linked to Target", func(t *testing.T) {
		payload := dto.CreateDiagramRequest{
			Name:     "Web Architecture Diagram",
			TargetID: &aliceTargetID,
		}
		rec := doRequest(t, router, http.MethodPost, fmt.Sprintf("/api/v1/projects/%d/diagrams", aliceProjectID), userAToken, payload)
		require.Equal(t, http.StatusCreated, rec.Code)

		var resp dto.DiagramResponse
		err := json.Unmarshal(rec.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, "Web Architecture Diagram", resp.Name)
		assert.Equal(t, string(domain.DiagramStatusDraft), resp.Status)
		aliceDiagramID = resp.ID
	})

	// Step 6: Alice saves visual canvas Data (React Flow nodes & edges: VPC -> Subnet -> EC2)
	t.Run("Alice saves Canvas Data (VPC + Subnet + EC2)", func(t *testing.T) {
		canvasData := dto.DiagramDataRequest{
			Nodes: []dto.NodeDTO{
				{
					ID:   "vpc-node-1",
					Type: domain.ResourceTypeAWSVPC,
					Position: dto.PositionDTO{X: 100, Y: 100},
					Properties: map[string]interface{}{
						string(domain.PropKeyCIDRBlock): "10.0.0.0/16",
					},
				},
				{
					ID:   "subnet-node-1",
					Type: domain.ResourceTypeAWSSubnet,
					Position: dto.PositionDTO{X: 200, Y: 200},
					Properties: map[string]interface{}{
						string(domain.PropKeyCIDRBlock): "10.0.1.0/24",
					},
				},
				{
					ID:   "ec2-node-1",
					Type: domain.ResourceTypeAWSEC2Instance,
					Position: dto.PositionDTO{X: 300, Y: 300},
					Properties: map[string]interface{}{
						string(domain.PropKeyAMI):          "ami-0c55b159cbfafe1f0",
						string(domain.PropKeyInstanceType): "t3.micro",
					},
				},
			},
			Edges: []dto.EdgeDTO{
				{
					SourceID: "subnet-node-1",
					TargetID: "vpc-node-1",
				},
				{
					SourceID: "ec2-node-1",
					TargetID: "subnet-node-1",
				},
			},
		}

		rec := doRequest(t, router, http.MethodPut, fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/data", aliceProjectID, aliceDiagramID), userAToken, canvasData)
		require.Equal(t, http.StatusOK, rec.Code)
	})

	// Step 7: Alice validates the diagram graph
	t.Run("Alice validates Diagram", func(t *testing.T) {
		validData := dto.DiagramDataRequest{
			Nodes: []dto.NodeDTO{
				{
					ID:   "vpc-node-1",
					Type: domain.ResourceTypeAWSVPC,
					Position: dto.PositionDTO{X: 100, Y: 100},
					Properties: map[string]interface{}{
						string(domain.PropKeyCIDRBlock): "10.0.0.0/16",
					},
				},
			},
			Edges: []dto.EdgeDTO{},
		}
		rec := doRequest(t, router, http.MethodPut, fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/validate", aliceProjectID, aliceDiagramID), userAToken, validData)
		require.Equal(t, http.StatusOK, rec.Code)

		var valResp dto.ValidationResultRequest
		err := json.Unmarshal(rec.Body.Bytes(), &valResp)
		require.NoError(t, err)
		assert.True(t, valResp.Valid)
	})

	// Step 8: Bob tries to trigger Deployment on Alice's diagram -> 404 / Access Denied
	t.Run("Security Anti-IDOR - Bob cannot trigger Deployment on Alice's Diagram", func(t *testing.T) {
		deployPayload := dto.CreateDeploymentRequest{
			TargetID: aliceTargetID,
		}
		rec := doRequest(t, router, http.MethodPost, fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments", aliceProjectID, aliceDiagramID), userBToken, deployPayload)
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	// Step 9: Alice triggers Deployment
	var deploymentID uint
	t.Run("Alice triggers Deployment", func(t *testing.T) {
		deployPayload := dto.CreateDeploymentRequest{
			TargetID: aliceTargetID,
		}
		rec := doRequest(t, router, http.MethodPost, fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments", aliceProjectID, aliceDiagramID), userAToken, deployPayload)
		require.Equal(t, http.StatusCreated, rec.Code)

		var depResp dto.DeploymentResponse
		err := json.Unmarshal(rec.Body.Bytes(), &depResp)
		require.NoError(t, err)
		assert.Equal(t, string(domain.DeploymentStatusPending), depResp.Status)
		assert.NotZero(t, depResp.ID)
		deploymentID = depResp.ID
	})

	// Step 10: Wait for background deployment process to initialize stack in cloud provider
	require.Eventually(t, func() bool {
		rec := doRequest(t, router, http.MethodGet, fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/%d", aliceProjectID, aliceDiagramID, deploymentID), userAToken, nil)
		if rec.Code != http.StatusOK {
			return false
		}
		var d dto.DeploymentResponse
		_ = json.Unmarshal(rec.Body.Bytes(), &d)
		return d.Status == string(domain.DeploymentStatusRunning)
	}, 2*time.Second, 50*time.Millisecond, "Background deployment goroutine did not reach RUNNING status")

	// Step 11: Alice syncs and checks status
	t.Run("Alice syncs Deployment status", func(t *testing.T) {
		rec := doRequest(t, router, http.MethodGet, fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/%d/status", aliceProjectID, aliceDiagramID, deploymentID), userAToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)

		var depResp dto.DeploymentResponse
		err := json.Unmarshal(rec.Body.Bytes(), &depResp)
		require.NoError(t, err)
		// Mock CFN returns CREATE_COMPLETE -> transitions to SUCCESS
		assert.Equal(t, string(domain.DeploymentStatusSuccess), depResp.Status)
	})

	// Step 12: Alice gets deployment execution logs
	t.Run("Alice views Deployment Logs", func(t *testing.T) {
		rec := doRequest(t, router, http.MethodGet, fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/%d/logs", aliceProjectID, aliceDiagramID, deploymentID), userAToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)

		var logs []dto.LogEntryResponse
		err := json.Unmarshal(rec.Body.Bytes(), &logs)
		require.NoError(t, err)
		assert.NotEmpty(t, logs)
		assert.Equal(t, 1, mockClient.createCalls)
		assert.Equal(t, 0, mockClient.updateCalls)
	})

	// Step 13: Alice updates diagram topology (adds second Subnet for UpdateStack)
	updatedData := dto.DiagramDataRequest{
		Nodes: []dto.NodeDTO{
			{
				ID:   "vpc-node-1",
				Type: domain.ResourceTypeAWSVPC,
				Position: dto.PositionDTO{X: 100, Y: 100},
				Properties: map[string]interface{}{
					string(domain.PropKeyCIDRBlock): "10.0.0.0/16",
				},
			},
			{
				ID:   "subnet-node-1",
				Type: domain.ResourceTypeAWSSubnet,
				Position: dto.PositionDTO{X: 200, Y: 200},
				Properties: map[string]interface{}{
					string(domain.PropKeyCIDRBlock): "10.0.1.0/24",
				},
			},
			{
				ID:   "subnet-node-2",
				Type: domain.ResourceTypeAWSSubnet,
				Position: dto.PositionDTO{X: 250, Y: 250},
				Properties: map[string]interface{}{
					string(domain.PropKeyCIDRBlock): "10.0.2.0/24",
				},
			},
			{
				ID:   "ec2-node-1",
				Type: domain.ResourceTypeAWSEC2Instance,
				Position: dto.PositionDTO{X: 300, Y: 300},
				Properties: map[string]interface{}{
					string(domain.PropKeyAMI):          "ami-0c55b159cbfafe1f0",
					string(domain.PropKeyInstanceType): "t3.micro",
				},
			},
		},
		Edges: []dto.EdgeDTO{
			{
				SourceID: "subnet-node-1",
				TargetID: "vpc-node-1",
			},
			{
				SourceID: "subnet-node-2",
				TargetID: "vpc-node-1",
			},
			{
				SourceID: "ec2-node-1",
				TargetID: "subnet-node-1",
			},
		},
	}

	t.Run("Alice updates Diagram Canvas Data for update", func(t *testing.T) {
		rec := doRequest(t, router, http.MethodPut, fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/data", aliceProjectID, aliceDiagramID), userAToken, updatedData)
		require.Equal(t, http.StatusOK, rec.Code)
	})

	// Step 14: Alice validates updated Diagram (transitions to VALIDATED)
	t.Run("Alice validates updated Diagram", func(t *testing.T) {
		rec := doRequest(t, router, http.MethodPut, fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/validate", aliceProjectID, aliceDiagramID), userAToken, updatedData)
		require.Equal(t, http.StatusOK, rec.Code)

		var valResp dto.ValidationResultRequest
		err := json.Unmarshal(rec.Body.Bytes(), &valResp)
		require.NoError(t, err)
		assert.True(t, valResp.Valid)
	})

	// Step 15: Alice triggers second Deployment (executes UpdateStack in CloudFormation)
	var secondDeploymentID uint
	t.Run("Alice triggers second Deployment (UpdateStack)", func(t *testing.T) {
		deployPayload := dto.CreateDeploymentRequest{
			TargetID: aliceTargetID,
		}
		rec := doRequest(t, router, http.MethodPost, fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments", aliceProjectID, aliceDiagramID), userAToken, deployPayload)
		require.Equal(t, http.StatusCreated, rec.Code)

		var depResp dto.DeploymentResponse
		err := json.Unmarshal(rec.Body.Bytes(), &depResp)
		require.NoError(t, err)
		assert.Equal(t, string(domain.DeploymentStatusPending), depResp.Status)
		assert.NotZero(t, depResp.ID)
		assert.NotEqual(t, deploymentID, depResp.ID)
		secondDeploymentID = depResp.ID
	})

	// Step 16: Wait for second deployment to reach RUNNING status
	require.Eventually(t, func() bool {
		rec := doRequest(t, router, http.MethodGet, fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/%d", aliceProjectID, aliceDiagramID, secondDeploymentID), userAToken, nil)
		if rec.Code != http.StatusOK {
			return false
		}
		var d dto.DeploymentResponse
		_ = json.Unmarshal(rec.Body.Bytes(), &d)
		return d.Status == string(domain.DeploymentStatusRunning)
	}, 2*time.Second, 50*time.Millisecond, "Second deployment goroutine did not reach RUNNING status")

	// Step 17: Alice syncs second Deployment status -> verifies UpdateStack was called
	t.Run("Alice syncs second Deployment status (UpdateStack verification)", func(t *testing.T) {
		rec := doRequest(t, router, http.MethodGet, fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/%d/status", aliceProjectID, aliceDiagramID, secondDeploymentID), userAToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)

		var depResp dto.DeploymentResponse
		err := json.Unmarshal(rec.Body.Bytes(), &depResp)
		require.NoError(t, err)
		assert.Equal(t, string(domain.DeploymentStatusSuccess), depResp.Status)

		// Verify CloudFormation invocation metrics: exactly 1 CreateStack and 1 UpdateStack
		assert.Equal(t, 1, mockClient.createCalls)
		assert.Equal(t, 1, mockClient.updateCalls)
	})

	// Step 18: Alice gets execution logs of second deployment
	t.Run("Alice views second Deployment Logs", func(t *testing.T) {
		rec := doRequest(t, router, http.MethodGet, fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/%d/logs", aliceProjectID, aliceDiagramID, secondDeploymentID), userAToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)

		var logs []dto.LogEntryResponse
		err := json.Unmarshal(rec.Body.Bytes(), &logs)
		require.NoError(t, err)
		assert.NotEmpty(t, logs)
	})

	// Step 19: Security / Domain Integrity - Cannot destroy superseded historical deployment
	t.Run("Security & State Integrity - Cannot destroy superseded historical Deployment", func(t *testing.T) {
		rec := doRequest(t, router, http.MethodPost, fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/%d/destroy", aliceProjectID, aliceDiagramID, deploymentID), userAToken, nil)
		assert.Equal(t, http.StatusConflict, rec.Code)
	})

	// Step 20: Alice destroys the active deployed infrastructure
	t.Run("Alice destroys active Deployment", func(t *testing.T) {
		rec := doRequest(t, router, http.MethodPost, fmt.Sprintf("/api/v1/projects/%d/diagrams/%d/deployments/%d/destroy", aliceProjectID, aliceDiagramID, secondDeploymentID), userAToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)

		var depResp dto.DeploymentResponse
		err := json.Unmarshal(rec.Body.Bytes(), &depResp)
		require.NoError(t, err)
		assert.Equal(t, string(domain.DeploymentStatusDestroying), depResp.Status)
		require.Eventually(t, func() bool {
			mockClient.mu.Lock()
			defer mockClient.mu.Unlock()
			return mockClient.deleteCalls == 1
		}, 2*time.Second, 50*time.Millisecond, "DeleteStack was not called in background goroutine")
	})
}
