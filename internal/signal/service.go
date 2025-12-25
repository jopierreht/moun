package signal

import (
	"encoding/base64"

	"moun/internal/database"
	"moun/internal/models"
)

// ServerKeyBundle is what the server returns for a user's pre-keys
// This contains ONLY public keys - private keys stay on the client
type ServerKeyBundle struct {
	UserID          uint    `json:"user_id"`
	RegistrationID  uint32  `json:"registration_id"`
	IdentityKey     string  `json:"identity_key"`      // Base64
	SignedPreKey    string  `json:"signed_pre_key"`    // Base64
	SignedPreKeyID  uint32  `json:"signed_pre_key_id"`
	Signature       string  `json:"signature"`         // Base64
	OneTimePreKey   *string `json:"one_time_pre_key,omitempty"`
	OneTimePreKeyID *uint32 `json:"one_time_pre_key_id,omitempty"`
}

// FetchKeyBundle fetches a user's public key bundle from the database
func FetchKeyBundle(userID uint) (*ServerKeyBundle, error) {
	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return nil, err
	}

	var signedPreKey models.SignedPreKey
	if err := database.DB.Where("user_id = ?", userID).First(&signedPreKey).Error; err != nil {
		return nil, ErrNoPreKeys
	}

	bundle := &ServerKeyBundle{
		UserID:         userID,
		RegistrationID: user.RegistrationID,
		IdentityKey:    base64.RawURLEncoding.EncodeToString(user.IdentityPublicKey),
		SignedPreKey:   base64.RawURLEncoding.EncodeToString(signedPreKey.PublicKey),
		SignedPreKeyID: signedPreKey.KeyID,
		Signature:      base64.RawURLEncoding.EncodeToString(signedPreKey.Signature),
	}

	// Get one-time pre-key (optional)
	var oneTimePreKey models.PreKey
	err := database.DB.
		Where("user_id = ? AND used = false", userID).
		Order("key_id ASC").
		First(&oneTimePreKey).Error

	if err == nil {
		database.DB.Model(&oneTimePreKey).Update("used", true)
		encoded := base64.RawURLEncoding.EncodeToString(oneTimePreKey.PublicKey)
		bundle.OneTimePreKey = &encoded
		bundle.OneTimePreKeyID = &oneTimePreKey.KeyID
	}

	return bundle, nil
}

// UploadKeyBundleRequest is the request format for uploading keys
type UploadKeyBundleRequest struct {
	RegistrationID uint32          `json:"registration_id"`
	IdentityKey    string          `json:"identity_key"`    // Base64
	SignedPreKey   SignedPreKeyReq `json:"signed_pre_key"`
	PreKeys        []PreKeyReq     `json:"pre_keys,omitempty"`
}

// SignedPreKeyReq is a signed pre-key upload request
type SignedPreKeyReq struct {
	KeyID     uint32 `json:"key_id"`
	PublicKey string `json:"public_key"` // Base64
	Signature string `json:"signature"`  // Base64
}

// PreKeyReq is a one-time pre-key upload request
type PreKeyReq struct {
	KeyID     uint32 `json:"key_id"`
	PublicKey string `json:"public_key"` // Base64
}

// StoreSignedPreKey stores a user's signed pre-key
func StoreSignedPreKey(userID uint, keyID uint32, publicKey, signature []byte) error {
	spk := &models.SignedPreKey{
		UserID:    userID,
		KeyID:     keyID,
		PublicKey: publicKey,
		Signature: signature,
	}

	return database.DB.
		Where("user_id = ?", userID).
		Assign(spk).
		FirstOrCreate(spk).Error
}

// StoreOneTimePreKeys stores one-time pre-keys
func StoreOneTimePreKeys(userID uint, keys []PreKeyReq) error {
	for _, k := range keys {
		publicKey, err := base64.RawURLEncoding.DecodeString(k.PublicKey)
		if err != nil {
			return err
		}

		preKey := &models.PreKey{
			UserID:    userID,
			KeyID:     k.KeyID,
			PublicKey: publicKey,
			Used:      false,
		}

		if err := database.DB.Create(preKey).Error; err != nil {
			return err
		}
	}
	return nil
}

// GetPreKeyCount returns unused pre-key count
func GetPreKeyCount(userID uint) (int64, error) {
	var count int64
	err := database.DB.Model(&models.PreKey{}).
		Where("user_id = ? AND used = false", userID).
		Count(&count).Error
	return count, err
}

// ConvertToX3DHBundle converts server bundle to X3DH format for client use
func ConvertToX3DHBundle(bundle *ServerKeyBundle) (*X3DHBundle, error) {
	identityKey, err := PublicKeyFromBase64(bundle.IdentityKey)
	if err != nil {
		return nil, err
	}

	signedPreKey, err := PublicKeyFromBase64(bundle.SignedPreKey)
	if err != nil {
		return nil, err
	}

	sig, err := base64.RawURLEncoding.DecodeString(bundle.Signature)
	if err != nil {
		return nil, err
	}

	result := &X3DHBundle{
		IdentityKey:    identityKey,
		SignedPreKey:   signedPreKey,
		SignedPreKeyID: bundle.SignedPreKeyID,
		Signature:      sig,
	}

	if bundle.OneTimePreKey != nil && bundle.OneTimePreKeyID != nil {
		otk, err := PublicKeyFromBase64(*bundle.OneTimePreKey)
		if err != nil {
			return nil, err
		}
		result.OneTimePreKey = &otk
		result.OneTimeKeyID = bundle.OneTimePreKeyID
	}

	return result, nil
}
