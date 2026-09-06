package cfn

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
)

func TestTranslateDiagram_Empty(t *testing.T) {
	diagram := &domain.Diagram{
		ID:        1,
		ProjectID: 10,
		Data: domain.DiagramData{
			Nodes: []domain.Node{},
			Edges: []domain.Edge{},
		},
	}

	jsonTmpl, err := translateDiagram(diagram)
	require.NoError(t, err)
	assert.NotEmpty(t, jsonTmpl)

	var parsed map[string]interface{}
	err = json.Unmarshal([]byte(jsonTmpl), &parsed)
	require.NoError(t, err)
	assert.Contains(t, parsed, "AWSTemplateFormatVersion")
}

func TestTranslateDiagram_VPC(t *testing.T) {
	diagram := &domain.Diagram{
		ID:        1,
		ProjectID: 1,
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
		},
	}

	jsonTmpl, err := translateDiagram(diagram)
	require.NoError(t, err)

	var parsed struct {
		Resources map[string]struct {
			Type       string `json:"Type"`
			Properties struct {
				CidrBlock          string `json:"CidrBlock"`
				EnableDnsSupport   bool   `json:"EnableDnsSupport"`
				EnableDnsHostnames bool   `json:"EnableDnsHostnames"`
			} `json:"Properties"`
		} `json:"Resources"`
	}
	err = json.Unmarshal([]byte(jsonTmpl), &parsed)
	require.NoError(t, err)

	res, ok := parsed.Resources["Resvpc1"]
	require.True(t, ok, "expected Resvpc1 in resources")
	assert.Equal(t, "AWS::EC2::VPC", res.Type)
	assert.Equal(t, "10.0.0.0/16", res.Properties.CidrBlock)
	assert.True(t, res.Properties.EnableDnsSupport)
	assert.True(t, res.Properties.EnableDnsHostnames)
}

func TestTranslateDiagram_Subnet_Success(t *testing.T) {
	diagram := &domain.Diagram{
		ID:        1,
		ProjectID: 1,
		Data: domain.DiagramData{
			Nodes: []domain.Node{
				{
					ID:   "vpc-1",
					Type: domain.ResourceTypeAWSVPC,
					Properties: map[domain.PropertyKey]interface{}{
						domain.PropKeyCIDRBlock: "10.0.0.0/16",
					},
				},
				{
					ID:   "subnet-1",
					Type: domain.ResourceTypeAWSSubnet,
					Properties: map[domain.PropertyKey]interface{}{
						domain.PropKeyCIDRBlock: "10.0.1.0/24",
					},
				},
			},
			Edges: []domain.Edge{
				{
					SourceID: "subnet-1",
					TargetID: "vpc-1",
				},
			},
		},
	}

	jsonTmpl, err := translateDiagram(diagram)
	require.NoError(t, err)

	var parsed struct {
		Resources map[string]struct {
			Type       string `json:"Type"`
			Properties struct {
				CidrBlock string      `json:"CidrBlock"`
				VpcId     interface{} `json:"VpcId"`
			} `json:"Properties"`
		} `json:"Resources"`
	}
	err = json.Unmarshal([]byte(jsonTmpl), &parsed)
	require.NoError(t, err)

	subnetRes, ok := parsed.Resources["Ressubnet1"]
	require.True(t, ok)
	assert.Equal(t, "AWS::EC2::Subnet", subnetRes.Type)
	assert.Equal(t, "10.0.1.0/24", subnetRes.Properties.CidrBlock)

	// In CloudFormation JSON, a Ref is serialized as {"Ref": "Resvpc1"}
	refMap, isMap := subnetRes.Properties.VpcId.(map[string]interface{})
	require.True(t, isMap)
	assert.Equal(t, "Resvpc1", refMap["Ref"])
}

func TestTranslateDiagram_Subnet_MissingVPC_Error(t *testing.T) {
	diagram := &domain.Diagram{
		ID:        1,
		ProjectID: 1,
		Data: domain.DiagramData{
			Nodes: []domain.Node{
				{
					ID:   "subnet-1",
					Type: domain.ResourceTypeAWSSubnet,
					Properties: map[domain.PropertyKey]interface{}{
						domain.PropKeyCIDRBlock: "10.0.1.0/24",
					},
				},
			},
			Edges: []domain.Edge{},
		},
	}

	_, err := translateDiagram(diagram)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "subnet subnet-1 must be connected to a VPC")
}

