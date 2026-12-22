package domain

import (
	"fmt"
	"net/mail"
	"strings"
	"time"
)

// User represents a federated identity from Zitadel.
// The ID matches the Zitadel 'sub' (Subject) claim.
type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Projects  []Project `json:"projects,omitempty"`
}

// NewUser creates and validates a new User entity.
func NewUser(sub string, email string) (*User, error) {
	sub = strings.TrimSpace(sub)
	if sub == "" {
		return nil, fmt.Errorf("%w: user sub cannot be empty", ErrInvalidData)
	}

	email = strings.TrimSpace(strings.ToLower(email))
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, fmt.Errorf("%w: invalid email address: %s", ErrInvalidData, email)
	}

	now := time.Now().UTC()
	return &User{
		ID:        sub,
		Email:     email,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}
