package ht

import "moun/internal/i18n"

func init() {
	i18n.Register(i18n.LangCreole, map[string]string{
		"feed.post_created":    "Piblikasyon kreye avèk siksè",
		"feed.post_deleted":    "Piblikasyon efase avèk siksè",
		"feed.post_not_found":  "Pa jwenn piblikasyon",
		"feed.post_not_yours":  "Ou kapab efase sèlman pwòp piblikasyon ou",
		"feed.quota_exceeded":  "Limit piblikasyon chak jou rive",
		"feed.content_required": "Kontni piblikasyon obligatwa",
		"feed.content_too_long": "Kontni twò long (maks 500 karaktè)",
	})
}

