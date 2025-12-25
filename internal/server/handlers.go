package server

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"moun/internal/auth"
	"moun/internal/feed"
	"moun/internal/messaging"
)

// Response helpers
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

// Auth middleware
func (s *Server) authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			respondError(w, http.StatusUnauthorized, "missing authorization header")
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			respondError(w, http.StatusUnauthorized, "invalid authorization header")
			return
		}

		claims, err := s.authService.ValidateToken(parts[1])
		if err != nil {
			respondError(w, http.StatusUnauthorized, "invalid token")
			return
		}

		// Add user info to request context
		r = setUserContext(r, claims.UserID, claims.Username)
		next(w, r)
	}
}

// ============ AUTH HANDLERS ============

func (s *Server) handleRequestOTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req struct {
		Phone string `json:"phone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := s.authService.RequestOTP(req.Phone); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to send OTP")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "OTP sent"})
}

func (s *Server) handleVerifyOTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req struct {
		Phone string `json:"phone"`
		Code  string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := s.authService.VerifyOTP(req.Phone, req.Code); err != nil {
		respondError(w, http.StatusUnauthorized, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "OTP verified"})
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req auth.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, token, err := s.authService.Register(&req)
	if err != nil {
		status := http.StatusInternalServerError
		if err == auth.ErrInvalidInviteCode || err == auth.ErrPhoneAlreadyUsed || err == auth.ErrUsernameTaken {
			status = http.StatusBadRequest
		}
		respondError(w, status, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"user": map[string]interface{}{
			"id":       user.ID,
			"username": user.Username,
		},
		"token": token,
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req struct {
		Phone string `json:"phone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, token, err := s.authService.Login(req.Phone)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"user": map[string]interface{}{
			"id":       user.ID,
			"username": user.Username,
		},
		"token": token,
	})
}

func (s *Server) handleGetMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID := getUserIDFromContext(r)
	user, err := s.authService.GetUserByID(userID)
	if err != nil {
		respondError(w, http.StatusNotFound, "user not found")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"id":       user.ID,
		"username": user.Username,
	})
}

// ============ INVITE HANDLERS ============

func (s *Server) handleValidateInvite(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	code := r.URL.Query().Get("code")
	if code == "" {
		respondError(w, http.StatusBadRequest, "missing invite code")
		return
	}

	inv, err := s.inviteService.ValidateInviteCode(code)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"valid":      true,
		"creator_id": inv.CreatorID,
	})
}

func (s *Server) handleGetMyInvites(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID := getUserIDFromContext(r)
	invites, err := s.inviteService.GetUserInvites(userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get invites")
		return
	}

	// Format response
	result := make([]map[string]interface{}, 0, len(invites))
	for _, inv := range invites {
		result = append(result, map[string]interface{}{
			"code":    inv.Code,
			"used":    inv.UsedByID != nil,
			"used_at": inv.UsedAt,
		})
	}

	respondJSON(w, http.StatusOK, result)
}

func (s *Server) handleGetInviteTree(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID := getUserIDFromContext(r)
	depth := 3 // Default depth
	if d := r.URL.Query().Get("depth"); d != "" {
		if parsed, err := strconv.Atoi(d); err == nil && parsed > 0 && parsed <= 5 {
			depth = parsed
		}
	}

	tree, err := s.inviteService.GetInviteTree(userID, depth)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get invite tree")
		return
	}

	respondJSON(w, http.StatusOK, tree)
}

func (s *Server) handleGetFriendRecommendations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID := getUserIDFromContext(r)
	recommendations, err := s.inviteService.GetFriendRecommendations(userID, 10)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get recommendations")
		return
	}

	result := make([]map[string]interface{}, 0, len(recommendations))
	for _, user := range recommendations {
		result = append(result, map[string]interface{}{
			"id":       user.ID,
			"username": user.Username,
		})
	}

	respondJSON(w, http.StatusOK, result)
}

// ============ MESSAGING HANDLERS ============

func (s *Server) handleGetPublicKeys(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr == "" {
		respondError(w, http.StatusBadRequest, "missing user_id")
		return
	}

	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid user_id")
		return
	}

	// Returns Signal Protocol pre-key bundle (public keys only)
	bundle, err := s.messagingService.GetKeyBundle(uint(userID))
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, bundle)
}

