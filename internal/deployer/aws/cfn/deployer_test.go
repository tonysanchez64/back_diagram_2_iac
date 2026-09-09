package cfn

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudformation"
	"github.com/aws/aws-sdk-go-v2/service/cloudformation/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
)

// mockCfnClient implements CloudFormationClient for testing.
type mockCfnClient struct {
	createStackFn         func(ctx context.Context, params *cloudformation.CreateStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.CreateStackOutput, error)
	updateStackFn         func(ctx context.Context, params *cloudformation.UpdateStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.UpdateStackOutput, error)
	describeStacksFn      func(ctx context.Context, params *cloudformation.DescribeStacksInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DescribeStacksOutput, error)
	deleteStackFn         func(ctx context.Context, params *cloudformation.DeleteStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DeleteStackOutput, error)
	describeStackEventsFn func(ctx context.Context, params *cloudformation.DescribeStackEventsInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DescribeStackEventsOutput, error)
	cancelUpdateStackFn   func(ctx context.Context, params *cloudformation.CancelUpdateStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.CancelUpdateStackOutput, error)
}

func (m *mockCfnClient) UpdateStack(ctx context.Context, params *cloudformation.UpdateStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.UpdateStackOutput, error) {
	if m.updateStackFn != nil {
		return m.updateStackFn(ctx, params, optFns...)
	}
	return &cloudformation.UpdateStackOutput{StackId: aws.String("arn:aws:cloudformation:us-east-1:123456789012:stack/test-stack/id")}, nil
}

func (m *mockCfnClient) CreateStack(ctx context.Context, params *cloudformation.CreateStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.CreateStackOutput, error) {
	if m.createStackFn != nil {
		return m.createStackFn(ctx, params, optFns...)
	}
	return &cloudformation.CreateStackOutput{StackId: aws.String("arn:aws:cloudformation:us-east-1:123456789012:stack/test-stack/id")}, nil
}

func (m *mockCfnClient) DescribeStacks(ctx context.Context, params *cloudformation.DescribeStacksInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DescribeStacksOutput, error) {
	if m.describeStacksFn != nil {
		return m.describeStacksFn(ctx, params, optFns...)
	}
	return &cloudformation.DescribeStacksOutput{}, nil
}

func (m *mockCfnClient) DeleteStack(ctx context.Context, params *cloudformation.DeleteStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DeleteStackOutput, error) {
	if m.deleteStackFn != nil {
		return m.deleteStackFn(ctx, params, optFns...)
	}
	return &cloudformation.DeleteStackOutput{}, nil
}

func (m *mockCfnClient) DescribeStackEvents(ctx context.Context, params *cloudformation.DescribeStackEventsInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DescribeStackEventsOutput, error) {
	if m.describeStackEventsFn != nil {
		return m.describeStackEventsFn(ctx, params, optFns...)
	}
	return &cloudformation.DescribeStackEventsOutput{}, nil
}

func (m *mockCfnClient) CancelUpdateStack(ctx context.Context, params *cloudformation.CancelUpdateStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.CancelUpdateStackOutput, error) {
	if m.cancelUpdateStackFn != nil {
		return m.cancelUpdateStackFn(ctx, params, optFns...)
	}
	return &cloudformation.CancelUpdateStackOutput{}, nil
}

func testTargetAWS() *domain.Target {
	return &domain.Target{
		ID:       1,
		Name:     "AWS Target",
		Provider: domain.ProviderAWS,
		Credentials: &domain.AwsAccessKeyCredentials{
			AuthType:  domain.AuthTypeAWSAccessKey,
			AccessKey: "test-access-key",
			SecretKey: "test-secret-key",
			Region:    "us-east-1",
		},
	}
}

func testDiagramValid() *domain.Diagram {
	return &domain.Diagram{
		ID:        1,
		ProjectID: 10,
		Data: domain.DiagramData{
			Nodes: []domain.Node{
				{
					ID:   "vpc-1",
					Type: domain.ResourceTypeAWSVPC,
					Properties: map[domain.PropertyKey]interface{}{
						domain.PropKeyCIDRBlock: "10.0.0.0/16",
					},
				},
			},
			Edges: []domain.Edge{},
		},
	}
}

