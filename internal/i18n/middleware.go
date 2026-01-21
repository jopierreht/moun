package i18n

import (
	"net/http"
)

// Middleware adds language detection to requests
// Priority: X-Lang header > Accept-Language header > Default
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lang := DefaultLang

		// Check custom X-Lang header first (allows explicit override)
		if xLang := r.Header.Get("X-Lang"); xLang != "" {
			if IsSupported(xLang) {
				lang = xLang
			}
		} else {
			// Parse Accept-Language header
			lang = ParseAcceptLanguage(r.Header.Get("Accept-Language"))
		}

		// Add language to context
		ctx := WithLang(r.Context(), lang)

		// Set Content-Language response header
		w.Header().Set("Content-Language", lang)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

