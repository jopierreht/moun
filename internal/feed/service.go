package feed

import (
	"errors"
	"time"

	"moun/internal/config"
	"moun/internal/database"
	"moun/internal/models"
)

var (
	ErrPostQuotaExceeded = errors.New("daily post quota exceeded")
	ErrPostNotFound      = errors.New("post not found")
	ErrNotAuthorized     = errors.New("not authorized to perform this action")
)

type Service struct {
	cfg *config.AuthConfig
}

func NewService(cfg *config.AuthConfig) *Service {
	return &Service{cfg: cfg}
}

// CreatePost creates a new post if quota allows
func (s *Service) CreatePost(userID uint, content string) (*models.Post, error) {
	// Check daily quota
	if err := s.checkQuota(userID); err != nil {
		return nil, err
	}

	post := &models.Post{
		AuthorID:   userID,
		Content:    content,
		Visibility: models.VisibilityFriendsOnly,
	}

	if err := database.DB.Create(post).Error; err != nil {
		return nil, err
	}

	// Update quota
	if err := s.incrementQuota(userID); err != nil {
		return nil, err
	}

	return post, nil
}

// GetFeed retrieves posts from friends
func (s *Service) GetFeed(userID uint, limit, offset int) ([]PostWithAuthor, error) {
	var posts []models.Post

	// Get friend IDs
	friendSubQuery := database.DB.
		Table("friendships").
		Select("friend_id").
		Where("user_id = ?", userID)

	err := database.DB.
		Where("author_id IN (?) OR author_id = ?", friendSubQuery, userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&posts).Error

	if err != nil {
		return nil, err
	}

	// Enrich with author info
	var result []PostWithAuthor
	for _, post := range posts {
		var author models.User
		database.DB.First(&author, post.AuthorID)

		result = append(result, PostWithAuthor{
			Post:           post,
			AuthorUsername: author.Username,
		})
	}

	return result, nil
}

// GetUserPosts retrieves posts by a specific user
func (s *Service) GetUserPosts(userID, viewerID uint, limit, offset int) ([]PostWithAuthor, error) {
	// Check if viewer can see posts (must be friends or self)
	if userID != viewerID {
		var friendship models.Friendship
		if err := database.DB.
			Where("user_id = ? AND friend_id = ?", viewerID, userID).
			First(&friendship).Error; err != nil {
			return nil, ErrNotAuthorized
		}
	}

	var posts []models.Post
	err := database.DB.
		Where("author_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&posts).Error

	if err != nil {
		return nil, err
	}

	var author models.User
	database.DB.First(&author, userID)

	var result []PostWithAuthor
	for _, post := range posts {
		result = append(result, PostWithAuthor{
			Post:           post,
			AuthorUsername: author.Username,
		})
	}

	return result, nil
}

// DeletePost removes a post (author only)
func (s *Service) DeletePost(postID, userID uint) error {
	var post models.Post
	if err := database.DB.First(&post, postID).Error; err != nil {
		return ErrPostNotFound
	}

	if post.AuthorID != userID {
		return ErrNotAuthorized
	}

	return database.DB.Delete(&post).Error
}

// GetRemainingQuota returns how many posts user can create today
func (s *Service) GetRemainingQuota(userID uint) (int, error) {
	today := time.Now().Truncate(24 * time.Hour)

	var quota models.PostQuota
	err := database.DB.
		Where("user_id = ? AND date = ?", userID, today).
		First(&quota).Error

	if err != nil {
		// No quota record means full quota available
		return s.cfg.MaxPostsPerDay, nil
	}

	remaining := s.cfg.MaxPostsPerDay - quota.PostCount
	if remaining < 0 {
		remaining = 0
	}

	return remaining, nil
}

func (s *Service) checkQuota(userID uint) error {
	remaining, err := s.GetRemainingQuota(userID)
	if err != nil {
		return err
	}

	if remaining <= 0 {
		return ErrPostQuotaExceeded
	}

	return nil
}

func (s *Service) incrementQuota(userID uint) error {
	today := time.Now().Truncate(24 * time.Hour)

	var quota models.PostQuota
	err := database.DB.
		Where("user_id = ? AND date = ?", userID, today).
		First(&quota).Error

	if err != nil {
		// Create new quota record
		quota = models.PostQuota{
			UserID:    userID,
			Date:      today,
			PostCount: 1,
		}
		return database.DB.Create(&quota).Error
	}

	// Increment existing quota
	return database.DB.Model(&quota).Update("post_count", quota.PostCount+1).Error
}

type PostWithAuthor struct {
	models.Post
	AuthorUsername string `json:"author_username"`
}

