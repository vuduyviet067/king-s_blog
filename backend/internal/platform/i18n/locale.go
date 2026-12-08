// Package i18n defines the supported content locales.
package i18n

// Locale is a content language.
type Locale string

const (
	VI Locale = "vi"
	EN Locale = "en"
)

// Default is used when no locale is specified.
const Default = VI

// All lists every supported locale in display order.
var All = []Locale{VI, EN}

// Parse returns the locale for s, or false when unsupported.
func Parse(s string) (Locale, bool) {
	switch Locale(s) {
	case VI, EN:
		return Locale(s), true
	default:
		return "", false
	}
}
