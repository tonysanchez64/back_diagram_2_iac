package domain

import (
	"time"
)

type Diagram struct {
	ID        uint
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
	Name      string
	Status    Status
	ProjectID uint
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

func NewDiagram(name string, status Status, data DiagramData) *Diagram {
	return &Diagram{
		Name:   name,
		Status: status,
		Data:   data,
	}
}