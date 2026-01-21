package en

import "moun/internal/i18n"

func init() {
	i18n.Register(i18n.LangEnglish, map[string]string{
		"friends.not_friends":      "Users are not friends",
		"friends.already_friends":  "You are already friends",
		"friends.recommendations":  "Friend recommendations fetched",
	})
}

