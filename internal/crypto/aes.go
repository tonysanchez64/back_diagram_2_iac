package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
)

// Encryptor defines the contract for encrypting and decrypting data buffers.
type Encryptor interface {
	Encrypt(data []byte) ([]byte, error)
	Decrypt(data []byte) ([]byte, error)
}

// AESGCMEncryptor implements Encryptor using standard AES-256-GCM.
type AESGCMEncryptor struct {
	key []byte
}

// NewAESGCMEncryptor instantiates a new AES-256-GCM encryptor with the given 32-byte key.
func NewAESGCMEncryptor(key string) (*AESGCMEncryptor, error) {
	if len(key) != 32 {
		return nil, errors.New("the encryption key must have 32 bytes for AES-256")
	}
	return &AESGCMEncryptor{
		key: []byte(key),
	}, nil
}

// Encrypt encrypts plain text data using AES-GCM with a random nonce.
func (e *AESGCMEncryptor) Encrypt(data []byte) ([]byte, error) {
	block, err := aes.NewCipher(e.key)
	if err != nil {
		return nil, err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	encryptedData := aesGCM.Seal(nonce, nonce, data, nil)
	return encryptedData, nil
}

// Decrypt decrypts AES-GCM encrypted data using the prefixed nonce.
func (e *AESGCMEncryptor) Decrypt(data []byte) ([]byte, error) {
	block, err := aes.NewCipher(e.key)
	if err != nil {
		return nil, err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonceSize := aesGCM.NonceSize()
	if len(data) < nonceSize {
		return nil, errors.New("invalid data: payload too short")
	}
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	decryptedData, err := aesGCM.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}
	return decryptedData, nil
}