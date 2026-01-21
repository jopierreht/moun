package ht

import "moun/internal/i18n"

func init() {
	i18n.Register(i18n.LangCreole, map[string]string{
		"error.internal":           "Erè entèn sèvè a",
		"error.invalid_request":    "Demann pa valid",
		"error.method_not_allowed": "Metòd pa pèmèt",
		"error.not_found":          "Pa jwenn",
		"error.unauthorized":       "Pa otorize",
		"error.forbidden":          "Entèdi",
	})
}

