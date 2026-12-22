package static

import (
	"github.com/tonysanchez64/diagram2iac/internal/domain"

)

type StaticProvider struct {
	rules map[domain.ResourceType]domain.RuleDefinition
}

func NewStaticProvider() *StaticProvider {
	return &StaticProvider{
		rules: registry,
	}
}

func (p *StaticProvider) GetRule(resourceType domain.ResourceType) (domain.RuleDefinition, bool) {
	r, ok := p.rules[resourceType]
	return r, ok
}
