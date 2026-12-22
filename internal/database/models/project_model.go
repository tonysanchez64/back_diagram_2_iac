package models

import (
	"gorm.io/gorm"
)

// ProjectModel is the GORM persistence entity for Projects.
type ProjectModel struct {
	gorm.Model
	UserID      string         `gorm:"type:varchar(255);not null;index"`
	Name        string         `gorm:"type:varchar(255);not null"`
	Description string         `gorm:"type:varchar(2000)"`
	Diagrams    []DiagramModel `gorm:"foreignKey:ProjectID;constraint:OnDelete:CASCADE;"`
}

// TableName specifies the table name for ProjectModel.
func (ProjectModel) TableName() string {
	return "projects"
}

// BeforeDelete is a GORM hook that propagates soft deletion to associated diagrams.
func (p *ProjectModel) BeforeDelete(tx *gorm.DB) (err error) {
	if err := tx.Model(&DiagramModel{}).Where("project_id = ?", p.ID).Delete(&DiagramModel{}).Error; err != nil {
		return err
	}
	return nil
}
