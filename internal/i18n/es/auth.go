package es

import "moun/internal/i18n"

func init() {
	i18n.Register(i18n.LangSpanish, map[string]string{
		"auth.otp_sent":           "Código OTP enviado exitosamente",
		"auth.otp_invalid":        "Código OTP inválido o expirado",
		"auth.otp_required":       "Se requiere verificación OTP",
		"auth.phone_required":     "Se requiere número de teléfono",
		"auth.phone_invalid":      "Formato de teléfono inválido",
		"auth.username_required":  "Se requiere nombre de usuario",
		"auth.username_taken":     "El nombre de usuario ya está en uso",
		"auth.username_invalid":   "El usuario debe tener 3-30 caracteres alfanuméricos",
		"auth.invite_required":    "Se requiere código de invitación",
		"auth.invite_invalid":     "Código de invitación inválido o expirado",
		"auth.invite_used":        "El código de invitación ya fue usado",
		"auth.login_success":      "Inicio de sesión exitoso",
		"auth.login_failed":       "Credenciales inválidas",
		"auth.register_success":   "Registro exitoso",
		"auth.token_invalid":      "Token inválido",
		"auth.token_expired":      "El token ha expirado",
		"auth.already_registered": "El número de teléfono ya está registrado",
	})
}

