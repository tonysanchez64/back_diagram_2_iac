package domain

import "fmt"

type DiagramStatus string

const (
	DiagramStatusDraft      DiagramStatus = "DRAFT"
	DiagramStatusValidating DiagramStatus = "VALIDATING"
	DiagramStatusValidated  DiagramStatus = "VALIDATED"
	DiagramStatusDeploying  DiagramStatus = "DEPLOYING"
	DiagramStatusDeployed   DiagramStatus = "DEPLOYED"
	DiagramStatusFailed     DiagramStatus = "FAILED"
)

var validTransitions = map[DiagramStatus][]DiagramStatus{
	DiagramStatusDraft:      {DiagramStatusValidating},
	DiagramStatusValidating: {DiagramStatusValidated, DiagramStatusFailed},
	DiagramStatusValidated:  {DiagramStatusDeploying, DiagramStatusDraft, DiagramStatusValidating},
	DiagramStatusDeploying:  {DiagramStatusDeployed, DiagramStatusFailed},
	DiagramStatusFailed:     {DiagramStatusDraft, DiagramStatusDeploying, DiagramStatusValidating},
	DiagramStatusDeployed:   {DiagramStatusDraft, DiagramStatusValidating},
}

func IsValidTransition(current, next DiagramStatus) bool {
	allowed, exists := validTransitions[current]
	if !exists {
		return false
	}
	for _, status := range allowed {
		if status == next {
			return true
		}
	}
	return false
}

// TransitionTo validates and performs a state transition for a Diagram.
func (d *Diagram) TransitionTo(next DiagramStatus) error {
	if d.Status == next {
		return nil
	}
	if !IsValidTransition(d.Status, next) {
		return fmt.Errorf("%w: cannot transition from %s to %s", ErrInvalidStatusTransition, d.Status, next)
	}
	d.Status = next
	return nil
}

// CanEdit returns true if the diagram's metadata or data can be updated.
func (d *Diagram) CanEdit() bool {
	return d.Status != DiagramStatusValidating && d.Status != DiagramStatusDeploying
}

// CanDelete returns true if the diagram can be safely deleted.
func (d *Diagram) CanDelete() bool {
	return d.Status != DiagramStatusValidating && d.Status != DiagramStatusDeploying
}