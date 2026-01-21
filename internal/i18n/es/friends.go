package es

import "moun/internal/i18n"

func init() {
	i18n.Register(i18n.LangSpanish, map[string]string{
		"friends.not_friends":      "Los usuarios no son amigos",
		"friends.already_friends":  "Ya son amigos",
		"friends.recommendations":  "Recomendaciones de amigos obtenidas",
	})
}

