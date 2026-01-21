package ht

import "moun/internal/i18n"

func init() {
	i18n.Register(i18n.LangCreole, map[string]string{
		"invite.valid":      "Kòd envitasyon valid",
		"invite.not_found":  "Pa jwenn kòd envitasyon",
		"invite.no_invites": "Ou pa gen kòd envitasyon disponib",
		"invite.fetched":    "Kòd envitasyon yo jwenn",
	})
}

