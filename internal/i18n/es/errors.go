package es

import "moun/internal/i18n"

func init() {
	i18n.Register(i18n.LangSpanish, map[string]string{
		"error.internal":           "Error interno del servidor",
		"error.invalid_request":    "Solicitud inválida",
		"error.method_not_allowed": "Método no permitido",
		"error.not_found":          "No encontrado",
		"error.unauthorized":       "No autorizado",
		"error.forbidden":          "Prohibido",
	})
}

