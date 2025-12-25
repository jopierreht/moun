package models

import (
	"time"

	"gorm.io/gorm"
)

// Post represents a text post in the feed
type Post struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Author of the post
	AuthorID uint `gorm:"index;not null" json:"author_id"`
	Author   User `gorm:"foreignKey:AuthorID" json:"-"`

	// Post content (text only for MVP)
	Content string `gorm:"type:text;not null" json:"content"`

	// Visibility (friends_only for MVP)
	Visibility PostVisibility `gorm:"type:varchar(20);default:'friends_only'" json:"visibility"`
}

type PostVisibility string

const (
	VisibilityFriendsOnly PostVisibility = "friends_only"
	VisibilityPublic      PostVisibility = "public"
)

// PostQuota tracks daily post counts for rate limiting
type PostQuota struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"uniqueIndex:idx_user_date;not null" json:"user_id"`
	User      User      `gorm:"foreignKey:UserID" json:"-"`
	Date      time.Time `gorm:"uniqueIndex:idx_user_date;type:date;not null" json:"date"`
	PostCount int       `gorm:"default:0" json:"post_count"`
}

