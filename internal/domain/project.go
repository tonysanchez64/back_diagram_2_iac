package domain

import (
	"fmt"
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

// UpdateMetadata updates project metadata while enforcing domain invariants.
func (p *Project) UpdateMetadata(name *string, description *string) error {
	if name != nil {
		if *name == "" {
			return fmt.Errorf("%w: project name cannot be empty", ErrInvalidData)
		}
		p.Name = *name
	}
	if description != nil {
		p.Description = *description
	}
	return nil
}
