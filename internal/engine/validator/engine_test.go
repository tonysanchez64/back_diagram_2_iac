package validator_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"github.com/tonysanchez64/diagram2iac/internal/engine/validator"
	"github.com/tonysanchez64/diagram2iac/internal/engine/validator/provider/static"
)

func TestValidationEngine_Validate_ValidDiagram(t *testing.T) {
	ruleProvider := static.NewStaticProvider()
	engine := validator.NewValidationEngine(ruleProvider)

	diagramData := &domain.DiagramData{
		Nodes: []domain.Node{
			{
				ID:   "vpc-1",
				Type: "aws_vpc",
				Properties: map[domain.PropertyKey]interface{}{
					"cidr_block": "10.0.0.0/16",
				},
			},
			{
				ID:   "subnet-1",
				Type: "aws_subnet",
				Properties: map[domain.PropertyKey]interface{}{
					"cidr_block": "10.0.1.0/24",
				},
			},
			{
				ID:   "ec2-1",
				Type: "aws_ec2_instance",
				Properties: map[domain.PropertyKey]interface{}{
					"ami":           "ami-12345678",
					"instance_type": "t3.micro",
				},
			},
		},
		Edges: []domain.Edge{
			{SourceID: "subnet-1", TargetID: "vpc-1"},
			{SourceID: "ec2-1", TargetID: "subnet-1"},
		},
	}

	result := engine.Validate(diagramData)

	assert.True(t, result.Valid)
	assert.Empty(t, result.Errors)
}

func TestValidationEngine_Validate_InvalidResourceType(t *testing.T) {
	ruleProvider := static.NewStaticProvider()
	engine := validator.NewValidationEngine(ruleProvider)

	diagramData := &domain.DiagramData{
		Nodes: []domain.Node{
			{
				ID:         "unknown-1",
				Type:       "aws_unknown_service",
				Properties: map[domain.PropertyKey]interface{}{},
			},
		},
	}

	result := engine.Validate(diagramData)

	assert.False(t, result.Valid)
	assert.Len(t, result.Errors, 1)
	assert.Equal(t, domain.ErrorTypeInvalidResourceType, result.Errors[0].Type)
	assert.Equal(t, "unknown-1", result.Errors[0].NodeID)
}

func TestValidationEngine_Validate_MissingRequiredProperties(t *testing.T) {
	ruleProvider := static.NewStaticProvider()
	engine := validator.NewValidationEngine(ruleProvider)

	diagramData := &domain.DiagramData{
		Nodes: []domain.Node{
			{
				ID:   "vpc-1",
				Type: "aws_vpc",
				Properties: map[domain.PropertyKey]interface{}{
					"cidr_block": "", // Empty required property
				},
			},
			{
				ID:         "ec2-1",
				Type:       "aws_ec2_instance",
				Properties: map[domain.PropertyKey]interface{}{
					// Missing "ami" and "instance_type"
				},
			},
		},
	}

	result := engine.Validate(diagramData)

	assert.False(t, result.Valid)
	assert.GreaterOrEqual(t, len(result.Errors), 3)

	var foundVPCErr, foundAMIError, foundTypeError bool
	for _, err := range result.Errors {
		if err.NodeID == "vpc-1" && err.Type == domain.ErrorTypeMissingRequiredProperty {
			foundVPCErr = true
		}
		if err.NodeID == "ec2-1" && err.Type == domain.ErrorTypeMissingRequiredProperty {
			if err.Message == "Required property ami is missing" {
				foundAMIError = true
			}
			if err.Message == "Required property instance_type is missing" {
				foundTypeError = true
			}
		}
	}

	assert.True(t, foundVPCErr)
	assert.True(t, foundAMIError)
	assert.True(t, foundTypeError)
}

func TestValidationEngine_Validate_BasicTopologyErrors(t *testing.T) {
	ruleProvider := static.NewStaticProvider()
	engine := validator.NewValidationEngine(ruleProvider)

	diagramData := &domain.DiagramData{
		Nodes: []domain.Node{
			{
				ID:   "vpc-1",
				Type: "aws_vpc",
				Properties: map[domain.PropertyKey]interface{}{
					"cidr_block": "10.0.0.0/16",
				},
			},
			{
				ID:   "subnet-1",
				Type: "aws_subnet",
				Properties: map[domain.PropertyKey]interface{}{
					"cidr_block": "10.0.1.0/24",
				},
			},
		},
		Edges: []domain.Edge{
			{SourceID: "subnet-1", TargetID: "subnet-1"}, // Self-loop
			{SourceID: "subnet-1", TargetID: "vpc-1"},
			{SourceID: "subnet-1", TargetID: "vpc-1"},    // Duplicate edge
		},
	}

	result := engine.Validate(diagramData)

	assert.False(t, result.Valid)
	
	var foundSelfLoop, foundDuplicate bool
	for _, err := range result.Errors {
		if err.Type == domain.ErrorTypeInvalidConnection {
			if err.Message == "Invalid connection: Node 'subnet-1' cannot connect to itself" {
				foundSelfLoop = true
			}
			if err.Message == "Duplicate connection from 'subnet-1' to 'vpc-1'" {
				foundDuplicate = true
			}
		}
	}

	assert.True(t, foundSelfLoop)
	assert.True(t, foundDuplicate)
}

