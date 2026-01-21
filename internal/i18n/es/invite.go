package es

import "moun/internal/i18n"

func init() {
	i18n.Register(i18n.LangSpanish, map[string]string{
		"invite.valid":      "Código de invitación válido",
		"invite.not_found":  "Código de invitación no encontrado",
		"invite.no_invites": "No tienes códigos de invitación disponibles",
		"invite.fetched":    "Códigos de invitación obtenidos",
	})
}

