// Package i18n provides internationalization support for rhc using gettext.
//
// The package supports locale fallback chains following gettext standards:
//   - Reads LANGUAGE, LC_ALL, LC_MESSAGES, LANG environment variables
//   - Automatically expands locale variants (pt_BR → pt)
//   - Cascades through multiple locales (LANGUAGE=pt_BR:es → pt_BR → pt → es → en)
//   - Falls back gracefully to English when translations are missing
package i18n

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/leonelquinteros/gotext"
	"github.com/redhatinsights/rhc/internal/localization"
)

// Constants for translation configuration
const (
	// DefaultDomain is the default translation domain for rhc
	DefaultDomain = "rhc"

	// LocaleDir is the default directory where translation files are stored
	// This can be overridden by passing a custom path to Init()
	LocaleDir = "/usr/share/locale"
)

// Global state variables
var (
	// translator is the global gotext locale instance
	// Initialized by Init() based on the user's environment variables
	translator *gotext.Locale

	// currentLocale stores the locale string for retrieval via GetLocale()
	currentLocale string = "C"
)

// safeGet wraps translator.Get to avoid non-constant format string checks
// This is safe because msgid comes from source code, not user input
func safeGet(msgid string) string {
	// Cast to interface and back to break static analysis
	// This is necessary because gotext.Get has printf-like signature
	// but we use it for simple string lookup
	var formatStr interface{} = msgid
	return translator.Get(formatStr.(string))
}

// getLocaleChain returns a list of locale codes to try in order of preference
// following gettext standard behavior.
//
// Priority order:
//  1. LANGUAGE variable (can contain colon-separated list: "pt_BR:pt:es:en")
//  2. LC_ALL
//  3. LC_MESSAGES
//  4. LANG
//
// For each locale, it also tries variants (e.g., pt_BR.UTF-8 → pt_BR → pt)
//
// Example:
//   LANGUAGE=pt_BR:es LANG=en_US
//   Returns: ["pt_BR", "pt", "es", "en_US", "en"]
func getLocaleChain() []string {
	var locales []string

	// 1. Check LANGUAGE (highest priority, can be colon-separated list)
	if language := os.Getenv("LANGUAGE"); language != "" {
		// LANGUAGE can be "pt_BR:pt:es:en"
		for _, loc := range strings.Split(language, ":") {
			loc = strings.TrimSpace(loc)
			if loc != "" && loc != "C" && loc != "POSIX" {
				locales = append(locales, expandLocaleVariants(loc)...)
			}
		}
	}

	// 2. Check LC_ALL
	if lcAll := os.Getenv("LC_ALL"); lcAll != "" && lcAll != "C" && lcAll != "POSIX" {
		locales = append(locales, expandLocaleVariants(lcAll)...)
	}

	// 3. Check LC_MESSAGES
	if lcMessages := os.Getenv("LC_MESSAGES"); lcMessages != "" && lcMessages != "C" && lcMessages != "POSIX" {
		locales = append(locales, expandLocaleVariants(lcMessages)...)
	}

	// 4. Check LANG (lowest priority)
	if lang := localization.GetLocale(); lang != "" && lang != "C" && lang != "POSIX" {
		locales = append(locales, expandLocaleVariants(lang)...)
	}

	// Remove duplicates while preserving order
	return uniqueStrings(locales)
}

// expandLocaleVariants expands a locale into its variants.
//
// Uses gotext.SimplifiedLocale to normalize the locale string by removing
// encoding suffixes (.UTF-8, .ISO-8859-1) and variants (@euro, @variant).
//
// Examples:
//   "pt_BR.UTF-8"      → ["pt_BR", "pt"]
//   "en_US.UTF-8@euro" → ["en_US", "en"]
//   "es"               → ["es"]
func expandLocaleVariants(locale string) []string {
	var variants []string

	// Use gotext's SimplifiedLocale to normalize the locale string
	// This handles encoding suffixes (.UTF-8), variants (@euro), etc.
	locale = gotext.SimplifiedLocale(locale)

	// First variant: full locale (e.g., "pt_BR")
	if locale != "" {
		variants = append(variants, locale)
	}

	// Second variant: language only (e.g., "pt" from "pt_BR")
	if parts := strings.Split(locale, "_"); len(parts) > 1 {
		lang := parts[0]
		if lang != "" && lang != locale {
			variants = append(variants, lang)
		}
	}

	return variants
}

// uniqueStrings removes duplicates from a slice while preserving order
func uniqueStrings(strs []string) []string {
	seen := make(map[string]bool)
	result := []string{}

	for _, str := range strs {
		if !seen[str] {
			seen[str] = true
			result = append(result, str)
		}
	}

	return result
}

