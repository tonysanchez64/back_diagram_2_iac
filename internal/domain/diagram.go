package domain

import (
	"fmt"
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

// UpdateData updates the graph payload, validates graph integrity, and transitions status to DRAFT.
func (d *Diagram) UpdateData(data *DiagramData) error {
	if !d.CanEdit() {
		return fmt.Errorf("%w: cannot edit diagram in status %s", ErrInvalidStatusTransition, d.Status)
	}
	if err := data.ValidateIntegrity(); err != nil {
		return err
	}
	if err := d.TransitionTo(DiagramStatusDraft); err != nil {
		return err
	}
	d.Data = *data
	return nil
}