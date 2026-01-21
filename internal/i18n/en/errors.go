package en

import "moun/internal/i18n"

func init() {
	i18n.Register(i18n.LangEnglish, map[string]string{
		"error.internal":           "Internal server error",
		"error.invalid_request":    "Invalid request body",
		"error.method_not_allowed": "Method not allowed",
		"error.not_found":          "Not found",
		"error.unauthorized":       "Unauthorized",
		"error.forbidden":          "Forbidden",
	})
}

