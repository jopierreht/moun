package en

import "moun/internal/i18n"

func init() {
	i18n.Register(i18n.LangEnglish, map[string]string{
		"auth.otp_sent":           "OTP sent successfully",
		"auth.otp_invalid":        "Invalid or expired OTP",
		"auth.otp_required":       "OTP verification required",
		"auth.phone_required":     "Phone number is required",
		"auth.phone_invalid":      "Invalid phone number format",
		"auth.username_required":  "Username is required",
		"auth.username_taken":     "Username is already taken",
		"auth.username_invalid":   "Username must be 3-30 characters, alphanumeric",
		"auth.invite_required":    "Invite code is required",
		"auth.invite_invalid":     "Invalid or expired invite code",
		"auth.invite_used":        "Invite code has already been used",
		"auth.login_success":      "Login successful",
		"auth.login_failed":       "Invalid credentials",
		"auth.register_success":   "Registration successful",
		"auth.token_invalid":      "Invalid token",
		"auth.token_expired":      "Token has expired",
		"auth.already_registered": "Phone number is already registered",
	})
}

