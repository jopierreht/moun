package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"

	"golang.org/x/crypto/argon2"
)

// Argon2 parameters for password hashing
const (
	argonTime    = 1
	argonMemory  = 64 * 1024
	argonThreads = 4
	argonKeyLen  = 32
	saltLen      = 16
)

// HashPhone creates a SHA-256 hash of a phone number with salt
// Phone numbers are NEVER stored in plain text
func HashPhone(phone, salt string) string {
	data := phone + salt
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

// HashOTP creates a hash of the OTP code for storage
func HashOTP(code, salt string) string {
	return HashPhone(code, salt)
}

// GenerateOTP creates a random numeric OTP of specified length
func GenerateOTP(length int) (string, error) {
	const digits = "0123456789"
	return generateRandomString(length, digits)
}

// GenerateInviteCode creates a random alphanumeric invite code
// Excludes confusing characters: 0, O, 1, I
func GenerateInviteCode(length int) (string, error) {
	const charset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	return generateRandomString(length, charset)
}

// GenerateSecureToken creates a cryptographically secure random token
func GenerateSecureToken(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// generateRandomString generates a random string from a given charset
func generateRandomString(length int, charset string) (string, error) {
	result := make([]byte, length)
	randomBytes := make([]byte, length)

	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}

	charsetLen := byte(len(charset))
	for i := 0; i < length; i++ {
		result[i] = charset[randomBytes[i]%charsetLen]
	}

	return string(result), nil
}

// HashPassword uses Argon2id for password hashing
func HashPassword(password string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)

	// Encode as: base64(salt)$base64(hash)
	return base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(hash), nil
}

// VerifyPassword checks if a password matches the stored hash using constant-time comparison
func VerifyPassword(password, storedHash string) (bool, error) {
	// Find the separator
	separatorIdx := -1
	for i, c := range storedHash {
		if c == '$' {
			separatorIdx = i
			break
		}
	}

	if separatorIdx == -1 {
		return false, errors.New("invalid hash format")
	}

	salt, err := base64.RawStdEncoding.DecodeString(storedHash[:separatorIdx])
	if err != nil {
		return false, err
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(storedHash[separatorIdx+1:])
	if err != nil {
		return false, err
	}

	computedHash := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)

	// Use constant-time comparison to prevent timing attacks
	return subtle.ConstantTimeCompare(computedHash, expectedHash) == 1, nil
}
