package cfn

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/cloudformation"
	"github.com/aws/aws-sdk-go-v2/service/cloudformation/types"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
)

// CloudFormationClient defines the subset of AWS CloudFormation SDK methods used by CfnDeployer.
type CloudFormationClient interface {
	CreateStack(ctx context.Context, params *cloudformation.CreateStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.CreateStackOutput, error)
	DescribeStacks(ctx context.Context, params *cloudformation.DescribeStacksInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DescribeStacksOutput, error)
	DeleteStack(ctx context.Context, params *cloudformation.DeleteStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DeleteStackOutput, error)
	DescribeStackEvents(ctx context.Context, params *cloudformation.DescribeStackEventsInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DescribeStackEventsOutput, error)
	CancelUpdateStack(ctx context.Context, params *cloudformation.CancelUpdateStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.CancelUpdateStackOutput, error)
}

// ClientFactory is a function that produces a CloudFormationClient.
type ClientFactory func(ctx context.Context, target *domain.Target) (CloudFormationClient, error)

type CfnDeployer struct {
	clientFactory ClientFactory
}

func NewCfnDeployer() *CfnDeployer {
	return &CfnDeployer{
		clientFactory: defaultClientFactory,
	}
}

func NewCfnDeployerWithClientFactory(factory ClientFactory) *CfnDeployer {
	return &CfnDeployer{
		clientFactory: factory,
	}
}

func defaultClientFactory(ctx context.Context, target *domain.Target) (CloudFormationClient, error) {
	switch creds := target.Credentials.(type) {
	case *domain.AwsAccessKeyCredentials:
		cfg, err := config.LoadDefaultConfig(ctx,
			config.WithRegion(creds.Region),
			config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(creds.AccessKey, creds.SecretKey, "")),
		)
		if err != nil {
			return nil, err
		}
		return cloudformation.NewFromConfig(cfg), nil
	default:
		return nil, domain.ErrInvalidCredentials
	}
}

func (d *CfnDeployer) getClient(ctx context.Context, target *domain.Target) (CloudFormationClient, error) {
	if d.clientFactory != nil {
		return d.clientFactory(ctx, target)
	}
	return defaultClientFactory(ctx, target)
}

func (d *CfnDeployer) Deploy(ctx context.Context, diagram *domain.Diagram, target *domain.Target) (string, error) {
	client, err := d.getClient(ctx, target)
	if err != nil {
		return "", fmt.Errorf("CfnDeployer.Deploy - failed to get client: %w", err)
	}
	stackName := fmt.Sprintf("project-%d-diagram-%d", diagram.ProjectID, diagram.ID)
	templateBody, err := translateDiagram(diagram)
	if err != nil {
		return "", fmt.Errorf("CfnDeployer.Deploy - failed to translate diagram: %w", err)
	}
	input := &cloudformation.CreateStackInput{
		StackName:    aws.String(stackName),
		TemplateBody: aws.String(templateBody),
	}
	output, err := client.CreateStack(ctx, input)
	if err != nil {
		return "", fmt.Errorf("CfnDeployer.Deploy - failed to create stack: %w", err)
	}
	return aws.ToString(output.StackId), nil
}

func (d *CfnDeployer) Status(ctx context.Context, providerID string, target *domain.Target) (domain.DeploymentStatus, string, error) {
	client, err := d.getClient(ctx, target)
	if err != nil {
		return "", "", fmt.Errorf("CfnDeployer.Status - failed to get client: %w", err)
	}
	input := &cloudformation.DescribeStacksInput{
		StackName: aws.String(providerID),
	}
	output, err := client.DescribeStacks(ctx, input)
	if err != nil {
		return "", "", fmt.Errorf("CfnDeployer.Status - failed to describe stack: %w", err)
	}

	if len(output.Stacks) == 0 {
		return "", "", fmt.Errorf("CfnDeployer.Status - stack not found")
	}

	stack := output.Stacks[0]
	domainStatus := mapCfnStatusToDomain(stack.StackStatus)
	return domainStatus, aws.ToString(stack.StackStatusReason), nil
}

