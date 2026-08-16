package static

import (
	"github.com/tonysanchez64/diagram2iac/internal/domain"
)

var registry = map[domain.ResourceType]domain.RuleDefinition{
	domain.ResourceTypeAWSVPC: {
		ConnectionRules: domain.ConnectionRules{
			RequiredInbound:  nil,
			RequiredOutbound: nil,
			AllowedOutbound:  nil,
			MaxOutbound:      0,
		},
		Properties: map[domain.PropertyKey]domain.PropertyRule{
			domain.PropKeyCIDRBlock: {Required: true},
		},
	},
	domain.ResourceTypeAWSSubnet: {
		ConnectionRules: domain.ConnectionRules{
			RequiredInbound:  nil,
			RequiredOutbound: []domain.ResourceType{domain.ResourceTypeAWSVPC},
			AllowedOutbound:  []domain.ResourceType{domain.ResourceTypeAWSVPC},
			MaxOutbound:      1,
		},
		Properties: map[domain.PropertyKey]domain.PropertyRule{
			domain.PropKeyCIDRBlock: {Required: true},
		},
	},
	domain.ResourceTypeAWSSecurityGroup: {
		ConnectionRules: domain.ConnectionRules{
			RequiredInbound:  nil,
			RequiredOutbound: []domain.ResourceType{domain.ResourceTypeAWSVPC},
			AllowedOutbound:  []domain.ResourceType{domain.ResourceTypeAWSVPC, domain.ResourceTypeAWSSecurityGroup},
			MaxOutbound:      1,
		},
		Properties: map[domain.PropertyKey]domain.PropertyRule{},
	},
	domain.ResourceTypeAWSEC2Instance: {
		ConnectionRules: domain.ConnectionRules{
			RequiredInbound:  nil,
			RequiredOutbound: []domain.ResourceType{domain.ResourceTypeAWSSubnet},
			AllowedOutbound:  []domain.ResourceType{domain.ResourceTypeAWSSubnet, domain.ResourceTypeAWSSecurityGroup},
			MaxOutbound:      -1,
		},
		Properties: map[domain.PropertyKey]domain.PropertyRule{
			domain.PropKeyAMI:          {Required: true},
			domain.PropKeyInstanceType: {Required: true},
		},
	},
}