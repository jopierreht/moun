package server

import (
	"context"
	"net/http"
)

// contextKey is a custom type to avoid context key collisions
type contextKey string

const (
	userIDKey   contextKey = "userID"
	usernameKey contextKey = "username"
)

// setUserContext adds user information to the request context
func setUserContext(r *http.Request, userID uint, username string) *http.Request {
	ctx := r.Context()
	ctx = context.WithValue(ctx, userIDKey, userID)
	ctx = context.WithValue(ctx, usernameKey, username)
	return r.WithContext(ctx)
}

// getUserIDFromContext retrieves the user ID from the request context
func getUserIDFromContext(r *http.Request) uint {
	if id, ok := r.Context().Value(userIDKey).(uint); ok {
		return id
	}
	return 0
}

// getUsernameFromContext retrieves the username from the request context
func getUsernameFromContext(r *http.Request) string {
	if username, ok := r.Context().Value(usernameKey).(string); ok {
		return username
	}
	return ""
}

