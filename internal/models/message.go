package models

import (
	"time"

	"gorm.io/gorm"
)

// Message represents an encrypted 1-to-1 message
type Message struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Sender and recipient
	SenderID    uint `gorm:"index;not null" json:"sender_id"`
	Sender      User `gorm:"foreignKey:SenderID" json:"-"`
	RecipientID uint `gorm:"index;not null" json:"recipient_id"`
	Recipient   User `gorm:"foreignKey:RecipientID" json:"-"`

	// Encrypted payload (server cannot read this)
	EncryptedPayload []byte `gorm:"type:bytea;not null" json:"encrypted_payload"`

	// Nonce for decryption
	Nonce []byte `gorm:"type:bytea;not null" json:"nonce"`

	// Ephemeral public key (for key agreement)
	EphemeralKey []byte `gorm:"type:bytea" json:"ephemeral_key,omitempty"`

	// Message ordering
	MessageNumber uint64 `gorm:"not null" json:"message_number"`

	// Delivery status
	DeliveredAt *time.Time `json:"delivered_at,omitempty"`
	ReadAt      *time.Time `json:"read_at,omitempty"`
}

// Conversation represents a chat between two users
type Conversation struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Participants (sorted by ID to ensure uniqueness)
	User1ID uint `gorm:"uniqueIndex:idx_conversation_users;not null" json:"user1_id"`
	User1   User `gorm:"foreignKey:User1ID" json:"-"`
	User2ID uint `gorm:"uniqueIndex:idx_conversation_users;not null" json:"user2_id"`
	User2   User `gorm:"foreignKey:User2ID" json:"-"`

	// Last message timestamp for sorting
	LastMessageAt *time.Time `json:"last_message_at,omitempty"`
}

