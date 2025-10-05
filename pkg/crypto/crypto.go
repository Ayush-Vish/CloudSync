package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
)

func GenerateKey() ([]byte, error) {
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	return key, nil
}

func Encrypt(data []byte, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("could not create new cipher: %w", err)
	}

	// Create a new GCM - a mode of operation for AES block ciphers
	// that provides authenticated encryption.
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("could not create new GCM: %w", err)
	}

	// Create a nonce. Nonce should be from GCM's standard nonce size.
	// Nonce should be unique for each encryption with the same key.
	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("could not create nonce: %w", err)
	}

	// Seal will encrypt and authenticate the data, and append the result to the nonce.
	// The first argument is the nonce, so the final ciphertext will be [nonce][encrypted data].
	// This is convenient because the nonce is required for decryption.
	ciphertext := gcm.Seal(nonce, nonce, data, nil)

	return ciphertext, nil
}

// Decrypt decrypts data using AES-256-GCM.
// It assumes the input is in the format [nonce][encrypted data][authentication tag].
func Decrypt(ciphertext []byte, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("could not create new cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("could not create new GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	// The nonce is the first part of the ciphertext.
	nonce, encryptedData := ciphertext[:nonceSize], ciphertext[nonceSize:]

	// Open will decrypt and authenticate the data.
	// If the authentication tag (which is part of the encryptedData) is not valid,
	// it will return an error, protecting against tampering.
	plaintext, err := gcm.Open(nil, nonce, encryptedData, nil)
	if err != nil {
		return nil, fmt.Errorf("could not decrypt data: %w", err)
	}

	return plaintext, nil
}
