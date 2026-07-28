package static

import (
	// Asegúrate de poner la ruta real a tu paquete domain
	"github.com/tonysanchez64/diagram2iac/internal/domain" 
)

// registry contiene el diccionario estático de reglas para la infraestructura de AWS.
var registry = map[string]domain.RuleDefinition{
	"aws_vpc": {
		ConnectionRules: domain.ConnectionRules{
			AllowedOutbound:  nil,
			RequiredOutbound: nil,
		},
		Properties: map[domain.PropertyKey]domain.PropertyRule{
			"cidr_block": {Required: true},
		},
	},
	"aws_subnet": {
		ConnectionRules: domain.ConnectionRules{
			AllowedOutbound:  []domain.ResourceType{"aws_vpc"},
			RequiredOutbound: []domain.ResourceType{"aws_vpc"},
		},
		Properties: map[domain.PropertyKey]domain.PropertyRule{
			"cidr_block": {Required: true},
		},
	},
	"aws_security_group": {
		ConnectionRules: domain.ConnectionRules{
			AllowedOutbound:  []domain.ResourceType{"aws_vpc", "aws_security_group"},
			RequiredOutbound: []domain.ResourceType{"aws_vpc"},
		},
		Properties: map[domain.PropertyKey]domain.PropertyRule{},
	},
	"aws_ec2_instance": {
		ConnectionRules: domain.ConnectionRules{
			AllowedOutbound:  []domain.ResourceType{"aws_subnet", "aws_security_group"},
			RequiredOutbound: []domain.ResourceType{"aws_subnet"},
		},
		Properties: map[domain.PropertyKey]domain.PropertyRule{
			"ami":           {Required: true},
			"instance_type": {Required: true},
		},
	},
}