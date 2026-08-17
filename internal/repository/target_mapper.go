package repository

import (
	"encoding/json"
	"time"

	"github.com/tonysanchez64/diagram2iac/internal/database/models"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"gorm.io/gorm"
)

// toDomainTarget maps a GORM TargetModel to a pure domain Target.
func toDomainTarget(m *models.TargetModel) *domain.Target {
	if m == nil {
		return nil
	}

	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}

	var creds domain.Credentials
	if m.Credentials != "" {
		switch m.Provider {
		case domain.ProviderAWS:
			var awsCreds domain.AwsCredentials
			_ = json.Unmarshal([]byte(m.Credentials), &awsCreds)
			creds = awsCreds
		}
	}

	return &domain.Target{
		ID:          m.ID,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
		DeletedAt:   deletedAt,
		Name:        m.Name,
		Provider:    m.Provider,
		Credentials: creds,
	}
}

// toEntityTarget maps a pure domain Target to a GORM TargetModel.
func toEntityTarget(d *domain.Target) *models.TargetModel {
	if d == nil {
		return nil
	}

	var gormDeletedAt gorm.DeletedAt
	if d.DeletedAt != nil {
		gormDeletedAt = gorm.DeletedAt{Time: *d.DeletedAt, Valid: true}
	}

	var credsStr string
	if d.Credentials != nil {
		bytes, _ := json.Marshal(d.Credentials)
		credsStr = string(bytes)
	}

	return &models.TargetModel{
		Model: gorm.Model{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
			DeletedAt: gormDeletedAt,
		},
		Name:        d.Name,
		Provider:    d.Provider,
		Credentials: credsStr,
	}
}
