package ht

import "moun/internal/i18n"

func init() {
	i18n.Register(i18n.LangCreole, map[string]string{
		"message.sent":              "Mesaj voye avèk siksè",
		"message.not_friends":       "Ou kapab voye mesaj sèlman bay zanmi",
		"message.keys_not_found":    "Pa jwenn kle chifre itilizatè a",
		"message.prekeys_uploaded":  "Pre-kle yo telechaje avèk siksè",
		"message.signed_key_uploaded": "Pre-kle siyen telechaje avèk siksè",
		"message.delivered":         "Mesaj yo make kòm livre",
	})
}

