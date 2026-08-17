package dto

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/tonysanchez64/diagram2iac/internal/domain"
)

type CreateTargetRequest struct {
	Name        string                 `json:"name" binding:"required,min=3,max=50"`
	Provider    domain.Provider        `json:"provider" binding:"required,oneof=aws gcp azure tf"`
	Credentials map[string]interface{} `json:"credentials" binding:"required"`
}

type UpdateTargetRequest struct {
	Name        *string                `json:"name" binding:"omitempty,min=3,max=50"`
	Credentials map[string]interface{} `json:"credentials" binding:"omitempty"`
}

type TargetResponse struct {
	ID          uint               `json:"id"`
	CreatedAt   time.Time          `json:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt"`
	Name        string             `json:"name"`
	Provider    domain.Provider    `json:"provider"`
	Credentials domain.Credentials `json:"credentials,omitempty"`
}

func ToTargetResponse(t *domain.Target) TargetResponse {
	if t == nil {
		return TargetResponse{}
	}

	return TargetResponse{
		ID:          t.ID,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
		Name:        t.Name,
		Provider:    t.Provider,
		Credentials: t.Credentials,
	}
}

func ToTargetResponseList(targets []*domain.Target) []TargetResponse {
	var list []TargetResponse
	for _, t := range targets {
		list = append(list, ToTargetResponse(t))
	}
	return list
}

func (req *CreateTargetRequest) ToModel() (*domain.Target, error) {
	creds, err := parseCredentials(req.Provider, req.Credentials)
	if err != nil {
		return nil, err
	}
	return domain.NewTarget(req.Name, req.Provider, creds)
}

func ParseCredentialsFromMap(provider domain.Provider, raw map[string]interface{}) (domain.Credentials, error) {
	return parseCredentials(provider, raw)
}

func parseCredentials(provider domain.Provider, raw map[string]interface{}) (domain.Credentials, error) {
	if raw == nil {
		return nil, fmt.Errorf("%w: credentials map cannot be nil", domain.ErrInvalidData)
	}

	bytes, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid credentials format", domain.ErrInvalidData)
	}

	switch provider {
	case domain.ProviderAWS:
		var awsCreds domain.AwsCredentials
		if err := json.Unmarshal(bytes, &awsCreds); err != nil {
			return nil, fmt.Errorf("%w: invalid AWS credentials schema", domain.ErrInvalidData)
		}
		if awsCreds.AccessKey == "" || awsCreds.SecretKey == "" || awsCreds.Region == "" {
			return nil, fmt.Errorf("%w: aws credentials require access_key, secret_key, and region", domain.ErrInvalidData)
		}
		return awsCreds, nil
	default:
		return nil, fmt.Errorf("%w: unsupported provider '%s'", domain.ErrInvalidData, provider)
	}
}
