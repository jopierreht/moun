// Package signal implements the Signal Protocol for end-to-end encryption.
// Uses standard Go crypto primitives following the Signal specification.
//
// Crypto primitives used:
//   - X25519 (Curve25519): Diffie-Hellman key exchange
//   - Ed25519: Digital signatures for identity keys
//   - AES-256-GCM: Authenticated encryption
//   - HKDF-SHA256: Key derivation
//   - HMAC-SHA256: Message authentication
package signal

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"

	"golang.org/x/crypto/curve25519"
)

const (
	PrivateKeySize = 32
	PublicKeySize  = 32
	SignatureSize  = 64
)

var (
	ErrInvalidKeySize   = errors.New("invalid key size")
	ErrInvalidSignature = errors.New("invalid signature")
	ErrKeyGeneration    = errors.New("key generation failed")
	ErrInvalidDH        = errors.New("invalid DH result")
)

// KeyPair represents an X25519 key pair for Diffie-Hellman
type KeyPair struct {
	Private [PrivateKeySize]byte
	Public  [PublicKeySize]byte
}

// IdentityKeyPair represents a long-term Ed25519 identity key pair
type IdentityKeyPair struct {
	Private ed25519.PrivateKey
	Public  ed25519.PublicKey
}

// SignedPreKey is a semi-static pre-key with Ed25519 signature
type SignedPreKey struct {
	KeyPair   KeyPair
	ID        uint32
	Signature []byte
}

// PreKey is a one-time ephemeral pre-key
type PreKey struct {
	KeyPair KeyPair
	ID      uint32
}

// GenerateKeyPair generates a new X25519 key pair
func GenerateKeyPair() (*KeyPair, error) {
	var private [PrivateKeySize]byte
	if _, err := rand.Read(private[:]); err != nil {
		return nil, ErrKeyGeneration
	}

	// Clamp for Curve25519
	private[0] &= 248
	private[31] &= 127
	private[31] |= 64

	var public [PublicKeySize]byte
	curve25519.ScalarBaseMult(&public, &private)

	return &KeyPair{Private: private, Public: public}, nil
}

// GenerateIdentityKeyPair generates a new Ed25519 identity key pair
func GenerateIdentityKeyPair() (*IdentityKeyPair, error) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, ErrKeyGeneration
	}
	return &IdentityKeyPair{Private: private, Public: public}, nil
}

// GenerateSignedPreKey generates a signed pre-key
func GenerateSignedPreKey(identity *IdentityKeyPair, id uint32) (*SignedPreKey, error) {
	kp, err := GenerateKeyPair()
	if err != nil {
		return nil, err
	}
	signature := ed25519.Sign(identity.Private, kp.Public[:])
	return &SignedPreKey{KeyPair: *kp, ID: id, Signature: signature}, nil
}

// GeneratePreKey generates a one-time pre-key
func GeneratePreKey(id uint32) (*PreKey, error) {
	kp, err := GenerateKeyPair()
	if err != nil {
		return nil, err
	}
	return &PreKey{KeyPair: *kp, ID: id}, nil
}

// GeneratePreKeys generates multiple one-time pre-keys
func GeneratePreKeys(startID uint32, count int) ([]*PreKey, error) {
	keys := make([]*PreKey, count)
	for i := 0; i < count; i++ {
		pk, err := GeneratePreKey(startID + uint32(i))
		if err != nil {
			return nil, err
		}
		keys[i] = pk
	}
	return keys, nil
}

// VerifySignedPreKey verifies the Ed25519 signature on a signed pre-key
func VerifySignedPreKey(identityPub ed25519.PublicKey, preKeyPub, signature []byte) bool {
	if len(preKeyPub) != PublicKeySize || len(signature) != SignatureSize {
		return false
	}
	return ed25519.Verify(identityPub, preKeyPub, signature)
}

// DH performs X25519 Diffie-Hellman key agreement
func DH(private, public [32]byte) ([32]byte, error) {
	var shared [32]byte
	curve25519.ScalarMult(&shared, &private, &public)

	// Reject low-order points
	var zero [32]byte
	if shared == zero {
		return zero, ErrInvalidDH
	}
	return shared, nil
}

// Base64 encoding helpers
func (k *KeyPair) PublicBase64() string {
	return base64.RawURLEncoding.EncodeToString(k.Public[:])
}

func (k *IdentityKeyPair) PublicBase64() string {
	return base64.RawURLEncoding.EncodeToString(k.Public)
}

// PublicKeyFromBase64 decodes a base64-encoded public key
func PublicKeyFromBase64(s string) ([32]byte, error) {
	var key [32]byte
	data, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return key, err
	}
	if len(data) != PublicKeySize {
		return key, ErrInvalidKeySize
	}
	copy(key[:], data)
	return key, nil
}

