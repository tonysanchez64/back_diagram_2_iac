package domain

import (
	"fmt"
	"reflect"
	"time"
)

type Diagram struct {
	ID        uint
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
	Name      string
	Status    DiagramStatus
	ProjectID uint
	TargetID  *uint
	Data      DiagramData
}

type DiagramData struct {
	Nodes []Node
	Edges []Edge
}

type Node struct {
	ID         string
	Type       ResourceType
	Position   Position
	Properties map[PropertyKey]interface{}
}

type Edge struct {
	SourceID string
	TargetID string
}

type Position struct {
	X float64
	Y float64
}

func NewDiagram(name string, status DiagramStatus, data DiagramData) *Diagram {
	return &Diagram{
		Name:   name,
		Status: status,
		Data:   data,
	}
}

// ValidateIntegrity verifies visual graph integrity (edges must point to existing nodes).
func (dd *DiagramData) ValidateIntegrity() error {
	nodeIDs := make(map[string]bool, len(dd.Nodes))
	for _, n := range dd.Nodes {
		nodeIDs[n.ID] = true
	}

	for _, e := range dd.Edges {
		if !nodeIDs[e.SourceID] {
			return fmt.Errorf("%w: invalid edge source_id '%s' does not exist in nodes", ErrInvalidData, e.SourceID)
		}
		if !nodeIDs[e.TargetID] {
			return fmt.Errorf("%w: invalid edge target_id '%s' does not exist in nodes", ErrInvalidData, e.TargetID)
		}
	}
	return nil
}

// UpdateMetadata updates diagram metadata while preserving domain invariants and state locks.
func (d *Diagram) UpdateMetadata(name *string, targetID *uint) error {
	if !d.CanEdit() {
		return fmt.Errorf("%w: cannot edit diagram in status %s", ErrInvalidStatusTransition, d.Status)
	}
	if name != nil {
		if *name == "" {
			return fmt.Errorf("%w: diagram name cannot be empty", ErrInvalidData)
		}
		d.Name = *name
	}
	if targetID != nil {
		d.TargetID = targetID
	}
	return nil
}

// AssignTarget assigns or unassigns a target from the diagram.
func (d *Diagram) AssignTarget(targetID *uint) error {
	if !d.CanEdit() {
		return fmt.Errorf("%w: cannot edit diagram in status %s", ErrInvalidStatusTransition, d.Status)
	}
	d.TargetID = targetID
	return nil
}

// UpdateData updates the graph payload and invalidates validation only when
// deployable content changes. Node positions are presentation metadata.
func (d *Diagram) UpdateData(data *DiagramData) error {
	if !d.CanEdit() {
		return fmt.Errorf("%w: cannot edit diagram in status %s", ErrInvalidStatusTransition, d.Status)
	}
	if err := data.ValidateIntegrity(); err != nil {
		return err
	}
	if !sameDeployableContent(d.Data, *data) {
		if err := d.TransitionTo(DiagramStatusDraft); err != nil {
			return err
		}
	}
	d.Data = *data
	return nil
}

func sameDeployableContent(current, next DiagramData) bool {
	if len(current.Nodes) != len(next.Nodes) || len(current.Edges) != len(next.Edges) {
		return false
	}

	currentNodes, ok := nodesByID(current.Nodes)
	if !ok {
		return false
	}
	nextNodes, ok := nodesByID(next.Nodes)
	if !ok {
		return false
	}
	for id, currentNode := range currentNodes {
		nextNode, exists := nextNodes[id]
		if !exists ||
			currentNode.Type != nextNode.Type ||
			!sameProperties(currentNode.Properties, nextNode.Properties) {
			return false
		}
	}

	return reflect.DeepEqual(edgeCounts(current.Edges), edgeCounts(next.Edges))
}

func nodesByID(nodes []Node) (map[string]Node, bool) {
	result := make(map[string]Node, len(nodes))
	for _, node := range nodes {
		if _, exists := result[node.ID]; exists {
			return nil, false
		}
		result[node.ID] = node
	}
	return result, true
}

func sameProperties(
	current map[PropertyKey]interface{},
	next map[PropertyKey]interface{},
) bool {
	if len(current) != len(next) {
		return false
	}
	for key, currentValue := range current {
		nextValue, exists := next[key]
		if !exists || !reflect.DeepEqual(currentValue, nextValue) {
			return false
		}
	}
	return true
}

type edgeKey struct {
	sourceID string
	targetID string
}

func edgeCounts(edges []Edge) map[edgeKey]int {
	counts := make(map[edgeKey]int, len(edges))
	for _, edge := range edges {
		counts[edgeKey{sourceID: edge.SourceID, targetID: edge.TargetID}]++
	}
	return counts
}