func TestCfnDeployer_Constructors(t *testing.T) {
	d1 := NewCfnDeployer()
	assert.NotNil(t, d1)
	assert.NotNil(t, d1.clientFactory)

	d2 := NewCfnDeployerWithClientFactory(func(ctx context.Context, target *domain.Target) (CloudFormationClient, error) {
		return &mockCfnClient{}, nil
	})
	assert.NotNil(t, d2)
}

func TestCfnDeployer_Deploy_Success(t *testing.T) {
	var requestToken string
	mock := &mockCfnClient{
		createStackFn: func(ctx context.Context, params *cloudformation.CreateStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.CreateStackOutput, error) {
			assert.Equal(t, "project-10-diagram-1", *params.StackName)
			assert.Contains(t, *params.TemplateBody, "AWS::EC2::VPC")
			requestToken = aws.ToString(params.ClientRequestToken)
			return &cloudformation.CreateStackOutput{
				StackId: aws.String("arn:aws:cloudformation:us-east-1:123456789:stack/project-10-diagram-1/xyz"),
			}, nil
		},
	}

	deployer := NewCfnDeployerWithClientFactory(func(ctx context.Context, target *domain.Target) (CloudFormationClient, error) {
		return mock, nil
	})

	stackID, operationID, err := deployer.Deploy(context.Background(), testDiagramValid(), testTargetAWS())
	require.NoError(t, err)
	assert.Equal(t, "arn:aws:cloudformation:us-east-1:123456789:stack/project-10-diagram-1/xyz", stackID)
	assert.NotEmpty(t, operationID)
	assert.Equal(t, operationID, requestToken)
}

func TestCfnDeployer_Deploy_UpdatesExistingStack(t *testing.T) {
	stackID := "arn:aws:cloudformation:us-east-1:123456789:stack/project-10-diagram-1/xyz"
	var requestToken string
	mock := &mockCfnClient{
		describeStacksFn: func(ctx context.Context, params *cloudformation.DescribeStacksInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DescribeStacksOutput, error) {
			assert.Equal(t, "project-10-diagram-1", *params.StackName)
			return &cloudformation.DescribeStacksOutput{
				Stacks: []types.Stack{{StackId: aws.String(stackID)}},
			}, nil
		},
		updateStackFn: func(ctx context.Context, params *cloudformation.UpdateStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.UpdateStackOutput, error) {
			assert.Equal(t, stackID, *params.StackName)
			assert.Contains(t, *params.TemplateBody, "AWS::EC2::VPC")
			requestToken = aws.ToString(params.ClientRequestToken)
			return &cloudformation.UpdateStackOutput{StackId: aws.String(stackID)}, nil
		},
	}

	deployer := NewCfnDeployerWithClientFactory(func(ctx context.Context, target *domain.Target) (CloudFormationClient, error) {
		return mock, nil
	})

	actualStackID, operationID, err := deployer.Deploy(context.Background(), testDiagramValid(), testTargetAWS())
	require.NoError(t, err)
	assert.Equal(t, stackID, actualStackID)
	assert.NotEmpty(t, operationID)
	assert.Equal(t, operationID, requestToken)
}

func TestCfnDeployer_Deploy_NoChangesIsSuccessful(t *testing.T) {
	stackID := "arn:aws:cloudformation:us-east-1:123456789:stack/project-10-diagram-1/xyz"
	mock := &mockCfnClient{
		describeStacksFn: func(ctx context.Context, params *cloudformation.DescribeStacksInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DescribeStacksOutput, error) {
			return &cloudformation.DescribeStacksOutput{
				Stacks: []types.Stack{{StackId: aws.String(stackID)}},
			}, nil
		},
		updateStackFn: func(ctx context.Context, params *cloudformation.UpdateStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.UpdateStackOutput, error) {
			return nil, errors.New("ValidationError: No updates are to be performed.")
		},
	}

	deployer := NewCfnDeployerWithClientFactory(func(ctx context.Context, target *domain.Target) (CloudFormationClient, error) {
		return mock, nil
	})

	actualStackID, operationID, err := deployer.Deploy(context.Background(), testDiagramValid(), testTargetAWS())
	require.NoError(t, err)
	assert.Equal(t, stackID, actualStackID)
	assert.NotEmpty(t, operationID)
}