func (s *Server) handleUploadPreKeys(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID := getUserIDFromContext(r)

	var req struct {
		PreKeys []messaging.PreKeyUpload `json:"pre_keys"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := s.messagingService.UploadPreKeys(userID, req.PreKeys); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to upload pre-keys")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "pre-keys uploaded"})
}

func (s *Server) handleUploadSignedPreKey(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID := getUserIDFromContext(r)

	var req struct {
		KeyID     uint32 `json:"key_id"`
		PublicKey []byte `json:"public_key"`
		Signature []byte `json:"signature"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := s.messagingService.UploadSignedPreKey(userID, req.KeyID, req.PublicKey, req.Signature); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to upload signed pre-key")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "signed pre-key uploaded"})
}

func (s *Server) handleSendMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	senderID := getUserIDFromContext(r)

	var req struct {
		RecipientID      uint   `json:"recipient_id"`
		EncryptedPayload []byte `json:"encrypted_payload"`
		Nonce            []byte `json:"nonce"`
		EphemeralKey     []byte `json:"ephemeral_key,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	msg, err := s.messagingService.SendMessage(senderID, req.RecipientID, &messaging.MessagePayload{
		EncryptedPayload: req.EncryptedPayload,
		Nonce:            req.Nonce,
		EphemeralKey:     req.EphemeralKey,
	})
	if err != nil {
		status := http.StatusInternalServerError
		if err == messaging.ErrNotFriends {
			status = http.StatusForbidden
		}
		respondError(w, status, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"message_id": msg.ID,
		"created_at": msg.CreatedAt,
	})
}

func (s *Server) handleGetMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID := getUserIDFromContext(r)
	messages, err := s.messagingService.GetMessages(userID, nil)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get messages")
		return
	}

	respondJSON(w, http.StatusOK, messages)
}

func (s *Server) handleMarkDelivered(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req struct {
		MessageIDs []uint `json:"message_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := s.messagingService.MarkDelivered(req.MessageIDs); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to mark messages")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "messages marked as delivered"})
}

func (s *Server) handleGetConversations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID := getUserIDFromContext(r)
	conversations, err := s.messagingService.GetConversations(userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get conversations")
		return
	}

	respondJSON(w, http.StatusOK, conversations)
}

// ============ FEED HANDLERS ============

func (s *Server) handleCreatePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID := getUserIDFromContext(r)

	var req struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Content == "" || len(req.Content) > 5000 {
		respondError(w, http.StatusBadRequest, "content must be 1-5000 characters")
		return
	}

	post, err := s.feedService.CreatePost(userID, req.Content)
	if err != nil {
		status := http.StatusInternalServerError
		if err == feed.ErrPostQuotaExceeded {
			status = http.StatusTooManyRequests
		}
		respondError(w, status, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, post)
}

func (s *Server) handleGetFeed(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID := getUserIDFromContext(r)

	limit := 20
	offset := 0
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}
	if o := r.URL.Query().Get("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	posts, err := s.feedService.GetFeed(userID, limit, offset)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get feed")
		return
	}

	respondJSON(w, http.StatusOK, posts)
}

func (s *Server) handleDeletePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID := getUserIDFromContext(r)
	postIDStr := r.URL.Query().Get("id")
	if postIDStr == "" {
		respondError(w, http.StatusBadRequest, "missing post id")
		return
	}

	postID, err := strconv.ParseUint(postIDStr, 10, 32)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid post id")
		return
	}

	if err := s.feedService.DeletePost(uint(postID), userID); err != nil {
		status := http.StatusInternalServerError
		if err == feed.ErrPostNotFound {
			status = http.StatusNotFound
		} else if err == feed.ErrNotAuthorized {
			status = http.StatusForbidden
		}
		respondError(w, status, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "post deleted"})
}

func (s *Server) handleGetQuota(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID := getUserIDFromContext(r)
	remaining, err := s.feedService.GetRemainingQuota(userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get quota")
		return
	}

	respondJSON(w, http.StatusOK, map[string]int{"remaining_posts": remaining})
}
