package server

import (
	"encoding/json"
	"net/http"

	"moun/internal/cache"
	"moun/internal/database"
	"moun/internal/i18n"
)

func (s *Server) RegisterRoutes() http.Handler {
	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("/health", s.healthHandler)

	// WebSocket endpoint
	mux.Handle("/ws", s.wsHandler)

	// Auth routes (public)
	mux.HandleFunc("/api/v1/auth/otp/request", s.handleRequestOTP)
	mux.HandleFunc("/api/v1/auth/otp/verify", s.handleVerifyOTP)
	mux.HandleFunc("/api/v1/auth/register", s.handleRegister)
	mux.HandleFunc("/api/v1/auth/login", s.handleLogin)

	// Invite validation (public - for registration flow)
	mux.HandleFunc("/api/v1/invite/validate", s.handleValidateInvite)

	// Protected routes
	mux.HandleFunc("/api/v1/me", s.authMiddleware(s.handleGetMe))

	// Invite routes (protected)
	mux.HandleFunc("/api/v1/invites", s.authMiddleware(s.handleGetMyInvites))
	mux.HandleFunc("/api/v1/invites/tree", s.authMiddleware(s.handleGetInviteTree))
	mux.HandleFunc("/api/v1/friends/recommendations", s.authMiddleware(s.handleGetFriendRecommendations))

	// Messaging routes (protected)
	mux.HandleFunc("/api/v1/keys", s.authMiddleware(s.handleGetPublicKeys))
	mux.HandleFunc("/api/v1/keys/prekeys", s.authMiddleware(s.handleUploadPreKeys))
	mux.HandleFunc("/api/v1/keys/signed", s.authMiddleware(s.handleUploadSignedPreKey))
	mux.HandleFunc("/api/v1/messages", s.authMiddleware(s.handleMessagesRouter))
	mux.HandleFunc("/api/v1/messages/delivered", s.authMiddleware(s.handleMarkDelivered))
	mux.HandleFunc("/api/v1/conversations", s.authMiddleware(s.handleGetConversations))

	// Feed routes (protected)
	mux.HandleFunc("/api/v1/posts", s.authMiddleware(s.handlePostsRouter))
	mux.HandleFunc("/api/v1/feed", s.authMiddleware(s.handleGetFeed))
	mux.HandleFunc("/api/v1/quota", s.authMiddleware(s.handleGetQuota))

	// Middleware chain: CORS -> i18n -> Handler
	return corsMiddleware(i18n.Middleware(mux))
}

// Router for /api/v1/messages to handle GET and POST
func (s *Server) handleMessagesRouter(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.handleGetMessages(w, r)
	case http.MethodPost:
		s.handleSendMessage(w, r)
	default:
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
	}
}

// Router for /api/v1/posts to handle GET, POST, DELETE
func (s *Server) handlePostsRouter(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		s.handleCreatePost(w, r)
	case http.MethodDelete:
		s.handleDeletePost(w, r)
	default:
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
	}
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	health := database.Health()

	// Add Redis health
	redisStatus := "healthy"
	if err := cache.Health(); err != nil {
		redisStatus = "unhealthy: " + err.Error()
	}
	health["redis"] = redisStatus

	// Add WebSocket stats as a separate response struct
	response := map[string]interface{}{
		"database":              health["status"],
		"redis":                 redisStatus,
		"websocket_connections": s.wsHub.GetOnlineCount(),
	}

	json.NewEncoder(w).Encode(response)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Lang, Accept-Language")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
