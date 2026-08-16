package static

import (
	"github.com/tonysanchez64/diagram2iac/internal/domain" 
)

var registry = map[domain.ResourceType]domain.RuleDefinition{
	"aws_vpc": {
		ConnectionRules: domain.ConnectionRules{
			RequiredInbound:  nil,
			RequiredOutbound: nil,
			AllowedOutbound:  nil,
			MaxOutbound:      0,
		},
		Properties: map[domain.PropertyKey]domain.PropertyRule{
			"cidr_block": {Required: true},
		},
	},
	"aws_subnet": {
		ConnectionRules: domain.ConnectionRules{
			RequiredInbound:  nil,
			RequiredOutbound: []domain.ResourceType{"aws_vpc"},
			AllowedOutbound:  []domain.ResourceType{"aws_vpc"},
			MaxOutbound:      1,
		},
		Properties: map[domain.PropertyKey]domain.PropertyRule{
			"cidr_block": {Required: true},
		},
	},
	"aws_security_group": {
		ConnectionRules: domain.ConnectionRules{
			RequiredInbound:  nil,
			RequiredOutbound: []domain.ResourceType{"aws_vpc"},
			AllowedOutbound:  []domain.ResourceType{"aws_vpc", "aws_security_group"},
			MaxOutbound:      1,
		},
		Properties: map[domain.PropertyKey]domain.PropertyRule{},
	},
	"aws_ec2_instance": {
		ConnectionRules: domain.ConnectionRules{
			RequiredInbound:  nil,
			RequiredOutbound: []domain.ResourceType{"aws_subnet"},
			AllowedOutbound:  []domain.ResourceType{"aws_subnet", "aws_security_group"},
			MaxOutbound:      -1,
		},
		Properties: map[domain.PropertyKey]domain.PropertyRule{
			"ami":           {Required: true},
			"instance_type": {Required: true},
		},
	},
}