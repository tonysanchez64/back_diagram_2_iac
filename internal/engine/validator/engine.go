package validator

import (
	"github.com/tonysanchez64/diagram2iac/internal/domain"
)



type RuleProvider interface {
	GetRule(resourceType string) (*domain.RuleDefinition, bool)
}

type ValidationEngine struct {
	ruleProvider RuleProvider
}

func NewValidationEngine(ruleProvider RuleProvider) *ValidationEngine {
    return &ValidationEngine{
		ruleProvider: ruleProvider,
	}
}

func (v *ValidationEngine) Validate(data *domain.DiagramData) domain.ValidationResult {
    var errors []domain.ValidationError
	
	errors = append(errors, validateCircularDependencies(data.Edges)...)

	for _, node := range data.Nodes {
		rule, ok := v.ruleProvider.GetRule(node.Type)
		if !ok {
			errors = append(errors, domain.ValidationError{
				Message: "Invalid resource type: " + string(node.Type),
				Type: domain.ErrorTypeInvalidResourceType,
				NodeID: node.ID,
			})
		} else {
			errors = append(errors, validateRequiredProperties(&node, rule)...)
			errors = append(errors, validateConnections(data.Edges, &node, rule.ConnectionRules)...)
		}
		
	}
	
	return domain.ValidationResult{
        Valid: len(errors) == 0,
        Errors:  errors,
    }
}

func validateRequiredProperties(node *domain.Node, rule *domain.RuleDefinition) []domain.ValidationError {
	var errors []domain.ValidationError
	return errors
}

func validateConnections(edges []domain.Edge, node *domain.Node, rules domain.ConnectionRules) []domain.ValidationError {
	var errors []domain.ValidationError
	return errors
}

func validateCircularDependencies(edges []domain.Edge) []domain.ValidationError {
    var errors []domain.ValidationError
    // Logic to detect cycles in the graph (ej. using DFS - Búsqueda en Profundidad)
    return errors
}
