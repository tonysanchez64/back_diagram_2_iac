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
	RequiredOutbound []ResourceType
	AllowedOutbound  []ResourceType
	DeniedOutbound   []ResourceType
	MaxInbound       int
	MinInbound       int
	MaxOutbound      int
	MinOutbound      int
}