func TestCfnDeployer_Deploy_UpdateError(t *testing.T) {
	mock := &mockCfnClient{
		describeStacksFn: func(ctx context.Context, params *cloudformation.DescribeStacksInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DescribeStacksOutput, error) {
			return &cloudformation.DescribeStacksOutput{
				Stacks: []types.Stack{{StackId: aws.String("stack-123")}},
			}, nil
		},
		updateStackFn: func(ctx context.Context, params *cloudformation.UpdateStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.UpdateStackOutput, error) {
			return nil, errors.New("update rejected")
		},
	}

	deployer := NewCfnDeployerWithClientFactory(func(ctx context.Context, target *domain.Target) (CloudFormationClient, error) {
		return mock, nil
	})

	_, _, err := deployer.Deploy(context.Background(), testDiagramValid(), testTargetAWS())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to update stack")
}

type dummyCredentials struct{}

func (d dummyCredentials) GetProvider() domain.Provider { return domain.Provider("gcp") }
func (d dummyCredentials) Validate() error              { return nil }

func TestCfnDeployer_Deploy_InvalidCredentials(t *testing.T) {
	deployer := NewCfnDeployer() // Uses defaultClientFactory

	target := &domain.Target{
		Provider:    domain.ProviderAWS,
		Credentials: dummyCredentials{},
	}

	_, _, err := deployer.Deploy(context.Background(), testDiagramValid(), target)
	assert.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInvalidCredentials))
}

func TestDefaultClientFactory_SupportedCredentialTypes(t *testing.T) {
	ctx := context.Background()

	// 1. Pointer credentials
	targetPtr := &domain.Target{
		Provider: domain.ProviderAWS,
		Credentials: &domain.AwsAccessKeyCredentials{
			AccessKey: "AKIAIOSFODNN7EXAMPLE",
			SecretKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
			Region:    "us-east-1",
		},
	}
	client, err := defaultClientFactory(ctx, targetPtr)
	assert.NoError(t, err)
	assert.NotNil(t, client)

	// 2. Value credentials
	targetVal := &domain.Target{
		Provider: domain.ProviderAWS,
		Credentials: domain.AwsAccessKeyCredentials{
			AccessKey: "AKIAIOSFODNN7EXAMPLE",
			SecretKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
			Region:    "eu-west-1",
		},
	}
	clientVal, err := defaultClientFactory(ctx, targetVal)
	assert.NoError(t, err)
	assert.NotNil(t, clientVal)
}

func TestCfnDeployer_Deploy_TranslateError(t *testing.T) {
	deployer := NewCfnDeployerWithClientFactory(func(ctx context.Context, target *domain.Target) (CloudFormationClient, error) {
		return &mockCfnClient{}, nil
	})

	// Subnet without VPC produces a translation error
	diag := &domain.Diagram{
		ID:        1,
		ProjectID: 10,
		Data: domain.DiagramData{
			Nodes: []domain.Node{
				{
					ID:   "subnet-1",
					Type: domain.ResourceTypeAWSSubnet,
				},
			},
		},
	}

	_, _, err := deployer.Deploy(context.Background(), diag, testTargetAWS())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to translate diagram")
}

func TestCfnDeployer_Deploy_AWSError(t *testing.T) {
	mock := &mockCfnClient{
		createStackFn: func(ctx context.Context, params *cloudformation.CreateStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.CreateStackOutput, error) {
			return nil, errors.New("aws api throttled")
		},
	}

	deployer := NewCfnDeployerWithClientFactory(func(ctx context.Context, target *domain.Target) (CloudFormationClient, error) {
		return mock, nil
	})

	_, _, err := deployer.Deploy(context.Background(), testDiagramValid(), testTargetAWS())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create stack")
}

