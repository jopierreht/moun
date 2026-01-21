package en

import "moun/internal/i18n"

func init() {
	i18n.Register(i18n.LangEnglish, map[string]string{
		"message.sent":              "Message sent successfully",
		"message.not_friends":       "You can only message friends",
		"message.keys_not_found":    "User's encryption keys not found",
		"message.prekeys_uploaded":  "Pre-keys uploaded successfully",
		"message.signed_key_uploaded": "Signed pre-key uploaded successfully",
		"message.delivered":         "Messages marked as delivered",
	})
}

