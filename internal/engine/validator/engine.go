package validator

import (
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"fmt"
)



type RuleProvider interface {
	GetRule(resourceType domain.ResourceType) (domain.RuleDefinition, bool)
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
	
	basicErrors, validEdges := validateBasicTopology(data.Edges)
	errors = append(errors, basicErrors...)
	errors = append(errors, validateCircularDependencies(validEdges)...)

	allNodes := make(map[string]*domain.Node)
	inEdges := make(map[string][]domain.Edge)
	outEdges := make(map[string][]domain.Edge)

	for i := range data.Nodes {
		allNodes[data.Nodes[i].ID] = &data.Nodes[i]
	}

	for _, edge := range data.Edges {
		outEdges[edge.SourceID] = append(outEdges[edge.SourceID], edge)
		inEdges[edge.TargetID] = append(inEdges[edge.TargetID], edge)
	}

	for i := range data.Nodes {
		node := &data.Nodes[i]
		rule, ok := v.ruleProvider.GetRule(node.Type)
		if !ok {
			errors = append(errors, domain.ValidationError{
				Message: "Invalid resource type: " + string(node.Type),
				Type: domain.ErrorTypeInvalidResourceType,
				NodeID: node.ID,
			})
		} else {
			errors = append(errors, validateRequiredProperties(node, rule)...)
			errors = append(errors, validateConnections(inEdges[node.ID], outEdges[node.ID], allNodes, node, rule.ConnectionRules)...)
		}
	}
	
	return domain.ValidationResult{
        Valid: len(errors) == 0,
        Errors:  errors,
    }
}

func validateBasicTopology(edges []domain.Edge) ([]domain.ValidationError, []domain.Edge) {
	var errors []domain.ValidationError
	var validEdges []domain.Edge
	seenEdges := make(map[string]bool)

	for _, edge := range edges {
		isSelfLoop := edge.SourceID == edge.TargetID
		if isSelfLoop {
			errors = append(errors, domain.ValidationError{
				Message: fmt.Sprintf("Invalid connection: Node '%s' cannot connect to itself", edge.SourceID),
				Type:    domain.ErrorTypeInvalidConnection,
				NodeID:  edge.SourceID,
			})
		}

		edgeKey := edge.SourceID + "->" + edge.TargetID
		isDuplicate := seenEdges[edgeKey]
		if isDuplicate {
			errors = append(errors, domain.ValidationError{
				Message: fmt.Sprintf("Duplicate connection from '%s' to '%s'", edge.SourceID, edge.TargetID),
				Type:    domain.ErrorTypeInvalidConnection,
				NodeID:  edge.SourceID,
			})
		} else {
			seenEdges[edgeKey] = true
		}

		if !isSelfLoop && !isDuplicate {
			validEdges = append(validEdges, edge)
		}
	}

	return errors, validEdges
}

func validateCircularDependencies(edges []domain.Edge) []domain.ValidationError {
	var errors []domain.ValidationError
	if len(edges) == 0 {
		return errors
	}

	// 1. Build Adjacency List and In-Degree Map
	adj := make(map[string][]string)
	inDegree := make(map[string]int)
	nodesSet := make(map[string]bool)

	for _, edge := range edges {
		adj[edge.SourceID] = append(adj[edge.SourceID], edge.TargetID)
		inDegree[edge.TargetID]++
		nodesSet[edge.SourceID] = true
		nodesSet[edge.TargetID] = true

		if _, exists := inDegree[edge.SourceID]; !exists {
			inDegree[edge.SourceID] = 0
		}
	}

	totalNodes := len(nodesSet)

	// 2. Initialize Queue with all nodes that have no incoming edges (in-degree == 0)
	var queue []string
	for nodeID, count := range inDegree {
		if count == 0 {
			queue = append(queue, nodeID)
		}
	}

	// 3. Process Queue iteratively (BFS)
	visitedCount := 0
	processedNodes := make(map[string]bool)

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		visitedCount++
		processedNodes[curr] = true

		for _, neighbor := range adj[curr] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}

	// 4. Cycle Detection: If visited nodes < total nodes, remaining nodes form a cycle
	if visitedCount < totalNodes {
		for nodeID := range nodesSet {
			if !processedNodes[nodeID] {
				errors = append(errors, domain.ValidationError{
					Message: fmt.Sprintf("Circular dependency detected involving node '%s'", nodeID),
					Type:    domain.ErrorTypeCircularDependency,
					NodeID:  nodeID,
				})
			}
		}
	}

	return errors
}