func (d *CfnDeployer) Destroy(ctx context.Context, providerID string, diagram *domain.Diagram, target *domain.Target) error {
	client, err := d.getClient(ctx, target)
	if err != nil {
		return fmt.Errorf("CfnDeployer.Destroy - failed to get client: %w", err)
	}
	input := &cloudformation.DeleteStackInput{
		StackName: aws.String(providerID),
	}
	_, err = client.DeleteStack(ctx, input)
	if err != nil {
		return fmt.Errorf("CfnDeployer.Destroy - failed to delete stack: %w", err)
	}
	return nil
}

func (d *CfnDeployer) Logs(ctx context.Context, providerID string, target *domain.Target) ([]domain.LogEntry, error) {
	client, err := d.getClient(ctx, target)
	if err != nil {
		return nil, fmt.Errorf("CfnDeployer.Logs - failed to get client: %w", err)
	}
	input := &cloudformation.DescribeStackEventsInput{
		StackName: aws.String(providerID),
	}
	output, err := client.DescribeStackEvents(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("CfnDeployer.Logs - failed to describe stack events: %w", err)
	}
	var logs []domain.LogEntry
	for _, event := range output.StackEvents {
		timestamp := time.Now()
		if event.Timestamp != nil {
			timestamp = *event.Timestamp
		}

		message := fmt.Sprintf("[%s] %s: %s",
			aws.ToString(event.ResourceType),
			aws.ToString(event.LogicalResourceId),
			string(event.ResourceStatus),
		)
		if event.ResourceStatusReason != nil && *event.ResourceStatusReason != "" {
			message = fmt.Sprintf("%s - %s", message, *event.ResourceStatusReason)
		}

		logs = append(logs, domain.LogEntry{
			Timestamp: timestamp,
			Message:   message,
		})
	}
	return logs, nil
}

func (d *CfnDeployer) Cancel(ctx context.Context, providerID string, target *domain.Target) error {
	client, err := d.getClient(ctx, target)
	if err != nil {
		return fmt.Errorf("CfnDeployer.Cancel - failed to get client: %w", err)
	}
	
	descInput := &cloudformation.DescribeStacksInput{
        StackName: aws.String(providerID),
    }
    descOutput, err := client.DescribeStacks(ctx, descInput)
    if err != nil {
        return fmt.Errorf("CfnDeployer.Cancel - failed to describe stack: %w", err)
    }

    if len(descOutput.Stacks) == 0 {
        return fmt.Errorf("CfnDeployer.Cancel - stack not found")
    }

    stackStatus := descOutput.Stacks[0].StackStatus

    if stackStatus == types.StackStatusUpdateInProgress {
        _, err = client.CancelUpdateStack(ctx, &cloudformation.CancelUpdateStackInput{
            StackName: aws.String(providerID),
        })
        if err != nil {
            return fmt.Errorf("CfnDeployer.Cancel - failed to cancel stack update: %w", err)
        }
    } else {
		_, err = client.DeleteStack(ctx, &cloudformation.DeleteStackInput{
			StackName: aws.String(providerID),
		})
		if err != nil {
			return fmt.Errorf("CfnDeployer.Cancel - failed to delete stack: %w", err)
		}
	}
    return nil
}

func mapCfnStatusToDomain(cfnStatus types.StackStatus) domain.DeploymentStatus {
    switch cfnStatus {

    case types.StackStatusCreateInProgress,
         types.StackStatusUpdateInProgress,
         types.StackStatusReviewInProgress,
         types.StackStatusImportInProgress:
        return domain.DeploymentStatusRunning

    case types.StackStatusCreateComplete,
         types.StackStatusUpdateComplete,
         types.StackStatusImportComplete:
        return domain.DeploymentStatusSuccess

    case types.StackStatusDeleteInProgress:
        return domain.DeploymentStatusDestroying

	case types.StackStatusDeleteComplete:
        return domain.DeploymentStatusDestroyed

    case types.StackStatusCreateFailed,
         types.StackStatusUpdateFailed,
         types.StackStatusDeleteFailed,
         types.StackStatusImportRollbackComplete:
        return domain.DeploymentStatusFailed

    case types.StackStatusRollbackInProgress,
         types.StackStatusUpdateRollbackInProgress,
         types.StackStatusImportRollbackInProgress:
        return domain.DeploymentStatusRunning

    case types.StackStatusRollbackComplete,
         types.StackStatusUpdateRollbackComplete,
         types.StackStatusUpdateRollbackFailed,
         types.StackStatusRollbackFailed:
        return domain.DeploymentStatusFailed

    default:
        return domain.DeploymentStatusFailed
    }
}