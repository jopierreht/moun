package server

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"moun/internal/auth"
	"moun/internal/feed"
	"moun/internal/i18n"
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

// respondErrorT responds with a translated error message
func respondErrorT(w http.ResponseWriter, r *http.Request, status int, key string) {
	msg := i18n.T(r.Context(), key)
	respondJSON(w, status, map[string]string{"error": msg})
}

// respondSuccessT responds with a translated success message
func respondSuccessT(w http.ResponseWriter, r *http.Request, status int, key string, data map[string]interface{}) {
	if data == nil {
		data = make(map[string]interface{})
	}
	data["message"] = i18n.T(r.Context(), key)
	respondJSON(w, status, data)
}

// Auth middleware
func (s *Server) authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			respondErrorT(w, r, http.StatusUnauthorized, "error.unauthorized")
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			respondErrorT(w, r, http.StatusUnauthorized, "auth.token_invalid")
			return
		}

		claims, err := s.authService.ValidateToken(parts[1])
		if err != nil {
			if err == auth.ErrExpiredToken {
				respondErrorT(w, r, http.StatusUnauthorized, "auth.token_expired")
			} else {
				respondErrorT(w, r, http.StatusUnauthorized, "auth.token_invalid")
			}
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
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
		return
	}

	var req struct {
		Phone string `json:"phone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErrorT(w, r, http.StatusBadRequest, "error.invalid_request")
		return
	}

	if req.Phone == "" {
		respondErrorT(w, r, http.StatusBadRequest, "auth.phone_required")
		return
	}

	if err := s.authService.RequestOTP(req.Phone); err != nil {
		respondErrorT(w, r, http.StatusInternalServerError, "error.internal")
		return
	}

	respondSuccessT(w, r, http.StatusOK, "auth.otp_sent", nil)
}

func (s *Server) handleVerifyOTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
		return
	}

	var req struct {
		Phone string `json:"phone"`
		Code  string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErrorT(w, r, http.StatusBadRequest, "error.invalid_request")
		return
	}

	if err := s.authService.VerifyOTP(req.Phone, req.Code); err != nil {
		respondErrorT(w, r, http.StatusUnauthorized, "auth.otp_invalid")
		return
	}

	respondSuccessT(w, r, http.StatusOK, "auth.otp_sent", nil)
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
		return
	}

	var req auth.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErrorT(w, r, http.StatusBadRequest, "error.invalid_request")
		return
	}

	user, token, err := s.authService.Register(&req)
	if err != nil {
		switch err {
		case auth.ErrInvalidInviteCode:
			respondErrorT(w, r, http.StatusBadRequest, "auth.invite_invalid")
		case auth.ErrPhoneAlreadyUsed:
			respondErrorT(w, r, http.StatusBadRequest, "auth.already_registered")
		case auth.ErrUsernameTaken:
			respondErrorT(w, r, http.StatusBadRequest, "auth.username_taken")
		default:
			respondErrorT(w, r, http.StatusInternalServerError, "error.internal")
		}
		return
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"message": i18n.T(r.Context(), "auth.register_success"),
		"user": map[string]interface{}{
			"id":       user.ID,
			"username": user.Username,
		},
		"token": token,
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
		return
	}

	var req struct {
		Phone string `json:"phone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErrorT(w, r, http.StatusBadRequest, "error.invalid_request")
		return
	}

	user, token, err := s.authService.Login(req.Phone)
	if err != nil {
		respondErrorT(w, r, http.StatusUnauthorized, "auth.login_failed")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": i18n.T(r.Context(), "auth.login_success"),
		"user": map[string]interface{}{
			"id":       user.ID,
			"username": user.Username,
		},
		"token": token,
	})
}

