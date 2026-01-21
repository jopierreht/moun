// Package i18n provides lightweight internationalization support.
package i18n

import (
	"context"
	"strings"
	"sync"
)

// Language codes (ISO 639-1)
const (
	LangEnglish = "en"
	LangSpanish = "es"
	LangCreole  = "ht" // Haitian Creole
)

// DefaultLang is the fallback language
const DefaultLang = LangEnglish

// SupportedLangs lists all available languages
var SupportedLangs = []string{LangEnglish, LangSpanish, LangCreole}

// messages stores all translations
var (
	messages = make(map[string]map[string]string)
	mu       sync.RWMutex
)

// Context key for language
type langKeyType struct{}

var langKey = langKeyType{}

// Register adds translations for a language
// Called by each language package's init() function
func Register(lang string, translations map[string]string) {
	mu.Lock()
	defer mu.Unlock()

	if messages[lang] == nil {
		messages[lang] = make(map[string]string)
	}

	for key, value := range translations {
		messages[lang][key] = value
	}
}

// WithLang adds language to context
func WithLang(ctx context.Context, lang string) context.Context {
	return context.WithValue(ctx, langKey, lang)
}

// GetLang retrieves language from context
func GetLang(ctx context.Context) string {
	if lang, ok := ctx.Value(langKey).(string); ok {
		return lang
	}
	return DefaultLang
}

// ParseAcceptLanguage extracts the best language from Accept-Language header
func ParseAcceptLanguage(header string) string {
	if header == "" {
		return DefaultLang
	}

	parts := strings.Split(header, ",")
	for _, part := range parts {
		lang := strings.TrimSpace(strings.Split(part, ";")[0])
		lang = strings.ToLower(strings.Split(lang, "-")[0])

		if IsSupported(lang) {
			return lang
		}
	}

	return DefaultLang
}

// IsSupported checks if a language code is supported
func IsSupported(lang string) bool {
	for _, l := range SupportedLangs {
		if l == lang {
			return true
		}
	}
	return false
}

// T translates a key using the language from context
func T(ctx context.Context, key string) string {
	return Translate(GetLang(ctx), key)
}

// Translate returns the translation for a key in a specific language
func Translate(lang, key string) string {
	mu.RLock()
	defer mu.RUnlock()

	// Try requested language
	if translations, ok := messages[lang]; ok {
		if msg, ok := translations[key]; ok {
			return msg
		}
	}

	// Fallback to English
	if lang != LangEnglish {
		if translations, ok := messages[LangEnglish]; ok {
			if msg, ok := translations[key]; ok {
				return msg
			}
		}
	}

	// Return key if not found
	return key
}

// GetLanguageName returns the native name of a language
func GetLanguageName(code string) string {
	names := map[string]string{
		LangEnglish: "English",
		LangSpanish: "Español",
		LangCreole:  "Kreyòl Ayisyen",
	}
	if name, ok := names[code]; ok {
		return name
	}
	return code
}
