package ht

import "moun/internal/i18n"

func init() {
	i18n.Register(i18n.LangCreole, map[string]string{
		"auth.otp_sent":           "Kòd OTP voye avèk siksè",
		"auth.otp_invalid":        "Kòd OTP pa valid oswa ekspire",
		"auth.otp_required":       "Verifikasyon OTP obligatwa",
		"auth.phone_required":     "Nimewo telefòn obligatwa",
		"auth.phone_invalid":      "Fòma nimewo telefòn pa valid",
		"auth.username_required":  "Non itilizatè obligatwa",
		"auth.username_taken":     "Non itilizatè deja pran",
		"auth.username_invalid":   "Non itilizatè dwe 3-30 karaktè alfanimerik",
		"auth.invite_required":    "Kòd envitasyon obligatwa",
		"auth.invite_invalid":     "Kòd envitasyon pa valid oswa ekspire",
		"auth.invite_used":        "Kòd envitasyon deja itilize",
		"auth.login_success":      "Koneksyon reyisi",
		"auth.login_failed":       "Enfòmasyon pa kòrèk",
		"auth.register_success":   "Enskripsyon reyisi",
		"auth.token_invalid":      "Token pa valid",
		"auth.token_expired":      "Token ekspire",
		"auth.already_registered": "Nimewo telefòn deja anrejistre",
	})
}

