package models

import (
	"time"
)

// OTP represents a one-time password for phone verification
type OTP struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`

	// Phone hash (same hashing as User.PhoneHash)
	PhoneHash string `gorm:"index;size:64;not null" json:"-"`

	// The OTP code (hashed)
	CodeHash string `gorm:"size:64;not null" json:"-"`

	// Expiration
	ExpiresAt time.Time `json:"expires_at"`

	// Verification status
	Verified   bool       `gorm:"default:false" json:"verified"`
	VerifiedAt *time.Time `json:"verified_at,omitempty"`

	// Attempt tracking (rate limiting)
	Attempts int `gorm:"default:0" json:"attempts"`
}

// IsExpired checks if the OTP has expired
func (o *OTP) IsExpired() bool {
	return time.Now().After(o.ExpiresAt)
}

// MaxAttempts is the maximum verification attempts allowed
const MaxOTPAttempts = 5

