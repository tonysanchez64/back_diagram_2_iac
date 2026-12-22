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
	Name *string `json:"name" binding:"omitempty,min=3,max=50"`
}

type RotateTargetCredentialsRequest struct {
	Credentials map[string]interface{} `json:"credentials" binding:"required"`
}

type TargetResponse struct {
	ID        uint            `json:"id"`
	CreatedAt time.Time       `json:"createdAt"`
	UpdatedAt time.Time       `json:"updatedAt"`
	Name      string          `json:"name"`
	Provider  domain.Provider `json:"provider"`
	Region    string          `json:"region,omitempty"`
}

func ToTargetResponse(t *domain.Target) TargetResponse {
	if t == nil {
		return TargetResponse{}
	}

	return TargetResponse{
		ID:        t.ID,
		CreatedAt: t.CreatedAt,
		UpdatedAt: t.UpdatedAt,
		Name:      t.Name,
		Provider:  t.Provider,
		Region:    targetRegion(t),
	}
}

func targetRegion(t *domain.Target) string {
	switch credentials := t.Credentials.(type) {
	case domain.AwsAccessKeyCredentials:
		return credentials.Region
	case *domain.AwsAccessKeyCredentials:
		return credentials.Region
	default:
		return ""
	}
}

func ToTargetResponseList(targets []*domain.Target) []TargetResponse {
	var list []TargetResponse
	for _, t := range targets {
		list = append(list, ToTargetResponse(t))
	}
	return list
}

func (req *CreateTargetRequest) ToModel(userID string) (*domain.Target, error) {
	creds, err := parseCredentials(req.Credentials)
	if err != nil {
		return nil, err
	}
	return domain.NewTarget(userID, req.Name, req.Provider, creds)
}

func (req *RotateTargetCredentialsRequest) ToCredentials() (domain.Credentials, error) {
	return parseCredentials(req.Credentials)
}

func parseCredentials(raw map[string]interface{}) (domain.Credentials, error) {
	if raw == nil {
		return nil, fmt.Errorf("%w: credentials map cannot be nil", domain.ErrInvalidData)
	}

	bytes, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid credentials format", domain.ErrInvalidData)
	}

	creds, err := domain.ParseCredentialsFromBytes(bytes)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", domain.ErrInvalidData, err.Error())
	}
	return creds, nil
}
