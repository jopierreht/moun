package es

import "moun/internal/i18n"

func init() {
	i18n.Register(i18n.LangSpanish, map[string]string{
		"message.sent":              "Mensaje enviado exitosamente",
		"message.not_friends":       "Solo puedes enviar mensajes a amigos",
		"message.keys_not_found":    "Claves de cifrado del usuario no encontradas",
		"message.prekeys_uploaded":  "Pre-claves subidas exitosamente",
		"message.signed_key_uploaded": "Pre-clave firmada subida exitosamente",
		"message.delivered":         "Mensajes marcados como entregados",
	})
}

