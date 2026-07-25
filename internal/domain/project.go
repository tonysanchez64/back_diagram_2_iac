package domain

import (
	"gorm.io/gorm"
)

type Project struct {
	gorm.Model
	Name        string    `gorm:"type:varchar(255);not null"`
	Description string    `gorm:"type:varchar(2000)"`
	Diagrams    []Diagram `gorm:"constraint:OnDelete:CASCADE;"`
}

func NewProject(name, description string) *Project {
	return &Project{
		Name:        name,
		Description: description,
	}
}

// BeforeDelete is a GORM hook that propagates soft deletion to associated diagrams.
func (p *Project) BeforeDelete(tx *gorm.DB) (err error) {
	if err := tx.Model(&Diagram{}).Where("project_id = ?", p.ID).Delete(&Diagram{}).Error; err != nil {
		return err
	}
	return nil
}

