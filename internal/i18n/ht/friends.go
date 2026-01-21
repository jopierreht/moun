package ht

import "moun/internal/i18n"

func init() {
	i18n.Register(i18n.LangCreole, map[string]string{
		"friends.not_friends":      "Itilizatè yo pa zanmi",
		"friends.already_friends":  "Nou deja zanmi",
		"friends.recommendations":  "Rekòmandasyon zanmi yo jwenn",
	})
}

