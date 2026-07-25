package validator

import (
	"log/slog"

	"github.com/tonysanchez64/diagram2iac/internal/domain"
)

type StaticValidator struct {}

func NewStaticValidator(log *slog.Logger) *StaticValidator {
    return &StaticValidator{}
}

func (v *StaticValidator) Validate(data *domain.DiagramData) domain.ValidationResult {
    var errors []domain.ValidationError
	
	for _, node := range data.Nodes {
		errors = append(errors, validateRequiredProperties(&node)...)
	}
	errors = append(errors, validateOutboundDependencies(data.Edges, data.Nodes)...)
	errors = append(errors, validateCircularDependencies(data.Edges)...)
	errors = append(errors, validateOrphanNodes(data.Nodes, data.Edges)...)
	
	return domain.ValidationResult{
        Valid: len(errors) == 0,
        Errors:  errors,
    }
}

func validateOutboundDependencies(edges []domain.Edge, nodes []domain.Node) []domain.ValidationError {
	var errors []domain.ValidationError
	return errors
}

func validateRequiredProperties(node *domain.Node) []domain.ValidationError {
	var errors []domain.ValidationError
	return errors
}

func validateCircularDependencies(edges []domain.Edge) []domain.ValidationError {
    var errors []domain.ValidationError
    // Logic to detect cycles in the graph (ej. using DFS - Búsqueda en Profundidad)
    return errors
}

func validateOrphanNodes(nodes []domain.Node, edges []domain.Edge) []domain.ValidationError {
    var errors []domain.ValidationError
    // Logic to ensure dependent resources are not loose in the canvas
    return errors
}