func TestCfnDeployer_Status_Success(t *testing.T) {
	tests := []struct {
		name           string
		cfnStatus      types.StackStatus
		statusReason   *string
		expectedDomain domain.DeploymentStatus
	}{
		{
			name:           "Create Complete",
			cfnStatus:      types.StackStatusCreateComplete,
			statusReason:   aws.String("Stack creation succeeded"),
			expectedDomain: domain.DeploymentStatusSuccess,
		},
		{
			name:           "Create In Progress",
			cfnStatus:      types.StackStatusCreateInProgress,
			statusReason:   nil,
			expectedDomain: domain.DeploymentStatusRunning,
		},
		{
			name:           "Create Failed",
			cfnStatus:      types.StackStatusCreateFailed,
			statusReason:   aws.String("Resource allocation failed"),
			expectedDomain: domain.DeploymentStatusFailed,
		},
		{
			name:           "Delete In Progress",
			cfnStatus:      types.StackStatusDeleteInProgress,
			statusReason:   nil,
			expectedDomain: domain.DeploymentStatusDestroying,
		},
		{
			name:           "Delete Complete",
			cfnStatus:      types.StackStatusDeleteComplete,
			statusReason:   nil,
			expectedDomain: domain.DeploymentStatusDestroyed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockCfnClient{
				describeStacksFn: func(ctx context.Context, params *cloudformation.DescribeStacksInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DescribeStacksOutput, error) {
					assert.Equal(t, "stack-123", *params.StackName)
					return &cloudformation.DescribeStacksOutput{
						Stacks: []types.Stack{
							{
								StackName:         aws.String("stack-123"),
								StackStatus:       tt.cfnStatus,
								StackStatusReason: tt.statusReason,
							},
						},
					}, nil
				},
			}

			deployer := NewCfnDeployerWithClientFactory(func(ctx context.Context, target *domain.Target) (CloudFormationClient, error) {
				return mock, nil
			})

			status, reason, err := deployer.Status(context.Background(), "stack-123", testTargetAWS())
			require.NoError(t, err)
			assert.Equal(t, tt.expectedDomain, status)
			if tt.statusReason != nil {
				assert.Equal(t, *tt.statusReason, reason)
			}
		})
	}
}

func TestCfnDeployer_Status_StackNotFound(t *testing.T) {
	mock := &mockCfnClient{
		describeStacksFn: func(ctx context.Context, params *cloudformation.DescribeStacksInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DescribeStacksOutput, error) {
			return &cloudformation.DescribeStacksOutput{
				Stacks: []types.Stack{},
			}, nil
		},
	}

	deployer := NewCfnDeployerWithClientFactory(func(ctx context.Context, target *domain.Target) (CloudFormationClient, error) {
		return mock, nil
	})

	_, _, err := deployer.Status(context.Background(), "non-existent", testTargetAWS())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "stack not found")
}

func TestCfnDeployer_Status_AWSError(t *testing.T) {
	mock := &mockCfnClient{
		describeStacksFn: func(ctx context.Context, params *cloudformation.DescribeStacksInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DescribeStacksOutput, error) {
			return nil, errors.New("network timeout")
		},
	}

	deployer := NewCfnDeployerWithClientFactory(func(ctx context.Context, target *domain.Target) (CloudFormationClient, error) {
		return mock, nil
	})

	_, _, err := deployer.Status(context.Background(), "stack-123", testTargetAWS())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to describe stack")
}

func TestCfnDeployer_Destroy_Success(t *testing.T) {
	mock := &mockCfnClient{
		deleteStackFn: func(ctx context.Context, params *cloudformation.DeleteStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DeleteStackOutput, error) {
			assert.Equal(t, "stack-to-delete", *params.StackName)
			return &cloudformation.DeleteStackOutput{}, nil
		},
	}

	deployer := NewCfnDeployerWithClientFactory(func(ctx context.Context, target *domain.Target) (CloudFormationClient, error) {
		return mock, nil
	})

	err := deployer.Destroy(context.Background(), "stack-to-delete", testDiagramValid(), testTargetAWS())
	require.NoError(t, err)
}

func TestCfnDeployer_Destroy_AWSError(t *testing.T) {
	mock := &mockCfnClient{
		deleteStackFn: func(ctx context.Context, params *cloudformation.DeleteStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DeleteStackOutput, error) {
			return nil, errors.New("permission denied")
		},
	}

	deployer := NewCfnDeployerWithClientFactory(func(ctx context.Context, target *domain.Target) (CloudFormationClient, error) {
		return mock, nil
	})

	err := deployer.Destroy(context.Background(), "stack-to-delete", testDiagramValid(), testTargetAWS())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to delete stack")
}

