package domain

import (
	"time"
)

type Project struct {
	ID          uint
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
	Name        string
	Description string
	Diagrams    []Diagram
}

func NewProject(name, description string) *Project {
	return &Project{
		Name:        name,
		Description: description,
	}
}
