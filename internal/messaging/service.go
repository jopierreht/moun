package messaging

import (
	"encoding/base64"
	"errors"
	"time"

	"moun/internal/database"
	"moun/internal/models"
	"moun/internal/signal"
)

var (
	ErrConversationNotFound = errors.New("conversation not found")
	ErrNotFriends           = errors.New("users are not friends")
	ErrKeyNotFound          = errors.New("public key not found")
)

type Service struct{}

func NewService() *Service {
	return &Service{}
}

// GetKeyBundle retrieves a user's public keys for Signal Protocol key exchange
func (s *Service) GetKeyBundle(userID uint) (*signal.ServerKeyBundle, error) {
	return signal.FetchKeyBundle(userID)
}

// UploadSignedPreKey stores a user's signed pre-key
func (s *Service) UploadSignedPreKey(userID uint, keyID uint32, publicKey, signature []byte) error {
	return signal.StoreSignedPreKey(userID, keyID, publicKey, signature)
}

// UploadPreKeys stores one-time pre-keys for a user
func (s *Service) UploadPreKeys(userID uint, preKeys []PreKeyUpload) error {
	keys := make([]signal.PreKeyReq, len(preKeys))
	for i, pk := range preKeys {
		keys[i] = signal.PreKeyReq{
			KeyID:     pk.KeyID,
			PublicKey: base64.RawURLEncoding.EncodeToString(pk.PublicKey),
		}
	}
	return signal.StoreOneTimePreKeys(userID, keys)
}

// GetPreKeyCount returns number of unused pre-keys
func (s *Service) GetPreKeyCount(userID uint) (int64, error) {
	return signal.GetPreKeyCount(userID)
}

// SendMessage stores an encrypted message payload
// The server cannot decrypt this - it only relays the ciphertext
func (s *Service) SendMessage(senderID, recipientID uint, msg *MessagePayload) (*models.Message, error) {
	// Verify friendship
	var friendship models.Friendship
	if err := database.DB.
		Where("user_id = ? AND friend_id = ?", senderID, recipientID).
		First(&friendship).Error; err != nil {
		return nil, ErrNotFriends
	}

	// Get or create conversation
	conv, err := s.getOrCreateConversation(senderID, recipientID)
	if err != nil {
		return nil, err
	}

	// Get next message number
	var lastMsg models.Message
	database.DB.
		Where("sender_id = ? AND recipient_id = ?", senderID, recipientID).
		Order("message_number DESC").
		First(&lastMsg)

	message := &models.Message{
		SenderID:         senderID,
		RecipientID:      recipientID,
		EncryptedPayload: msg.EncryptedPayload, // Server stores this opaque blob
		Nonce:            msg.Nonce,
		EphemeralKey:     msg.EphemeralKey,
		MessageNumber:    lastMsg.MessageNumber + 1,
	}

	if err := database.DB.Create(message).Error; err != nil {
		return nil, err
	}

	// Update conversation timestamp
	now := time.Now()
	database.DB.Model(conv).Update("last_message_at", now)

	return message, nil
}

// GetMessages retrieves messages for a user (undelivered)
func (s *Service) GetMessages(userID uint, since *time.Time) ([]models.Message, error) {
	var messages []models.Message
	query := database.DB.
		Where("recipient_id = ? AND delivered_at IS NULL", userID).
		Order("created_at ASC")

	if since != nil {
		query = query.Where("created_at > ?", since)
	}

	err := query.Find(&messages).Error
	return messages, err
}

// MarkDelivered marks messages as delivered
func (s *Service) MarkDelivered(messageIDs []uint) error {
	now := time.Now()
	return database.DB.
		Model(&models.Message{}).
		Where("id IN ?", messageIDs).
		Update("delivered_at", now).Error
}

// MarkRead marks messages as read
func (s *Service) MarkRead(messageIDs []uint) error {
	now := time.Now()
	return database.DB.
		Model(&models.Message{}).
		Where("id IN ?", messageIDs).
		Update("read_at", now).Error
}

// GetConversations retrieves a user's conversations
func (s *Service) GetConversations(userID uint) ([]ConversationSummary, error) {
	var conversations []models.Conversation
	err := database.DB.
		Where("user1_id = ? OR user2_id = ?", userID, userID).
		Order("last_message_at DESC").
		Find(&conversations).Error

	if err != nil {
		return nil, err
	}

	var summaries []ConversationSummary
	for _, conv := range conversations {
		otherUserID := conv.User1ID
		if otherUserID == userID {
			otherUserID = conv.User2ID
		}

		var otherUser models.User
		database.DB.First(&otherUser, otherUserID)

		// Count unread messages
		var unreadCount int64
		database.DB.Model(&models.Message{}).
			Where("recipient_id = ? AND sender_id = ? AND read_at IS NULL", userID, otherUserID).
			Count(&unreadCount)

		summaries = append(summaries, ConversationSummary{
			ConversationID: conv.ID,
			OtherUserID:    otherUserID,
			OtherUsername:  otherUser.Username,
			LastMessageAt:  conv.LastMessageAt,
			UnreadCount:    int(unreadCount),
		})
	}

	return summaries, nil
}

func (s *Service) getOrCreateConversation(user1ID, user2ID uint) (*models.Conversation, error) {
	// Ensure consistent ordering
	if user1ID > user2ID {
		user1ID, user2ID = user2ID, user1ID
	}

	var conv models.Conversation
	err := database.DB.
		Where("user1_id = ? AND user2_id = ?", user1ID, user2ID).
		FirstOrCreate(&conv, models.Conversation{
			User1ID: user1ID,
			User2ID: user2ID,
		}).Error

	return &conv, err
}

// Types
type PreKeyUpload struct {
	KeyID     uint32 `json:"key_id"`
	PublicKey []byte `json:"public_key"`
}

// MessagePayload is the encrypted message from client
// The server stores this without being able to decrypt
type MessagePayload struct {
	EncryptedPayload []byte `json:"encrypted_payload"` // Signal-encrypted ciphertext
	Nonce            []byte `json:"nonce"`
	EphemeralKey     []byte `json:"ephemeral_key,omitempty"` // For pre-key messages
}

type ConversationSummary struct {
	ConversationID uint       `json:"conversation_id"`
	OtherUserID    uint       `json:"other_user_id"`
	OtherUsername  string     `json:"other_username"`
	LastMessageAt  *time.Time `json:"last_message_at,omitempty"`
	UnreadCount    int        `json:"unread_count"`
}
