package en

import "moun/internal/i18n"

func init() {
	i18n.Register(i18n.LangEnglish, map[string]string{
		"feed.post_created":    "Post created successfully",
		"feed.post_deleted":    "Post deleted successfully",
		"feed.post_not_found":  "Post not found",
		"feed.post_not_yours":  "You can only delete your own posts",
		"feed.quota_exceeded":  "Daily post limit reached",
		"feed.content_required": "Post content is required",
		"feed.content_too_long": "Post content is too long (max 500 characters)",
	})
}

