package invite

import (
	"errors"

	"moun/internal/auth"
	"moun/internal/config"
	"moun/internal/database"
	"moun/internal/models"
)

var (
	ErrNoInvitesAvailable = errors.New("no available invite codes")
	ErrInviteNotFound     = errors.New("invite code not found")
)

type Service struct {
	cfg *config.AuthConfig
}

func NewService(cfg *config.AuthConfig) *Service {
	return &Service{cfg: cfg}
}

// GetUserInvites returns all invite codes for a user
func (s *Service) GetUserInvites(userID uint) ([]models.InviteCode, error) {
	var invites []models.InviteCode
	err := database.DB.
		Where("creator_id = ?", userID).
		Order("created_at DESC").
		Find(&invites).Error
	return invites, err
}

// GetAvailableInvites returns unused invite codes for a user
func (s *Service) GetAvailableInvites(userID uint) ([]models.InviteCode, error) {
	var invites []models.InviteCode
	err := database.DB.
		Where("creator_id = ? AND used_by_id IS NULL", userID).
		Find(&invites).Error
	return invites, err
}

// ValidateInviteCode checks if an invite code is valid
func (s *Service) ValidateInviteCode(code string) (*models.InviteCode, error) {
	var invite models.InviteCode
	err := database.DB.Where("code = ?", code).First(&invite).Error
	if err != nil {
		return nil, ErrInviteNotFound
	}

	if !invite.IsValid() {
		return nil, auth.ErrInvalidInviteCode
	}

	return &invite, nil
}

// GetInviteTree returns the invitation lineage for a user
func (s *Service) GetInviteTree(userID uint, depth int) ([]InviteNode, error) {
	return s.buildInviteTree(userID, depth, 0)
}

func (s *Service) buildInviteTree(userID uint, maxDepth, currentDepth int) ([]InviteNode, error) {
	if currentDepth >= maxDepth {
		return nil, nil
	}

	// Get users invited by this user
	var invitedUsers []models.User
	err := database.DB.
		Where("invited_by_id = ?", userID).
		Find(&invitedUsers).Error
	if err != nil {
		return nil, err
	}

	var nodes []InviteNode
	for _, user := range invitedUsers {
		children, _ := s.buildInviteTree(user.ID, maxDepth, currentDepth+1)
		nodes = append(nodes, InviteNode{
			UserID:   user.ID,
			Username: user.Username,
			Depth:    currentDepth + 1,
			Children: children,
		})
	}

	return nodes, nil
}

// GetFriendRecommendations suggests friends based on invite graph
func (s *Service) GetFriendRecommendations(userID uint, limit int) ([]models.User, error) {
	// Get friends of friends who aren't already friends
	var recommendations []models.User

	subQuery := database.DB.
		Table("friendships").
		Select("friend_id").
		Where("user_id = ?", userID)

	err := database.DB.
		Table("users").
		Joins("JOIN friendships f1 ON users.id = f1.friend_id").
		Joins("JOIN friendships f2 ON f1.user_id = f2.friend_id").
		Where("f2.user_id = ?", userID).
		Where("users.id != ?", userID).
		Where("users.id NOT IN (?)", subQuery).
		Group("users.id").
		Limit(limit).
		Find(&recommendations).Error

	return recommendations, err
}

type InviteNode struct {
	UserID   uint         `json:"user_id"`
	Username string       `json:"username"`
	Depth    int          `json:"depth"`
	Children []InviteNode `json:"children,omitempty"`
}

// CreateSeedInvites creates initial invite codes (for bootstrapping)
func CreateSeedInvites(count int, cfg *config.AuthConfig) ([]string, error) {
	var codes []string
	for i := 0; i < count; i++ {
		code, err := auth.GenerateInviteCode(cfg.InviteCodeLen)
		if err != nil {
			return nil, err
		}

		// nil CreatorID means system-generated bootstrap code
		invite := &models.InviteCode{
			Code:      code,
			CreatorID: nil,
		}

		if err := database.DB.Create(invite).Error; err != nil {
			return nil, err
		}

		codes = append(codes, code)
	}
	return codes, nil
}

