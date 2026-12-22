package domain

import (
	"fmt"
	"strings"
	"time"
)

type Provider string

const (
	ProviderAWS   Provider = "aws"
	ProviderGCP   Provider = "gcp"
	ProviderAzure Provider = "azure"
	ProviderTf    Provider = "tf"
)

type Target struct {
	ID          uint
	UserID      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
	Name        string
	Provider    Provider
	Credentials Credentials
}

func NewTarget(userID string, name string, provider Provider, creds Credentials) (*Target, error) {
	t := &Target{
		UserID:      userID,
		Name:        name,
		Provider:    provider,
		Credentials: creds,
	}
	if err := t.Validate(); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *Target) Validate() error {
	if strings.TrimSpace(t.UserID) == "" {
		return fmt.Errorf("%w: target must belong to a user", ErrInvalidData)
	}
	if t.Name == "" {
		return fmt.Errorf("%w: target name cannot be empty", ErrInvalidData)
	}
	if !t.Provider.IsValid() {
		return fmt.Errorf("%w: target provider is invalid", ErrInvalidData)
	}
	if t.Credentials == nil {
		return fmt.Errorf("%w: target credentials are required", ErrInvalidData)
	}
	if t.Credentials.GetProvider() != t.Provider {
		return fmt.Errorf("%w: credentials provider mismatch", ErrInvalidData)
	}
	if err := t.Credentials.Validate(); err != nil {
		return fmt.Errorf("%w: %s", ErrInvalidData, err.Error())
	}
	return nil
}

func (t *Target) Update(name *string) error {
	if name != nil {
		if *name == "" {
			return fmt.Errorf("%w: target name cannot be empty", ErrInvalidData)
		}
		t.Name = *name
	}
	return t.Validate()
}

func (t *Target) RotateCredentials(creds Credentials) error {
	if creds == nil {
		return fmt.Errorf("%w: target credentials cannot be nil", ErrInvalidData)
	}
	if creds.GetProvider() != t.Provider {
		return fmt.Errorf("%w: credentials provider mismatch", ErrInvalidData)
	}
	t.Credentials = creds
	return t.Validate()
}

func (p Provider) IsValid() bool {
	switch p {
	case ProviderAWS, ProviderGCP, ProviderAzure, ProviderTf:
		return true
	default:
		return false
	}
}