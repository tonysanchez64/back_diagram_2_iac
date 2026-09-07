package domain

import "testing"

func TestUpdateDataPreservesValidationForPositionOnlyChanges(t *testing.T) {
	diagram := validatedDiagram()
	updated := cloneDiagramData(diagram.Data)
	updated.Nodes[0].Position = Position{X: 450, Y: 120}
	updated.Nodes[1].Position = Position{X: 80, Y: 320}

	if err := diagram.UpdateData(&updated); err != nil {
		t.Fatalf("UpdateData returned an error: %v", err)
	}

	if diagram.Status != DiagramStatusValidated {
		t.Fatalf("expected status %s, got %s", DiagramStatusValidated, diagram.Status)
	}
	if diagram.Data.Nodes[0].Position.X != 450 {
		t.Fatalf("expected the new position to be persisted")
	}
}

func TestUpdateDataInvalidatesValidationForDeployableChanges(t *testing.T) {
	tests := []struct {
		name   string
		change func(*DiagramData)
	}{
		{
			name: "property",
			change: func(data *DiagramData) {
				data.Nodes[0].Properties["cidr_block"] = "10.1.0.0/16"
			},
		},
		{
			name: "resource",
			change: func(data *DiagramData) {
				data.Nodes = append(data.Nodes, Node{
					ID:         "security-group",
					Type:       "aws_security_group",
					Position:   Position{X: 20, Y: 20},
					Properties: map[PropertyKey]interface{}{},
				})
			},
		},
		{
			name: "connection",
			change: func(data *DiagramData) {
				data.Edges = nil
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			diagram := validatedDiagram()
			updated := cloneDiagramData(diagram.Data)
			test.change(&updated)

			if err := diagram.UpdateData(&updated); err != nil {
				t.Fatalf("UpdateData returned an error: %v", err)
			}
			if diagram.Status != DiagramStatusDraft {
				t.Fatalf("expected status %s, got %s", DiagramStatusDraft, diagram.Status)
			}
		})
	}
}

func validatedDiagram() *Diagram {
	return &Diagram{
		Status: DiagramStatusValidated,
		Data: DiagramData{
			Nodes: []Node{
				{
					ID:       "vpc",
					Type:     "aws_vpc",
					Position: Position{X: 10, Y: 20},
					Properties: map[PropertyKey]interface{}{
						"cidr_block": "10.0.0.0/16",
					},
				},
				{
					ID:       "subnet",
					Type:     "aws_subnet",
					Position: Position{X: 30, Y: 40},
					Properties: map[PropertyKey]interface{}{
						"cidr_block": "10.0.1.0/24",
					},
				},
			},
			Edges: []Edge{{SourceID: "subnet", TargetID: "vpc"}},
		},
	}
}

func cloneDiagramData(data DiagramData) DiagramData {
	nodes := make([]Node, len(data.Nodes))
	for index, node := range data.Nodes {
		properties := make(map[PropertyKey]interface{}, len(node.Properties))
		for key, value := range node.Properties {
			properties[key] = value
		}
		node.Properties = properties
		nodes[index] = node
	}
	edges := append([]Edge(nil), data.Edges...)
	return DiagramData{Nodes: nodes, Edges: edges}
}
