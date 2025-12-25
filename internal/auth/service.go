package auth

import (
	"errors"
	"time"

	"moun/internal/common"
	"moun/internal/config"
	"moun/internal/database"
	"moun/internal/models"
)

var (
	ErrInvalidInviteCode = errors.New("invalid or expired invite code")
	ErrPhoneAlreadyUsed  = errors.New("phone number already registered")
	ErrUsernameTaken     = errors.New("username already taken")
	ErrInvalidOTP        = errors.New("invalid or expired OTP")
	ErrMaxOTPAttempts    = errors.New("maximum OTP attempts exceeded")
	ErrUserNotFound      = errors.New("user not found")
)

type Service struct {
	cfg          *config.AuthConfig
	tokenService *TokenService
}

func NewService(cfg *config.AuthConfig) *Service {
	return &Service{
		cfg:          cfg,
		tokenService: NewTokenService(cfg.JWTSecret, cfg.TokenExpiry),
	}
}

// RequestOTP initiates phone verification
func (s *Service) RequestOTP(phone string) error {
	phoneHash := HashPhone(phone, s.cfg.PhoneSalt)

	// Generate OTP
	code, err := GenerateOTP(s.cfg.OTPLength)
	if err != nil {
		return err
	}

	// Store hashed OTP
	otp := &models.OTP{
		PhoneHash: phoneHash,
		CodeHash:  HashOTP(code, s.cfg.PhoneSalt),
		ExpiresAt: time.Now().Add(10 * time.Minute),
	}

	if err := database.DB.Create(otp).Error; err != nil {
		return err
	}

	// TODO: Send OTP via SMS provider
	// For development, log the OTP
	common.Log.Info().Str("phone", phone).Str("otp", code).Msg("OTP generated (dev only)")

	return nil
}

// VerifyOTP validates the OTP code
func (s *Service) VerifyOTP(phone, code string) error {
	phoneHash := HashPhone(phone, s.cfg.PhoneSalt)
	codeHash := HashOTP(code, s.cfg.PhoneSalt)

	var otp models.OTP
	err := database.DB.
		Where("phone_hash = ? AND verified = false", phoneHash).
		Order("created_at DESC").
		First(&otp).Error

	if err != nil {
		return ErrInvalidOTP
	}

	// Check attempts
	if otp.Attempts >= models.MaxOTPAttempts {
		return ErrMaxOTPAttempts
	}

	// Increment attempts
	database.DB.Model(&otp).Update("attempts", otp.Attempts+1)

	// Check expiration
	if otp.IsExpired() {
		return ErrInvalidOTP
	}

	// Verify code
	if otp.CodeHash != codeHash {
		return ErrInvalidOTP
	}

	// Mark as verified
	now := time.Now()
	database.DB.Model(&otp).Updates(map[string]interface{}{
		"verified":    true,
		"verified_at": now,
	})

	return nil
}

// Register creates a new user after invite and OTP verification
func (s *Service) Register(req *RegisterRequest) (*models.User, string, error) {
	// Validate invite code
	var invite models.InviteCode
	err := database.DB.Where("code = ?", req.InviteCode).First(&invite).Error
	if err != nil || !invite.IsValid() {
		return nil, "", ErrInvalidInviteCode
	}

	phoneHash := HashPhone(req.Phone, s.cfg.PhoneSalt)

	// Check if phone already registered
	var existingUser models.User
	if database.DB.Where("phone_hash = ?", phoneHash).First(&existingUser).Error == nil {
		return nil, "", ErrPhoneAlreadyUsed
	}

	// Check username availability
	if database.DB.Where("username = ?", req.Username).First(&existingUser).Error == nil {
		return nil, "", ErrUsernameTaken
	}

	// Create user
	user := &models.User{
		Username:          req.Username,
		PhoneHash:         phoneHash,
		IdentityPublicKey: req.IdentityPublicKey,
		InvitedByID:       invite.CreatorID,
	}

	tx := database.DB.Begin()

	if err := tx.Create(user).Error; err != nil {
		tx.Rollback()
		return nil, "", err
	}

	// Mark invite as used
	now := time.Now()
	if err := tx.Model(&invite).Updates(map[string]interface{}{
		"used_by_id": user.ID,
		"used_at":    now,
	}).Error; err != nil {
		tx.Rollback()
		return nil, "", err
	}

	// Auto-friend with inviter (if not a bootstrap code)
	if invite.CreatorID != nil {
		if err := tx.Create(&models.Friendship{
			UserID:   *invite.CreatorID,
			FriendID: user.ID,
		}).Error; err != nil {
			tx.Rollback()
			return nil, "", err
		}
		if err := tx.Create(&models.Friendship{
			UserID:   user.ID,
			FriendID: *invite.CreatorID,
		}).Error; err != nil {
			tx.Rollback()
			return nil, "", err
		}
	}

	// Generate invite codes for new user
	for i := 0; i < s.cfg.InvitesPerUser; i++ {
		code, _ := GenerateInviteCode(s.cfg.InviteCodeLen)
		tx.Create(&models.InviteCode{
			Code:      code,
			CreatorID: &user.ID,
		})
	}

	tx.Commit()

	// Generate token
	token, err := s.tokenService.GenerateToken(user.ID, user.Username)
	if err != nil {
		return nil, "", err
	}

	common.Log.Info().Uint("user_id", user.ID).Str("username", user.Username).Msg("New user registered")

	return user, token, nil
}

// Login authenticates an existing user
func (s *Service) Login(phone string) (*models.User, string, error) {
	phoneHash := HashPhone(phone, s.cfg.PhoneSalt)

	var user models.User
	if err := database.DB.Where("phone_hash = ?", phoneHash).First(&user).Error; err != nil {
		return nil, "", ErrUserNotFound
	}

	token, err := s.tokenService.GenerateToken(user.ID, user.Username)
	if err != nil {
		return nil, "", err
	}

	return &user, token, nil
}

// ValidateToken validates a JWT token
func (s *Service) ValidateToken(token string) (*TokenClaims, error) {
	return s.tokenService.ValidateToken(token)
}

// GetUserByID retrieves a user by ID
func (s *Service) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	if err := database.DB.First(&user, id).Error; err != nil {
		return nil, ErrUserNotFound
	}
	return &user, nil
}

type RegisterRequest struct {
	InviteCode        string `json:"invite_code"`
	Phone             string `json:"phone"`
	Username          string `json:"username"`
	IdentityPublicKey []byte `json:"identity_public_key"`
}

