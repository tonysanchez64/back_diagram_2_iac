package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
)

var encryptionKey []byte

func Init(key string) error {
	if len(key) != 32 {
		return errors.New("The encryption key must have 32 bytes for AES-256")
	}
	encryptionKey = []byte(key)
	return nil
}

func Encrypt(data []byte) ([]byte, error) {
	if encryptionKey == nil {
		return nil, errors.New("Encryption key is not initialized")
	}
	block, err := aes.NewCipher(encryptionKey)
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

func Decrypt(data []byte) ([]byte, error) {
	if encryptionKey == nil {
		return nil, errors.New("Encryption key is not initialized")
	}
	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return nil, err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonceSize := aesGCM.NonceSize()
	if len(data) < nonceSize {
		return nil, errors.New("Invalid data")
	}
	nonce, data := data[:nonceSize], data[nonceSize:]
	decryptedData, err := aesGCM.Open(nil, nonce, data, nil)
	if err != nil {
		return nil, err
	}
	return decryptedData, nil
}