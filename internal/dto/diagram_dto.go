package dto

import (
	"github.com/tonysanchez64/diagram2iac/internal/domain"
)

type CreateDiagramRequest struct {
	Name     string `json:"name" binding:"required,min=3,max=50"`
	TargetID *uint  `json:"targetId"`
}

type UpdateDiagramMetadataRequest struct {
	Name     *string `json:"name" binding:"omitempty,min=3,max=50"`
	TargetID *uint   `json:"targetId"`
}

type DiagramResponse struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	ProjectID uint      `json:"projectId"`
	TargetID  *uint     `json:"targetId,omitempty"`
	Nodes     []NodeDTO `json:"nodes,omitempty"`
	Edges     []EdgeDTO `json:"edges,omitempty"`
}

func ToDiagramResponse(d *domain.Diagram) DiagramResponse {
	nodesDTO := make([]NodeDTO, 0, len(d.Data.Nodes))
    for _, n := range d.Data.Nodes {
        dtoProps := make(map[string]interface{}, len(n.Properties))
        for k, v := range n.Properties {
            dtoProps[string(k)] = v
        }
        nodesDTO = append(nodesDTO, NodeDTO{
            ID:   n.ID,
            Type: n.Type,
            Position: PositionDTO{
                X: n.Position.X,
                Y: n.Position.Y,
            },
            Properties: dtoProps,
        })
    }

    edgesDTO := make([]EdgeDTO, 0, len(d.Data.Edges))
    for _, e := range d.Data.Edges {
        edgesDTO = append(edgesDTO, EdgeDTO{
            SourceID: e.SourceID,
            TargetID: e.TargetID,
        })
    }

	return DiagramResponse{
		ID:        d.ID,
		Name:      d.Name,
		Status:    string(d.Status),
		ProjectID: d.ProjectID,
		TargetID:  d.TargetID,
		Nodes:     nodesDTO,
		Edges:     edgesDTO,
	}
}

func ToDiagramResponseList(diagrams []*domain.Diagram) []DiagramResponse {
	var list []DiagramResponse
	for _, d := range diagrams {
		list = append(list, ToDiagramResponse(d))
	}
	return list
}

func (req *CreateDiagramRequest) ToModel(projectID uint) *domain.Diagram {
	return &domain.Diagram{
		Name:      req.Name,
		ProjectID: projectID,
		TargetID:  req.TargetID,
		Status:    domain.DiagramStatusDraft,
		Data: domain.DiagramData{
			Nodes: nil,
			Edges: nil,
		},
	}
}

type DiagramDataRequest struct {
    Nodes []NodeDTO `json:"nodes" binding:"required,dive"`
    Edges []EdgeDTO `json:"edges" binding:"dive"`
}

type NodeDTO struct {
    ID       string   `json:"id" binding:"required"`
    Type     domain.ResourceType   `json:"type" binding:"required"`
    Position PositionDTO `json:"position" binding:"required"`
	Properties map[string]interface{} `json:"properties"`
}

type EdgeDTO struct {
	SourceID  string `json:"source_id" binding:"required"`
    TargetID  string `json:"target_id" binding:"required"`
}

type PositionDTO struct {
    X float64 `json:"x" binding:"required"`
    Y float64 `json:"y" binding:"required"`
}

func (req *DiagramDataRequest) ToModel() *domain.DiagramData {
    nodes := make([]domain.Node, len(req.Nodes))
    for i, n := range req.Nodes {
        props := make(map[domain.PropertyKey]interface{}, len(n.Properties))
        for k, v := range n.Properties {
            props[domain.PropertyKey(k)] = v
        }
        nodes[i] = domain.Node{
            ID:         n.ID,
            Type:       n.Type,
            Position:   domain.Position{X: n.Position.X, Y: n.Position.Y},
            Properties: props,
        }
    }

    edges := make([]domain.Edge, len(req.Edges))
    for i, e := range req.Edges {
        edges[i] = domain.Edge{
            SourceID: e.SourceID,
            TargetID: e.TargetID,
        }
    }

    return &domain.DiagramData{
        Nodes: nodes,
        Edges: edges,
    }
}
