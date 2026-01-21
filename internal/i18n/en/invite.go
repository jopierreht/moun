package en

import "moun/internal/i18n"

func init() {
	i18n.Register(i18n.LangEnglish, map[string]string{
		"invite.valid":      "Invite code is valid",
		"invite.not_found":  "Invite code not found",
		"invite.no_invites": "You have no available invite codes",
		"invite.fetched":    "Invite codes fetched successfully",
	})
}

