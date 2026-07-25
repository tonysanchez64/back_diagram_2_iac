package dto

import (
	"github.com/tonysanchez64/diagram2iac/internal/domain"
)

type CreateProjectRequest struct {
	Name        string `json:"name" binding:"required,min=3,max=50"`
	Description string `json:"description" binding:"required,min=3,max=400"`
}

type UpdateProjectMetadataRequest struct {
	Name        *string `json:"name" binding:"omitempty,min=3,max=50"`
	Description *string `json:"description" binding:"omitempty,min=3,max=400"`
}

type ProjectResponse struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func ToProjectResponse(p *domain.Project) ProjectResponse {
	return ProjectResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
	}
}

func ToProjectResponseList(projects []*domain.Project) []ProjectResponse {
	var list []ProjectResponse
	for _, p := range projects {
		list = append(list, ToProjectResponse(p))
	}
	return list
}

func (req *CreateProjectRequest) ToModel() *domain.Project {
	return &domain.Project{
		Name:        req.Name,
		Description: req.Description,
	}
}
