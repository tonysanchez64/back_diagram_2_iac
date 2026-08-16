package domain

import "fmt"

type Status string

const (
	StatusDraft      Status = "DRAFT"
	StatusValidating Status = "VALIDATING"
	StatusValidated  Status = "VALIDATED"
	StatusDeploying  Status = "DEPLOYING"
	StatusDeployed   Status = "DEPLOYED"
	StatusFailed     Status = "FAILED"
)

var validTransitions = map[Status][]Status{
	StatusDraft:      {StatusValidating},
	StatusValidating: {StatusValidated, StatusFailed},
	StatusValidated:  {StatusDeploying, StatusDraft},
	StatusDeploying:  {StatusDeployed, StatusFailed},
	StatusFailed:     {StatusDraft, StatusDeploying},
	StatusDeployed:   {StatusDraft},
}

func IsValidTransition(current, next Status) bool {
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
func (d *Diagram) TransitionTo(next Status) error {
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
	return d.Status != StatusValidating && d.Status != StatusDeploying
}

// CanDelete returns true if the diagram can be safely deleted.
func (d *Diagram) CanDelete() bool {
	return d.Status != StatusValidating && d.Status != StatusDeploying
}