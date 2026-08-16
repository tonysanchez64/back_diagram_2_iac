package domain

import (
	"gorm.io/gorm"
)

type Status string

const (
	StatusError 	Status = "error"
	StatusPending 	Status = "pending"
	StatusValidated Status = "validated"
	StatusValidationFailed Status = "validation_failed"
	StatusCreated 	Status = "created"
)

type Diagram struct {
	gorm.Model
	Name 	  string `gorm:"type:varchar(255);not null"`
	Status	  Status `gorm:"type:varchar(255);not null"`
	ProjectID uint
	Data DiagramData `gorm:"type:jsonb;serializer:json"`
}

type DiagramData struct {
    Nodes []Node `json:"nodes"`
    Edges []Edge `json:"edges"`
}

type Node struct {
    ID         string                      `json:"id"`
    Type       ResourceType                `json:"type"`
    Position   Position                    `json:"position"`
	Properties map[PropertyKey]interface{} `json:"properties"`
}

type Edge struct {
	SourceID  string `json:"source_id"`
    TargetID  string `json:"target_id"`
}

type Position struct {
    X float64 `json:"x"`
    Y float64 `json:"y"`
}


func NewDiagram(name string, status Status, data DiagramData) *Diagram {
	return &Diagram{ 
		Name: 	name,
		Status: status,
		Data: data,
	}
}