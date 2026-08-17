package domain

import (
	"fmt"
	"time"
)

type Provider string

const (
	ProviderAWS   Provider = "aws"
	ProviderGCP   Provider = "gcp"
	ProviderAzure Provider = "azure"
	ProviderTf    Provider = "tf"
)

type Credentials interface {
	GetProvider() Provider
}

type Target struct {
	ID          uint
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
	Name        string
	Provider    Provider
	Credentials Credentials
}

func NewTarget(name string, provider Provider, creds Credentials) (*Target, error) {
	t := &Target{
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
	return nil
}

func (t *Target) Update(name *string, creds Credentials) error {
	if name != nil {
		if *name == "" {
			return fmt.Errorf("%w: target name cannot be empty", ErrInvalidData)
		}
		t.Name = *name
	}
	if creds != nil {
		if creds.GetProvider() != t.Provider {
			return fmt.Errorf("%w: credentials provider mismatch", ErrInvalidData)
		}
		t.Credentials = creds
	}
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

type AwsCredentials struct {
	AccessKey string `json:"access_key"`
	SecretKey string `json:"secret_key"`
	Region    string `json:"region"`
}

func (c AwsCredentials) GetProvider() Provider {
	return ProviderAWS
}