func TestValidationEngine_Validate_CircularDependencies(t *testing.T) {
	ruleProvider := static.NewStaticProvider()
	engine := validator.NewValidationEngine(ruleProvider)

	// Cycle: subnet-1 -> subnet-2 -> subnet-3 -> subnet-1
	diagramData := &domain.DiagramData{
		Nodes: []domain.Node{
			{ID: "subnet-1", Type: "aws_subnet", Properties: map[domain.PropertyKey]interface{}{"cidr_block": "10.0.1.0/24"}},
			{ID: "subnet-2", Type: "aws_subnet", Properties: map[domain.PropertyKey]interface{}{"cidr_block": "10.0.2.0/24"}},
			{ID: "subnet-3", Type: "aws_subnet", Properties: map[domain.PropertyKey]interface{}{"cidr_block": "10.0.3.0/24"}},
		},
		Edges: []domain.Edge{
			{SourceID: "subnet-1", TargetID: "subnet-2"},
			{SourceID: "subnet-2", TargetID: "subnet-3"},
			{SourceID: "subnet-3", TargetID: "subnet-1"},
		},
	}

	result := engine.Validate(diagramData)

	assert.False(t, result.Valid)
	
	var foundCycle bool
	for _, err := range result.Errors {
		if err.Type == domain.ErrorTypeCircularDependency {
			foundCycle = true
			break
		}
	}

	assert.True(t, foundCycle)
}

func TestValidationEngine_Validate_MaxOutboundConnections(t *testing.T) {
	ruleProvider := static.NewStaticProvider()
	engine := validator.NewValidationEngine(ruleProvider)

	// Subnet has MaxOutbound = 1 (to VPC)
	diagramData := &domain.DiagramData{
		Nodes: []domain.Node{
			{ID: "vpc-1", Type: "aws_vpc", Properties: map[domain.PropertyKey]interface{}{"cidr_block": "10.0.0.0/16"}},
			{ID: "vpc-2", Type: "aws_vpc", Properties: map[domain.PropertyKey]interface{}{"cidr_block": "10.1.0.0/16"}},
			{ID: "subnet-1", Type: "aws_subnet", Properties: map[domain.PropertyKey]interface{}{"cidr_block": "10.0.1.0/24"}},
		},
		Edges: []domain.Edge{
			{SourceID: "subnet-1", TargetID: "vpc-1"},
			{SourceID: "subnet-1", TargetID: "vpc-2"}, // Exceeds MaxOutbound = 1
		},
	}

	result := engine.Validate(diagramData)

	assert.False(t, result.Valid)
	
	var foundMaxOutboundErr bool
	for _, err := range result.Errors {
		if err.Type == domain.ErrorTypeTooManyOutboundConnections && err.NodeID == "subnet-1" {
			foundMaxOutboundErr = true
			break
		}
	}

	assert.True(t, foundMaxOutboundErr)
}

func TestValidationEngine_Validate_MissingRequiredOutboundConnection(t *testing.T) {
	ruleProvider := static.NewStaticProvider()
	engine := validator.NewValidationEngine(ruleProvider)

	// Subnet requires outbound connection to VPC
	diagramData := &domain.DiagramData{
		Nodes: []domain.Node{
			{ID: "subnet-1", Type: "aws_subnet", Properties: map[domain.PropertyKey]interface{}{"cidr_block": "10.0.1.0/24"}},
		},
		Edges: []domain.Edge{}, // No connections
	}

	result := engine.Validate(diagramData)

	assert.False(t, result.Valid)

	var foundMissingOutboundErr bool
	for _, err := range result.Errors {
		if err.Type == domain.ErrorTypeMissingConnection && err.NodeID == "subnet-1" {
			foundMissingOutboundErr = true
			break
		}
	}

	assert.True(t, foundMissingOutboundErr)
}