func (s *Server) handleGetMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
		return
	}

	userID := getUserIDFromContext(r)
	user, err := s.authService.GetUserByID(userID)
	if err != nil {
		respondErrorT(w, r, http.StatusNotFound, "error.not_found")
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
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
		return
	}

	code := r.URL.Query().Get("code")
	if code == "" {
		respondErrorT(w, r, http.StatusBadRequest, "auth.invite_required")
		return
	}

	inv, err := s.inviteService.ValidateInviteCode(code)
	if err != nil {
		respondErrorT(w, r, http.StatusNotFound, "invite.not_found")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"message":    i18n.T(r.Context(), "invite.valid"),
		"valid":      true,
		"creator_id": inv.CreatorID,
	})
}

func (s *Server) handleGetMyInvites(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
		return
	}

	userID := getUserIDFromContext(r)
	invites, err := s.inviteService.GetUserInvites(userID)
	if err != nil {
		respondErrorT(w, r, http.StatusInternalServerError, "error.internal")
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

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": i18n.T(r.Context(), "invite.fetched"),
		"invites": result,
	})
}

func (s *Server) handleGetInviteTree(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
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
		respondErrorT(w, r, http.StatusInternalServerError, "error.internal")
		return
	}

	respondJSON(w, http.StatusOK, tree)
}

func (s *Server) handleGetFriendRecommendations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
		return
	}

	userID := getUserIDFromContext(r)
	recommendations, err := s.inviteService.GetFriendRecommendations(userID, 10)
	if err != nil {
		respondErrorT(w, r, http.StatusInternalServerError, "error.internal")
		return
	}

	result := make([]map[string]interface{}, 0, len(recommendations))
	for _, user := range recommendations {
		result = append(result, map[string]interface{}{
			"id":       user.ID,
			"username": user.Username,
		})
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"message":         i18n.T(r.Context(), "friends.recommendations"),
		"recommendations": result,
	})
}

// ============ MESSAGING HANDLERS ============

func (s *Server) handleGetPublicKeys(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
		return
	}

	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr == "" {
		respondErrorT(w, r, http.StatusBadRequest, "error.invalid_request")
		return
	}

	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		respondErrorT(w, r, http.StatusBadRequest, "error.invalid_request")
		return
	}

	// Returns Signal Protocol pre-key bundle (public keys only)
	bundle, err := s.messagingService.GetKeyBundle(uint(userID))
	if err != nil {
		respondErrorT(w, r, http.StatusNotFound, "message.keys_not_found")
		return
	}

	respondJSON(w, http.StatusOK, bundle)
}

func (s *Server) handleUploadPreKeys(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
		return
	}

	userID := getUserIDFromContext(r)

	var req struct {
		PreKeys []messaging.PreKeyUpload `json:"pre_keys"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErrorT(w, r, http.StatusBadRequest, "error.invalid_request")
		return
	}

	if err := s.messagingService.UploadPreKeys(userID, req.PreKeys); err != nil {
		respondErrorT(w, r, http.StatusInternalServerError, "error.internal")
		return
	}

	respondSuccessT(w, r, http.StatusOK, "message.prekeys_uploaded", nil)
}

func (s *Server) handleUploadSignedPreKey(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
		return
	}

	userID := getUserIDFromContext(r)

	var req struct {
		KeyID     uint32 `json:"key_id"`
		PublicKey []byte `json:"public_key"`
		Signature []byte `json:"signature"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErrorT(w, r, http.StatusBadRequest, "error.invalid_request")
		return
	}

	if err := s.messagingService.UploadSignedPreKey(userID, req.KeyID, req.PublicKey, req.Signature); err != nil {
		respondErrorT(w, r, http.StatusInternalServerError, "error.internal")
		return
	}

	respondSuccessT(w, r, http.StatusOK, "message.signed_key_uploaded", nil)
}

func (s *Server) handleSendMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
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
		respondErrorT(w, r, http.StatusBadRequest, "error.invalid_request")
		return
	}

	msg, err := s.messagingService.SendMessage(senderID, req.RecipientID, &messaging.MessagePayload{
		EncryptedPayload: req.EncryptedPayload,
		Nonce:            req.Nonce,
		EphemeralKey:     req.EphemeralKey,
	})
	if err != nil {
		if err == messaging.ErrNotFriends {
			respondErrorT(w, r, http.StatusForbidden, "message.not_friends")
		} else {
			respondErrorT(w, r, http.StatusInternalServerError, "error.internal")
		}
		return
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"message":    i18n.T(r.Context(), "message.sent"),
		"message_id": msg.ID,
		"created_at": msg.CreatedAt,
	})
}

