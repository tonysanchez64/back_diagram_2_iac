package aws

// PropertyRule defines validation constraints for a specific resource property.
type PropertyRule struct {
	Required bool
}

// ResourceRule defines the outbound dependency rules and property constraints for a resource.
type ResourceRule struct {
	AllowedOutbound  []string
	RequiredOutbound []string
	Properties       map[string]PropertyRule
}

// Registry holds the static rule dictionary for AWS infrastructure validation.
var Registry = map[string]ResourceRule{
	"aws_vpc": {
		AllowedOutbound:  nil,
		RequiredOutbound: nil,
		Properties: map[string]PropertyRule{
			"cidr_block": {Required: true},
		},
	},
	"aws_subnet": {
		AllowedOutbound:  []string{"aws_vpc"},
		RequiredOutbound: []string{"aws_vpc"},
		Properties: map[string]PropertyRule{
			"cidr_block": {Required: true},
		},
	},
	"aws_security_group": {
		AllowedOutbound:  []string{"aws_vpc", "aws_security_group"},
		RequiredOutbound: []string{"aws_vpc"},
		Properties:       map[string]PropertyRule{},
	},
	"aws_ec2_instance": {
		AllowedOutbound:  []string{"aws_subnet", "aws_security_group"},
		RequiredOutbound: []string{"aws_subnet"},
		Properties: map[string]PropertyRule{
			"ami":           {Required: true},
			"instance_type": {Required: true},
		},
	},
}
