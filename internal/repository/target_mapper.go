package repository

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/tonysanchez64/diagram2iac/internal/crypto"
	"github.com/tonysanchez64/diagram2iac/internal/database/models"
	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"gorm.io/gorm"
)

// toDomainTarget maps a GORM TargetModel to a pure domain Target, decrypting credentials if an encryptor is provided.
func toDomainTarget(m *models.TargetModel, encryptor crypto.Encryptor) (*domain.Target, error) {
	if m == nil {
		return nil, nil
	}

	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}

	var creds domain.Credentials
	if m.Credentials != "" {
		credsBytes := []byte(m.Credentials)
		if encryptor != nil {
			decodedData, err := base64.StdEncoding.DecodeString(m.Credentials)
			if err != nil {
				return nil, fmt.Errorf("error decoding base64 credentials for target %d: %w", m.ID, err)
			}
			decrypted, err := encryptor.Decrypt(decodedData)
			if err != nil {
				return nil, fmt.Errorf("error decrypting credentials for target %d: %w", m.ID, err)
			}
			credsBytes = decrypted
		}

		var err error
		creds, err = domain.ParseCredentialsFromBytes(credsBytes)
		if err != nil {
			return nil, fmt.Errorf("error parsing credentials from target %d: %w", m.ID, err)
		}
	}

	return &domain.Target{
		ID:          m.ID,
		UserID:      m.UserID,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
		DeletedAt:   deletedAt,
		Name:        m.Name,
		Provider:    m.Provider,
		Credentials: creds,
	}, nil
}

// toEntityTarget maps a pure domain Target to a GORM TargetModel, encrypting credentials if an encryptor is provided.
func toEntityTarget(d *domain.Target, encryptor crypto.Encryptor) (*models.TargetModel, error) {
	if d == nil {
		return nil, nil
	}

	var gormDeletedAt gorm.DeletedAt
	if d.DeletedAt != nil {
		gormDeletedAt = gorm.DeletedAt{Time: *d.DeletedAt, Valid: true}
	}

	var credsStr string
	if d.Credentials != nil {
		bytes, err := json.Marshal(d.Credentials)
		if err != nil {
			return nil, fmt.Errorf("error marshaling credentials: %w", err)
		}
		if encryptor != nil {
			encrypted, err := encryptor.Encrypt(bytes)
			if err != nil {
				return nil, fmt.Errorf("error encrypting credentials: %w", err)
			}
			credsStr = base64.StdEncoding.EncodeToString(encrypted)
		} else {
			credsStr = string(bytes)
		}
	}

	return &models.TargetModel{
		Model: gorm.Model{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
			DeletedAt: gormDeletedAt,
		},
		UserID:      d.UserID,
		Name:        d.Name,
		Provider:    d.Provider,
		Credentials: credsStr,
	}, nil
}