func TestCfnDeployer_Logs_Success(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	later := now.Add(time.Second)
	mock := &mockCfnClient{
		describeStackEventsFn: func(ctx context.Context, params *cloudformation.DescribeStackEventsInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DescribeStackEventsOutput, error) {
			assert.Equal(t, "stack-123", *params.StackName)
			if aws.ToString(params.NextToken) == "page-2" {
				return &cloudformation.DescribeStackEventsOutput{
					StackEvents: []types.StackEvent{
						{
							ClientRequestToken:   aws.String("operation-123"),
							ResourceType:         aws.String("AWS::EC2::Subnet"),
							LogicalResourceId:    aws.String("Ressubnet1"),
							ResourceStatus:       types.ResourceStatusCreateFailed,
							ResourceStatusReason: aws.String("CIDR conflict"),
							Timestamp:            &later,
						},
					},
				}, nil
			}
			return &cloudformation.DescribeStackEventsOutput{
				StackEvents: []types.StackEvent{
					{
						ClientRequestToken:   aws.String("operation-123"),
						ResourceType:         aws.String("AWS::EC2::VPC"),
						LogicalResourceId:    aws.String("Resvpc1"),
						ResourceStatus:       types.ResourceStatusCreateComplete,
						ResourceStatusReason: nil,
						Timestamp:            &now,
					},
					{
						ClientRequestToken: aws.String("operation-older"),
						ResourceType:       aws.String("AWS::EC2::VPC"),
						LogicalResourceId:  aws.String("OlderVPC"),
						ResourceStatus:     types.ResourceStatusUpdateComplete,
						Timestamp:          &now,
					},
				},
				NextToken: aws.String("page-2"),
			}, nil
		},
	}

	deployer := NewCfnDeployerWithClientFactory(func(ctx context.Context, target *domain.Target) (CloudFormationClient, error) {
		return mock, nil
	})

	logs, err := deployer.Logs(context.Background(), "stack-123", "operation-123", testTargetAWS())
	require.NoError(t, err)
	require.Len(t, logs, 2)

	assert.Equal(t, now, logs[0].Timestamp)
	assert.Equal(t, "[AWS::EC2::VPC] Resvpc1: CREATE_COMPLETE", logs[0].Message)

	assert.Equal(t, now.Add(time.Second), logs[1].Timestamp)
	assert.Equal(t, "[AWS::EC2::Subnet] Ressubnet1: CREATE_FAILED - CIDR conflict", logs[1].Message)
}

func TestCfnDeployer_Logs_AWSError(t *testing.T) {
	mock := &mockCfnClient{
		describeStackEventsFn: func(ctx context.Context, params *cloudformation.DescribeStackEventsInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DescribeStackEventsOutput, error) {
			return nil, errors.New("access denied")
		},
	}

	deployer := NewCfnDeployerWithClientFactory(func(ctx context.Context, target *domain.Target) (CloudFormationClient, error) {
		return mock, nil
	})

	_, err := deployer.Logs(context.Background(), "stack-123", "operation-123", testTargetAWS())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to describe stack events")
}

func TestCfnDeployer_Cancel_WhenUpdateInProgress(t *testing.T) {
	cancelUpdateCalled := false
	mock := &mockCfnClient{
		describeStacksFn: func(ctx context.Context, params *cloudformation.DescribeStacksInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DescribeStacksOutput, error) {
			return &cloudformation.DescribeStacksOutput{
				Stacks: []types.Stack{
					{
						StackName:   aws.String("stack-updating"),
						StackStatus: types.StackStatusUpdateInProgress,
					},
				},
			}, nil
		},
		cancelUpdateStackFn: func(ctx context.Context, params *cloudformation.CancelUpdateStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.CancelUpdateStackOutput, error) {
			assert.Equal(t, "stack-updating", *params.StackName)
			cancelUpdateCalled = true
			return &cloudformation.CancelUpdateStackOutput{}, nil
		},
	}

	deployer := NewCfnDeployerWithClientFactory(func(ctx context.Context, target *domain.Target) (CloudFormationClient, error) {
		return mock, nil
	})

	err := deployer.Cancel(context.Background(), "stack-updating", testTargetAWS())
	require.NoError(t, err)
	assert.True(t, cancelUpdateCalled)
}