func validateRequiredProperties(node *domain.Node, rule domain.RuleDefinition) []domain.ValidationError {
	var errors []domain.ValidationError
	for key, property := range rule.Properties {
		if !property.Required {
			continue
		}
		val, exists := node.Properties[key]

		isEmptyString := false
		if strVal, isString := val.(string); isString && strVal == ""{
			isEmptyString = true
		}

		if !exists || val == nil || isEmptyString {
			errors = append(errors, domain.ValidationError{
				Message: fmt.Sprintf("Required property %s is missing", string(key)),
				Type: domain.ErrorTypeMissingRequiredProperty,
				NodeID: node.ID,
			})
		}
	}
	return errors
}

func validateConnections(
	inEdges []domain.Edge,
	outEdges []domain.Edge,
	allNodes map[string]*domain.Node,
	node *domain.Node,
	rules domain.ConnectionRules,
) []domain.ValidationError {

	var errors []domain.ValidationError

	errors = append(errors, validateOutboundConnections(outEdges, allNodes, node, rules)...)
	errors = append(errors, validateInboundConnections(inEdges, allNodes, node, rules)...)
	errors = append(errors, validateMaxOutboundConnections(len(outEdges), node, rules)...)

	return errors
}

func validateOutboundConnections(outEdges []domain.Edge, allNodes map[string]*domain.Node, node *domain.Node, rule domain.ConnectionRules) []domain.ValidationError {
	var errors []domain.ValidationError
	var currentOutboundTypes []domain.ResourceType
	for _, edge := range outEdges {
		targetNode, exists := allNodes[edge.TargetID]
		if !exists || targetNode == nil {
			errors = append(errors, domain.ValidationError{
				Message: "Invalid connection: Target node not found",
				Type: domain.ErrorTypeInvalidConnection,
				NodeID: edge.TargetID,
			})
			continue
		}
		
		// Validate that the connection type is allowed
		if !isResourceTypeInList(targetNode.Type, rule.RequiredOutbound) && !isResourceTypeInList(targetNode.Type, rule.AllowedOutbound) {
			errors = append(errors, domain.ValidationError{
				Message: "Invalid connection: Target node type not allowed",
				Type: domain.ErrorTypeInvalidConnection,
				NodeID: edge.TargetID,
			})
		}
		currentOutboundTypes = append(currentOutboundTypes, targetNode.Type)
	}
	
	// Validate required outbound connections
	var missingRequiredOut []domain.ResourceType
	for _, requiredOut := range rule.RequiredOutbound {
		if !isResourceTypeInList(requiredOut, currentOutboundTypes) {
			missingRequiredOut = append(missingRequiredOut, requiredOut)
		}
	}
	if len(missingRequiredOut) > 0 {
		errors = append(errors, domain.ValidationError{
			Message: fmt.Sprintf("Missing required outbound connection to %v", missingRequiredOut),
			Type:    domain.ErrorTypeMissingConnection,
			NodeID:  node.ID,
		})
	}

	return errors
}

func validateInboundConnections(inEdges []domain.Edge, allNodes map[string]*domain.Node, node *domain.Node, rule domain.ConnectionRules) []domain.ValidationError {
	var errors []domain.ValidationError
	var currentInboundTypes []domain.ResourceType
	for _, edge := range inEdges {
		sourceNode, exists := allNodes[edge.SourceID]
		if !exists || sourceNode == nil {
			errors = append(errors, domain.ValidationError{
				Message: "Invalid connection: Source node not found",
				Type: domain.ErrorTypeInvalidConnection,
				NodeID: edge.SourceID,
			})
			continue
		}
		currentInboundTypes = append(currentInboundTypes, sourceNode.Type)
	}

	// Validate required inbound connections
	var missingRequiredIn []domain.ResourceType
	for _, requiredIn := range rule.RequiredInbound {
		if !isResourceTypeInList(requiredIn, currentInboundTypes) {
			missingRequiredIn = append(missingRequiredIn, requiredIn)
		}
	}
	if len(missingRequiredIn) > 0 {
		errors = append(errors, domain.ValidationError{
			Message: fmt.Sprintf("Missing required inbound connection from %v", missingRequiredIn),
			Type:    domain.ErrorTypeMissingConnection,
			NodeID:  node.ID,
		})
	}

	return errors
}

func validateMaxOutboundConnections(numOutEdges int, node *domain.Node, rule domain.ConnectionRules) []domain.ValidationError {
	var errors []domain.ValidationError
	if numOutEdges > rule.MaxOutbound && rule.MaxOutbound != -1 {
		errors = append(errors, domain.ValidationError{
			Message: fmt.Sprintf("Invalid connection: Too many outbound connections. Max allowed: %d", rule.MaxOutbound),
			Type: domain.ErrorTypeTooManyOutboundConnections,
			NodeID: node.ID,
		})
	}
	return errors
}

// Helper function to check if a resource type is in a list
func isResourceTypeInList(resourceType domain.ResourceType, list []domain.ResourceType) bool {
	for _, r := range list {
		if r == resourceType {
			return true
		}
	}
	return false
}