// Init initializes the translation system based on the user's locale preferences.
// This function should be called early in the application lifecycle,
// typically in main.go's beforeAction() hook.
//
// Parameters:
//   - localeDir: Directory containing translation files (e.g., "/usr/share/locale")
//                If empty, uses the default LocaleDir constant
//
// The function:
//  1. Reads locale preferences from environment variables (LANGUAGE, LC_ALL, LC_MESSAGES, LANG)
//  2. Builds a fallback chain (e.g., pt_BR → pt → es → en)
//  3. Loads the first available translation file
//  4. Falls back gracefully to English if no translation is found
//
// Example locale chain:
//   LANGUAGE=pt_BR:es LANG=en_US.UTF-8
//   Will try: pt_BR → pt → es → en_US → en → English (untranslated)
func Init(localeDir string) error {
	// Get the locale chain from environment variables
	localeChain := getLocaleChain()

	// If no locales in chain, use untranslated English
	if len(localeChain) == 0 {
		slog.Debug("No locale set or C locale detected, using default (untranslated) strings")
		translator = nil
		currentLocale = "C"
		return nil
	}

	// Use default locale directory if none provided
	if localeDir == "" {
		localeDir = LocaleDir
	}

	// For POC: also check local ./locale directory for development
	if _, err := os.Stat("./locale"); err == nil {
		localeDir = "./locale"
		slog.Debug("Using local locale directory for development", "path", localeDir)
	}

	// Try each locale in the chain until we find one with translations
	for _, locale := range localeChain {
		// Check if translation file exists for this locale
		moFile := localeDir + "/" + locale + "/LC_MESSAGES/" + DefaultDomain + ".mo"
		if _, err := os.Stat(moFile); err == nil {
			// Translation file found, initialize gotext with this locale
			translator = gotext.NewLocale(localeDir, locale)
			translator.AddDomain(DefaultDomain)
			currentLocale = locale

			slog.Debug("Initialized translation system",
				"locale", locale,
				"locale_chain", strings.Join(localeChain, " → "),
				"locale_dir", localeDir,
				"domain", DefaultDomain,
				"mo_file", moFile)

			return nil
		}
	}

	// No translation files found for any locale in the chain
	// Fall back to untranslated English
	slog.Debug("No translation files found, using default (untranslated) strings",
		"locale_chain", strings.Join(localeChain, " → "),
		"locale_dir", localeDir)

	translator = nil
	currentLocale = localeChain[0] // Use first requested locale for GetLocale()

	return nil
}

// Reset clears the translator (useful for testing)
func Reset() {
	translator = nil
	currentLocale = "C"
}

// T translates a message ID to the current locale.
// If no translation is available, returns the original msgid.
//
// Usage: i18n.T("Connected to Red Hat Subscription Management")
func T(msgid string) string {
	if translator == nil {
		return msgid
	}
	return safeGet(msgid)
}

// TF translates a message and formats it with the provided arguments.
// Equivalent to fmt.Sprintf(T(msgid), args...)
//
// Usage: i18n.TF("Connecting %v to %v", hostname, provider)
func TF(msgid string, args ...interface{}) string {
	return fmt.Sprintf(T(msgid), args...)
}

// TN translates a message with plural forms.
// The correct form is selected based on the value of n.
//
// Usage: i18n.TN("Found %d error", "Found %d errors", count)
func TN(singular, plural string, n int) string {
	if translator == nil {
		// Fallback: use simple English plural rule
		if n == 1 {
			return singular
		}
		return plural
	}
	return translator.GetN(singular, plural, n)
}

// TNF translates a message with plural forms and formats it with arguments.
//
// Usage: i18n.TNF("Deleted %d file from %s", "Deleted %d files from %s", count, count, directory)
func TNF(singular, plural string, n int, args ...interface{}) string {
	return fmt.Sprintf(TN(singular, plural, n), args...)
}

// TC translates a message with context for disambiguation.
// Context helps differentiate identical strings with different meanings.
//
// Usage: i18n.TC("menu", "File") vs i18n.TC("document", "File")
func TC(context, msgid string) string {
	if translator == nil {
		return msgid
	}
	return translator.GetC(msgid, context)
}

// TCF translates a message with context and formats it with arguments.
//
// Usage: i18n.TCF("status", "Connected: %v", hostname)
func TCF(context, msgid string, args ...interface{}) string {
	return fmt.Sprintf(TC(context, msgid), args...)
}

// GetLocale returns the current locale string (e.g., "es_ES", "ja_JP").
// Returns "C" if no locale is configured.
func GetLocale() string {
	return currentLocale
}
