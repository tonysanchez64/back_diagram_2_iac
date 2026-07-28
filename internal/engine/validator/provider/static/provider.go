package static

import "github.com/tonysanchez64/diagram2iac/internal/domain"

type StaticProvider struct {
}

func NewStaticProvider() *StaticProvider {
	return &StaticProvider{}
}

func (p *StaticProvider) GetRule(resourceType string) (*domain.RuleDefinition, bool) {
	return nil, false
}
