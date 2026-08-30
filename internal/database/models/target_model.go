package models

import (
	"encoding/base64"

	"github.com/tonysanchez64/diagram2iac/internal/crypto"

	"github.com/tonysanchez64/diagram2iac/internal/domain"
	"gorm.io/gorm"
)

type TargetModel struct {
	gorm.Model
	Name        string          `gorm:"type:varchar(255);not null"`
	Provider    domain.Provider `gorm:"type:varchar(50);not null;default:'aws'"`
	Credentials string          `gorm:"type:text;not null"`
}

// TableName specifies the table name for TargetModel.
func (TargetModel) TableName() string {
	return "targets"
}

func (t *TargetModel) BeforeSave(tx *gorm.DB) error {
	if t.Credentials == "" {
		return nil
	}
	encryptedData, err := crypto.Encrypt([]byte(t.Credentials))
	if err != nil {
		return err
	}
	t.Credentials = base64.StdEncoding.EncodeToString(encryptedData)
	return nil
}

func (t *TargetModel) AfterFind(tx *gorm.DB) error {
	if t.Credentials == "" {
		return nil
	}
	decodedData, err := base64.StdEncoding.DecodeString(t.Credentials)
	if err != nil {
		return err
	}
	decryptedData, err := crypto.Decrypt(decodedData)
	if err != nil {
		return err
	}
	t.Credentials = string(decryptedData)
	return nil
}
	