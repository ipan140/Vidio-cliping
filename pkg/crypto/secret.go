package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"strings"
)

const encPrefix = "enc:v1:"

func masterKey() []byte {
	raw := os.Getenv("ENCRYPTION_KEY")
	if raw == "" {
		raw = os.Getenv("JWT_SECRET")
	}
	if raw == "" {
		raw = "clipper-default-dev-secret-change-me"
	}
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}

// EncryptSecret encrypts a non-empty secret using AES-256-GCM.
func EncryptSecret(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	if strings.HasPrefix(plain, encPrefix) {
		return plain, nil
	}
	block, err := aes.NewCipher(masterKey())
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return encPrefix + base64.StdEncoding.EncodeToString(sealed), nil
}

// DecryptSecret decrypts an enc:v1: secret, or returns plain text as-is for backward compatibility.
func DecryptSecret(cipherText string) (string, error) {
	if cipherText == "" || !strings.HasPrefix(cipherText, encPrefix) {
		return cipherText, nil
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(cipherText, encPrefix))
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(masterKey())
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("ciphertext too short")
	}
	nonce, data := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, data, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// MaskSecret masks a secret for safe display in API responses.
func MaskSecret(plain string) string {
	if plain == "" {
		return ""
	}
	if len(plain) <= 8 {
		return "••••"
	}
	return plain[:4] + "••••" + plain[len(plain)-4:]
}
