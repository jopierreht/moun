package models

import (
	"time"

	"gorm.io/gorm"
)

// InviteCode represents an invitation code for new users
type InviteCode struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// The unique invite code string
	Code string `gorm:"uniqueIndex;size:16;not null" json:"code"`

	// Who created this invite (nil for system-generated bootstrap codes)
	CreatorID *uint `gorm:"index" json:"creator_id,omitempty"`
	Creator   *User `gorm:"foreignKey:CreatorID" json:"-"`

	// Who used this invite (null if unused)
	UsedByID *uint `gorm:"index" json:"used_by_id,omitempty"`
	UsedBy   *User `gorm:"foreignKey:UsedByID" json:"-"`

	// When the code was used
	UsedAt *time.Time `json:"used_at,omitempty"`

	// Expiration (optional, for time-limited invites)
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// IsValid checks if the invite code can be used
func (i *InviteCode) IsValid() bool {
	// Already used
	if i.UsedByID != nil {
		return false
	}

	// Expired
	if i.ExpiresAt != nil && time.Now().After(*i.ExpiresAt) {
		return false
	}

	return true
}

