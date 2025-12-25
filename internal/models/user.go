package models

import (
	"time"

	"gorm.io/gorm"
)

// User represents a registered user in the system
type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Public identifier (unique, user-chosen)
	Username string `gorm:"uniqueIndex;size:30;not null" json:"username"`

	// Phone stored as SHA-256 hash (never raw)
	PhoneHash string `gorm:"uniqueIndex;size:64;not null" json:"-"`

	// Signal Protocol keys
	RegistrationID    uint32 `gorm:"not null;default:0" json:"registration_id"`
	IdentityPublicKey []byte `gorm:"type:bytea;not null" json:"identity_public_key"`

	// Who invited this user (for friend graph)
	InvitedByID *uint `gorm:"index" json:"invited_by_id,omitempty"`
	InvitedBy   *User `gorm:"foreignKey:InvitedByID" json:"-"`

	// Relationships
	Friends     []User       `gorm:"many2many:friendships;" json:"-"`
	InviteCodes []InviteCode `gorm:"foreignKey:CreatorID" json:"-"`
	Posts       []Post       `gorm:"foreignKey:AuthorID" json:"-"`
}

// Friendship represents a bidirectional friend relationship
type Friendship struct {
	UserID    uint      `gorm:"primaryKey"`
	FriendID  uint      `gorm:"primaryKey"`
	CreatedAt time.Time `json:"created_at"`
}

// PreKey for Signal-like key exchange (one-time pre-keys)
type PreKey struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	UserID    uint   `gorm:"index;not null" json:"user_id"`
	User      User   `gorm:"foreignKey:UserID" json:"-"`
	KeyID     uint32 `gorm:"not null" json:"key_id"`
	PublicKey []byte `gorm:"type:bytea;not null" json:"public_key"`
	Used      bool   `gorm:"default:false" json:"used"`
}

// SignedPreKey is the semi-static signed pre-key
type SignedPreKey struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	UserID    uint   `gorm:"uniqueIndex;not null" json:"user_id"`
	User      User   `gorm:"foreignKey:UserID" json:"-"`
	KeyID     uint32 `gorm:"not null" json:"key_id"`
	PublicKey []byte `gorm:"type:bytea;not null" json:"public_key"`
	Signature []byte `gorm:"type:bytea;not null" json:"signature"`
}