func TestTranslateDiagram_SecurityGroup_Success(t *testing.T) {
	diagram := &domain.Diagram{
		ID:        1,
		ProjectID: 1,
		Data: domain.DiagramData{
			Nodes: []domain.Node{
				{
					ID:   "vpc-1",
					Type: domain.ResourceTypeAWSVPC,
					Properties: map[domain.PropertyKey]interface{}{
						domain.PropKeyCIDRBlock: "10.0.0.0/16",
					},
				},
				{
					ID:   "sg-1",
					Type: domain.ResourceTypeAWSSecurityGroup,
				},
			},
			Edges: []domain.Edge{
				{
					SourceID: "sg-1",
					TargetID: "vpc-1",
				},
			},
		},
	}

	jsonTmpl, err := translateDiagram(diagram)
	require.NoError(t, err)

	var parsed struct {
		Resources map[string]struct {
			Type       string `json:"Type"`
			Properties struct {
				GroupDescription string      `json:"GroupDescription"`
				VpcId            interface{} `json:"VpcId"`
			} `json:"Properties"`
		} `json:"Resources"`
	}
	err = json.Unmarshal([]byte(jsonTmpl), &parsed)
	require.NoError(t, err)

	sgRes, ok := parsed.Resources["Ressg1"]
	require.True(t, ok)
	assert.Equal(t, "AWS::EC2::SecurityGroup", sgRes.Type)
	assert.Equal(t, "Managed by Diagram2IaC", sgRes.Properties.GroupDescription)

	refMap, isMap := sgRes.Properties.VpcId.(map[string]interface{})
	require.True(t, isMap)
	assert.Equal(t, "Resvpc1", refMap["Ref"])
}

func TestTranslateDiagram_SecurityGroup_MissingVPC_Error(t *testing.T) {
	diagram := &domain.Diagram{
		ID:        1,
		ProjectID: 1,
		Data: domain.DiagramData{
			Nodes: []domain.Node{
				{
					ID:   "sg-1",
					Type: domain.ResourceTypeAWSSecurityGroup,
				},
			},
			Edges: []domain.Edge{},
		},
	}

	_, err := translateDiagram(diagram)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "security group sg-1 must be connected to a VPC")
}

func TestTranslateDiagram_EC2Instance_Success_WithMultipleSGs(t *testing.T) {
	diagram := &domain.Diagram{
		ID:        1,
		ProjectID: 1,
		Data: domain.DiagramData{
			Nodes: []domain.Node{
				{ID: "vpc-1", Type: domain.ResourceTypeAWSVPC, Properties: map[domain.PropertyKey]interface{}{domain.PropKeyCIDRBlock: "10.0.0.0/16"}},
				{ID: "subnet-1", Type: domain.ResourceTypeAWSSubnet, Properties: map[domain.PropertyKey]interface{}{domain.PropKeyCIDRBlock: "10.0.1.0/24"}},
				{ID: "sg-1", Type: domain.ResourceTypeAWSSecurityGroup},
				{ID: "sg-2", Type: domain.ResourceTypeAWSSecurityGroup},
				{
					ID:   "ec2-1",
					Type: domain.ResourceTypeAWSEC2Instance,
					Properties: map[domain.PropertyKey]interface{}{
						domain.PropKeyAMI:          "ami-0c55b159cbfafe1f0",
						domain.PropKeyInstanceType: "t3.micro",
					},
				},
			},
			Edges: []domain.Edge{
				{SourceID: "subnet-1", TargetID: "vpc-1"},
				{SourceID: "sg-1", TargetID: "vpc-1"},
				{SourceID: "sg-2", TargetID: "vpc-1"},
				{SourceID: "ec2-1", TargetID: "subnet-1"},
				{SourceID: "ec2-1", TargetID: "sg-1"},
				{SourceID: "ec2-1", TargetID: "sg-2"},
			},
		},
	}

	jsonTmpl, err := translateDiagram(diagram)
	require.NoError(t, err)

	var parsed struct {
		Resources map[string]struct {
			Type       string `json:"Type"`
			Properties struct {
				ImageId          string        `json:"ImageId"`
				InstanceType     string        `json:"InstanceType"`
				SubnetId         interface{}   `json:"SubnetId"`
				SecurityGroupIds []interface{} `json:"SecurityGroupIds"`
			} `json:"Properties"`
		} `json:"Resources"`
	}
	err = json.Unmarshal([]byte(jsonTmpl), &parsed)
	require.NoError(t, err)

	ec2Res, ok := parsed.Resources["Resec21"]
	require.True(t, ok)
	assert.Equal(t, "AWS::EC2::Instance", ec2Res.Type)
	assert.Equal(t, "ami-0c55b159cbfafe1f0", ec2Res.Properties.ImageId)
	assert.Equal(t, "t3.micro", ec2Res.Properties.InstanceType)

	subnetRef := ec2Res.Properties.SubnetId.(map[string]interface{})
	assert.Equal(t, "Ressubnet1", subnetRef["Ref"])

	require.Len(t, ec2Res.Properties.SecurityGroupIds, 2)
}

func TestTranslateDiagram_EC2Instance_MissingSubnet_Error(t *testing.T) {
	diagram := &domain.Diagram{
		ID:        1,
		ProjectID: 1,
		Data: domain.DiagramData{
			Nodes: []domain.Node{
				{
					ID:   "ec2-1",
					Type: domain.ResourceTypeAWSEC2Instance,
					Properties: map[domain.PropertyKey]interface{}{
						domain.PropKeyAMI:          "ami-12345",
						domain.PropKeyInstanceType: "t3.micro",
					},
				},
			},
			Edges: []domain.Edge{},
		},
	}

	_, err := translateDiagram(diagram)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "ec2 instance ec2-1 must be connected to a Subnet")
}
