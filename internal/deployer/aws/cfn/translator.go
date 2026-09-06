package cfn

import (
	"fmt"
	"strings"

	"github.com/awslabs/goformation/v7/cloudformation"
	"github.com/awslabs/goformation/v7/cloudformation/ec2"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
)

// translateDiagram becomes the diagram domain into template
func translateDiagram(diagram *domain.Diagram) (string, error) {
	template := cloudformation.NewTemplate()

	for _, node := range diagram.Data.Nodes {
		// CloudFormation requires that the Logical IDs be strictly alphanumeric
		logicalID := "Res" + strings.ReplaceAll(node.ID, "-", "")

		switch node.Type {
		case domain.ResourceTypeAWSVPC:
			template.Resources[logicalID] = &ec2.VPC{
				CidrBlock:          cloudformation.String(getStringProp(node, domain.PropKeyCIDRBlock)),
				EnableDnsSupport:   cloudformation.Bool(true),
				EnableDnsHostnames: cloudformation.Bool(true),
			}

		case domain.ResourceTypeAWSSubnet:
			vpcIDs := findOutboundTargets(node.ID, domain.ResourceTypeAWSVPC, diagram.Data)
			if len(vpcIDs) == 0 {
				return "", fmt.Errorf("subnet %s must be connected to a VPC", node.ID)
			}
			template.Resources[logicalID] = &ec2.Subnet{
				CidrBlock: cloudformation.String(getStringProp(node, domain.PropKeyCIDRBlock)),
				VpcId:     cloudformation.Ref(vpcIDs[0]),
			}

		case domain.ResourceTypeAWSSecurityGroup:
			vpcIDs := findOutboundTargets(node.ID, domain.ResourceTypeAWSVPC, diagram.Data)
			if len(vpcIDs) == 0 {
				return "", fmt.Errorf("security group %s must be connected to a VPC", node.ID)
			}
			template.Resources[logicalID] = &ec2.SecurityGroup{
				GroupDescription: "Managed by Diagram2IaC",
				VpcId:            cloudformation.String(cloudformation.Ref(vpcIDs[0])),
			}

		case domain.ResourceTypeAWSEC2Instance:
			subnetIDs := findOutboundTargets(node.ID, domain.ResourceTypeAWSSubnet, diagram.Data)
			if len(subnetIDs) == 0 {
				return "", fmt.Errorf("ec2 instance %s must be connected to a Subnet", node.ID)
			}

			instance := &ec2.Instance{
				ImageId:      cloudformation.String(getStringProp(node, domain.PropKeyAMI)),
				InstanceType: cloudformation.String(getStringProp(node, domain.PropKeyInstanceType)),
				SubnetId:     cloudformation.String(cloudformation.Ref(subnetIDs[0])),
			}

			// Support for multiple Security Groups (MaxOutbound: -1 in the registry)
			sgIDs := findOutboundTargets(node.ID, domain.ResourceTypeAWSSecurityGroup, diagram.Data)
			if len(sgIDs) > 0 {
				var refs []string
				for _, sgID := range sgIDs {
					refs = append(refs, cloudformation.Ref(sgID))
				}
				instance.SecurityGroupIds = refs
			}

			template.Resources[logicalID] = instance
		}
	}

	bytes, err := template.JSON()
	if err != nil {
		return "", fmt.Errorf("failed to generate cloudformation json: %w", err)
	}

	return string(bytes), nil
}

// getStringProp get the value of a property of type string
func getStringProp(node domain.Node, key domain.PropertyKey) string {
	if val, ok := node.Properties[key].(string); ok {
		return val
	}
	return ""
}

// findOutboundTargets looks for nodes of a specific type connected to the source node
func findOutboundTargets(sourceNodeID string, targetType domain.ResourceType, data domain.DiagramData) []string {
	var targetLogicalIDs []string

	for _, edge := range data.Edges {
		if edge.SourceID == sourceNodeID {
			// Check the type of the destination node
			for _, node := range data.Nodes {
				if node.ID == edge.TargetID && node.Type == targetType {
					logicalID := "Res" + strings.ReplaceAll(node.ID, "-", "")
					targetLogicalIDs = append(targetLogicalIDs, logicalID)
				}
			}
		}
	}

	return targetLogicalIDs
}