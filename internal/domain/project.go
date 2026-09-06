package domain

import (
	"fmt"
	"strings"
	"time"
)

type Project struct {
	ID          uint
	UserID      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
	Name        string
	Description string
	Diagrams    []Diagram
}

func NewProject(userID string, name, description string) (*Project, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, fmt.Errorf("%w: project must belong to a user", ErrInvalidData)
	}
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("%w: project name cannot be empty", ErrInvalidData)
	}
	return &Project{
		UserID:      userID,
		Name:        name,
		Description: description,
	}, nil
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