func TestCfnDeployer_Cancel_WhenCreateInProgress(t *testing.T) {
	deleteStackCalled := false
	mock := &mockCfnClient{
		describeStacksFn: func(ctx context.Context, params *cloudformation.DescribeStacksInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DescribeStacksOutput, error) {
			return &cloudformation.DescribeStacksOutput{
				Stacks: []types.Stack{
					{
						StackName:   aws.String("stack-creating"),
						StackStatus: types.StackStatusCreateInProgress,
					},
				},
			}, nil
		},
		deleteStackFn: func(ctx context.Context, params *cloudformation.DeleteStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DeleteStackOutput, error) {
			assert.Equal(t, "stack-creating", *params.StackName)
			deleteStackCalled = true
			return &cloudformation.DeleteStackOutput{}, nil
		},
	}

	deployer := NewCfnDeployerWithClientFactory(func(ctx context.Context, target *domain.Target) (CloudFormationClient, error) {
		return mock, nil
	})

	err := deployer.Cancel(context.Background(), "stack-creating", testTargetAWS())
	require.NoError(t, err)
	assert.True(t, deleteStackCalled)
}

func TestCfnDeployer_Cancel_StackNotFound(t *testing.T) {
	mock := &mockCfnClient{
		describeStacksFn: func(ctx context.Context, params *cloudformation.DescribeStacksInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DescribeStacksOutput, error) {
			return &cloudformation.DescribeStacksOutput{
				Stacks: []types.Stack{},
			}, nil
		},
	}

	deployer := NewCfnDeployerWithClientFactory(func(ctx context.Context, target *domain.Target) (CloudFormationClient, error) {
		return mock, nil
	})

	err := deployer.Cancel(context.Background(), "missing-stack", testTargetAWS())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "stack not found")
}

func TestMapCfnStatusToDomain(t *testing.T) {
	cases := []struct {
		input    types.StackStatus
		expected domain.DeploymentStatus
	}{
		{types.StackStatusCreateInProgress, domain.DeploymentStatusRunning},
		{types.StackStatusUpdateInProgress, domain.DeploymentStatusRunning},
		{types.StackStatusReviewInProgress, domain.DeploymentStatusRunning},
		{types.StackStatusImportInProgress, domain.DeploymentStatusRunning},
		{types.StackStatusUpdateCompleteCleanupInProgress, domain.DeploymentStatusRunning},
		{types.StackStatusCreateComplete, domain.DeploymentStatusSuccess},
		{types.StackStatusUpdateComplete, domain.DeploymentStatusSuccess},
		{types.StackStatusImportComplete, domain.DeploymentStatusSuccess},
		{types.StackStatusDeleteInProgress, domain.DeploymentStatusDestroying},
		{types.StackStatusDeleteComplete, domain.DeploymentStatusDestroyed},
		{types.StackStatusCreateFailed, domain.DeploymentStatusFailed},
		{types.StackStatusUpdateFailed, domain.DeploymentStatusFailed},
		{types.StackStatusDeleteFailed, domain.DeploymentStatusFailed},
		{types.StackStatusImportRollbackComplete, domain.DeploymentStatusFailed},
		{types.StackStatusRollbackInProgress, domain.DeploymentStatusRunning},
		{types.StackStatusUpdateRollbackInProgress, domain.DeploymentStatusRunning},
		{types.StackStatusImportRollbackInProgress, domain.DeploymentStatusRunning},
		{types.StackStatusUpdateRollbackCompleteCleanupInProgress, domain.DeploymentStatusRunning},
		{types.StackStatusRollbackComplete, domain.DeploymentStatusFailed},
		{types.StackStatusUpdateRollbackComplete, domain.DeploymentStatusFailed},
		{types.StackStatusUpdateRollbackFailed, domain.DeploymentStatusFailed},
		{types.StackStatusRollbackFailed, domain.DeploymentStatusFailed},
		{types.StackStatus("UNKNOWN_CUSTOM_STATUS"), domain.DeploymentStatusFailed},
	}

	for _, c := range cases {
		actual := mapCfnStatusToDomain(c.input)
		assert.Equal(t, c.expected, actual, "failed for status %s", c.input)
	}
}