func (s *Server) handleGetMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
		return
	}

	userID := getUserIDFromContext(r)
	messages, err := s.messagingService.GetMessages(userID, nil)
	if err != nil {
		respondErrorT(w, r, http.StatusInternalServerError, "error.internal")
		return
	}

	respondJSON(w, http.StatusOK, messages)
}

func (s *Server) handleMarkDelivered(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
		return
	}

	var req struct {
		MessageIDs []uint `json:"message_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErrorT(w, r, http.StatusBadRequest, "error.invalid_request")
		return
	}

	if err := s.messagingService.MarkDelivered(req.MessageIDs); err != nil {
		respondErrorT(w, r, http.StatusInternalServerError, "error.internal")
		return
	}

	respondSuccessT(w, r, http.StatusOK, "message.delivered", nil)
}

func (s *Server) handleGetConversations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
		return
	}

	userID := getUserIDFromContext(r)
	conversations, err := s.messagingService.GetConversations(userID)
	if err != nil {
		respondErrorT(w, r, http.StatusInternalServerError, "error.internal")
		return
	}

	respondJSON(w, http.StatusOK, conversations)
}

// ============ FEED HANDLERS ============

func (s *Server) handleCreatePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
		return
	}

	userID := getUserIDFromContext(r)

	var req struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErrorT(w, r, http.StatusBadRequest, "error.invalid_request")
		return
	}

	if req.Content == "" {
		respondErrorT(w, r, http.StatusBadRequest, "feed.content_required")
		return
	}

	if len(req.Content) > 500 {
		respondErrorT(w, r, http.StatusBadRequest, "feed.content_too_long")
		return
	}

	post, err := s.feedService.CreatePost(userID, req.Content)
	if err != nil {
		if err == feed.ErrPostQuotaExceeded {
			respondErrorT(w, r, http.StatusTooManyRequests, "feed.quota_exceeded")
		} else {
			respondErrorT(w, r, http.StatusInternalServerError, "error.internal")
		}
		return
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"message": i18n.T(r.Context(), "feed.post_created"),
		"post":    post,
	})
}

func (s *Server) handleGetFeed(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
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
		respondErrorT(w, r, http.StatusInternalServerError, "error.internal")
		return
	}

	respondJSON(w, http.StatusOK, posts)
}

func (s *Server) handleDeletePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
		return
	}

	userID := getUserIDFromContext(r)
	postIDStr := r.URL.Query().Get("id")
	if postIDStr == "" {
		respondErrorT(w, r, http.StatusBadRequest, "error.invalid_request")
		return
	}

	postID, err := strconv.ParseUint(postIDStr, 10, 32)
	if err != nil {
		respondErrorT(w, r, http.StatusBadRequest, "error.invalid_request")
		return
	}

	if err := s.feedService.DeletePost(uint(postID), userID); err != nil {
		switch err {
		case feed.ErrPostNotFound:
			respondErrorT(w, r, http.StatusNotFound, "feed.post_not_found")
		case feed.ErrNotAuthorized:
			respondErrorT(w, r, http.StatusForbidden, "feed.post_not_yours")
		default:
			respondErrorT(w, r, http.StatusInternalServerError, "error.internal")
		}
		return
	}

	respondSuccessT(w, r, http.StatusOK, "feed.post_deleted", nil)
}

func (s *Server) handleGetQuota(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondErrorT(w, r, http.StatusMethodNotAllowed, "error.method_not_allowed")
		return
	}

	userID := getUserIDFromContext(r)
	remaining, err := s.feedService.GetRemainingQuota(userID)
	if err != nil {
		respondErrorT(w, r, http.StatusInternalServerError, "error.internal")
		return
	}

	respondJSON(w, http.StatusOK, map[string]int{"remaining_posts": remaining})
}
