package es

import "moun/internal/i18n"

func init() {
	i18n.Register(i18n.LangSpanish, map[string]string{
		"feed.post_created":    "Publicación creada exitosamente",
		"feed.post_deleted":    "Publicación eliminada exitosamente",
		"feed.post_not_found":  "Publicación no encontrada",
		"feed.post_not_yours":  "Solo puedes eliminar tus propias publicaciones",
		"feed.quota_exceeded":  "Límite diario de publicaciones alcanzado",
		"feed.content_required": "Se requiere contenido de la publicación",
		"feed.content_too_long": "El contenido es muy largo (máx 500 caracteres)",
	})
}

