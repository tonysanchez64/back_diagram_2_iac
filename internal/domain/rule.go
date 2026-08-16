package domain

type ResourceType string
type PropertyKey string


type RuleDefinition struct {
	Properties map[PropertyKey]PropertyRule
	ConnectionRules ConnectionRules
}

type PropertyRule struct {
	Required bool
}

type ConnectionRules struct {
	RequiredInbound  []ResourceType
	RequiredOutbound []ResourceType
	AllowedOutbound  []ResourceType
	MaxOutbound      int
}
