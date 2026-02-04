# Locale Fallback Chain Guide

## Overview

The i18n system in rhc now supports **locale fallback chains**, following the gettext standard behavior. This means you can configure multiple locales in order of preference, and rhc will automatically try them in sequence until it finds a translation.

## How Locale Fallback Works

### Priority Order

The system checks environment variables in this order (highest to lowest priority):

1. **`LANGUAGE`** - Can contain multiple locales separated by colons
2. **`LC_ALL`** - Overrides all other locale settings
3. **`LC_MESSAGES`** - Specifically for message translations
4. **`LANG`** - General locale setting

### Variant Expansion

Each locale is automatically expanded into variants. For example:

```
pt_BR.UTF-8  →  pt_BR  →  pt
es_ES        →  es_ES  →  es
en_US.UTF-8  →  en_US  →  en
```

This means if you set `LANG=pt_BR.UTF-8` but only have `pt.mo` available, it will automatically fall back to Portuguese.

### Full Example

```bash
LANGUAGE=pt_BR:es LANG=en_US.UTF-8
```

This creates the following fallback chain:

```
pt_BR → pt → es → en_US → en → English (untranslated)
```

rhc will:
1. Look for `locale/pt_BR/LC_MESSAGES/rhc.mo` → not found
2. Look for `locale/pt/LC_MESSAGES/rhc.mo` → found! Use this
3. If pt.mo doesn't have a specific string → use English msgid

## Use Cases

### Use Case 1: Brazilian Portuguese with Spanish Fallback

**Scenario**: You want Brazilian Portuguese, but if not available, use Spanish, then English.

```bash
# Set locale preference
export LANGUAGE=pt_BR:es
export LANG=en_US.UTF-8

# Run rhc
./rhc i18n-demo
```

**Result**:
- If `pt_BR.mo` exists → use Brazilian Portuguese
- Else if `pt.mo` exists → use Portuguese
- Else if `es.mo` exists → use Spanish
- Else → use English

### Use Case 2: Regional Variant with Language Fallback

**Scenario**: You want European Portuguese (`pt_PT`), falling back to generic Portuguese (`pt`).

```bash
export LANG=pt_PT.UTF-8

./rhc i18n-demo
```

**Result**:
- Automatically tries: `pt_PT` → `pt` → English
- Most organizations only provide `pt.mo`, which works for both `pt_PT` and `pt_BR`

### Use Case 3: Multi-Language Support for Multilingual Users

**Scenario**: A user understands Spanish and French, but prefers Spanish.

```bash
export LANGUAGE=es:fr
export LANG=en_US

./rhc i18n-demo
```

**Result**:
- If `es.mo` exists → use Spanish
- Else if `fr.mo` exists → use French
- Else → use English

### Use Case 4: Override for Testing

**Scenario**: You want to test Spanish translations while keeping your system language as English.

```bash
# System language remains English
echo $LANG
# en_US.UTF-8

# Test Spanish translations temporarily
LC_MESSAGES=es ./rhc i18n-demo
```

**Result**:
- Only this command uses Spanish
- System language unchanged

## Implementation Details

### Code: `internal/i18n/init.go`

The `getLocaleChain()` function builds the fallback chain:

```go
func getLocaleChain() []string {
    // Returns: ["pt_BR", "pt", "es", "en_US", "en"]
    // Based on LANGUAGE, LC_ALL, LC_MESSAGES, LANG
}
```

The `Init()` function tries each locale in order:

```go
func Init(localeDir string) error {
    localeChain := getLocaleChain()

    // Try each locale until .mo file found
    for _, locale := range localeChain {
        moFile := localeDir + "/" + locale + "/LC_MESSAGES/rhc.mo"
        if fileExists(moFile) {
            translator = gotext.NewLocale(localeDir, locale)
            return nil
        }
    }

    // No translations found, use English
    translator = nil
    return nil
}
```

### Logging

When debug logging is enabled, you can see the locale chain:

```bash
# Enable debug logging
export LOG_LEVEL=debug

./rhc i18n-demo 2>&1 | grep "locale_chain"
```

Output:
```
Initialized translation system locale=pt locale_chain="pt_BR → pt → es → en_US → en"
```

This shows:
- Which locale was loaded (`locale=pt`)
- The full chain that was attempted (`locale_chain=...`)

## Testing Locale Fallback

### Test 1: Portuguese Variant Fallback

```bash
# Only pt.mo exists, not pt_BR.mo
LANG=pt_BR.UTF-8 ./rhc i18n-demo
```

**Expected**: Uses `pt.mo` automatically (pt_BR → pt fallback)

**Verify**:
```bash
LANG=pt_BR.UTF-8 ./rhc i18n-demo | grep "Bem-vindo"
# Should show: "Bem-vindo ao Red Hat Connector"
```

### Test 2: Language Priority

```bash
# LANGUAGE has higher priority than LANG
LANGUAGE=es LANG=pt ./rhc i18n-demo
```

**Expected**: Uses Spanish (es), not Portuguese (pt)

**Verify**:
```bash
LANGUAGE=es LANG=pt ./rhc i18n-demo | grep "Bienvenido"
# Should show: "Bienvenido a Red Hat Connector"
```

### Test 3: Multiple Locales in LANGUAGE

```bash
# Try French first (not available), then Spanish
LANGUAGE=fr:es LANG=en_US ./rhc i18n-demo
```

**Expected**: Uses Spanish (fr not available)

**Verify**:
```bash
LANGUAGE=fr:es LANG=en_US ./rhc i18n-demo | grep -E "Bienvenue|Bienvenido"
# Should show: "Bienvenido..." (Spanish, not French)
```

### Test 4: Partial Translations

```bash
# Portuguese .mo only has some strings translated
LANG=pt ./rhc i18n-demo
```

**Expected**:
- Translated strings show in Portuguese
- Missing strings show in English

**Verify**:
```bash
LANG=pt ./rhc i18n-demo | head -20
# "Welcome..." → "Bem-vindo..." (translated)
# "Connecting..." → "Connecting..." (not translated, English)
```

## Debugging Locale Issues

### Check Current Locale Settings

```bash
# Show all locale variables
locale

# Show specific variables
echo "LANGUAGE: $LANGUAGE"
echo "LC_ALL: $LC_ALL"
echo "LC_MESSAGES: $LC_MESSAGES"
echo "LANG: $LANG"
```

### Check Available Translations

```bash
# List all .mo files
find ./locale -name "*.mo"

# Example output:
# ./locale/es/LC_MESSAGES/rhc.mo
# ./locale/pt/LC_MESSAGES/rhc.mo
```

### Check Locale Chain

```bash
# Run with debug logging
LANG=pt_BR.UTF-8 ./rhc i18n-demo 2>&1 | grep "locale_chain"
```

### Verify .mo File is Valid

```bash
# Check .po source file
msgfmt --check locale/pt/LC_MESSAGES/rhc.po

# Recompile .mo if needed
msgfmt locale/pt/LC_MESSAGES/rhc.po -o locale/pt/LC_MESSAGES/rhc.mo
```

## Best Practices

### For Users

1. **Use `LANGUAGE` for multiple preferences**:
   ```bash
   export LANGUAGE=pt_BR:es:en
   ```

2. **Use `LANG` for single locale**:
   ```bash
   export LANG=es_ES.UTF-8
   ```

3. **Don't set `LC_ALL` unless necessary** (it overrides everything)

### For Translators

1. **Provide language-level translations** (`pt.po`) rather than regional variants (`pt_BR.po`, `pt_PT.po`)
   - Users can use `LANG=pt_BR` and automatically get `pt.mo`
   - Less maintenance (one file for all variants)

2. **Exception**: When regional variants have significant differences
   - Example: `zh_CN.po` (Simplified Chinese) vs `zh_TW.po` (Traditional Chinese)

### For Developers

1. **Always provide English msgid** (never leave strings empty)
   ```go
   // Good
   i18n.T("Connected successfully")

   // Bad
   i18n.T("")  // Empty string
   ```

2. **Test with missing translations**:
   ```bash
   # Should not crash, should show English
   LANG=fr_FR ./rhc i18n-demo
   ```

3. **Test with partial translations**:
   - Create a .mo with only some strings
   - Verify untranslated strings show English msgid

## Comparison: Before vs After

### Before (Single Locale)

```bash
LANG=pt_BR.UTF-8 ./rhc i18n-demo
# Only checks for pt_BR.mo
# If not found → English
# No fallback to pt.mo
```

### After (Locale Chain)

```bash
LANG=pt_BR.UTF-8 ./rhc i18n-demo
# Checks: pt_BR.mo → pt.mo → English
# Automatic fallback to language variant

LANGUAGE=pt_BR:es LANG=en ./rhc i18n-demo
# Checks: pt_BR.mo → pt.mo → es.mo → en.mo → English
# Full fallback chain
```

## Environment Variable Reference

| Variable | Purpose | Example | Priority |
|----------|---------|---------|----------|
| `LANGUAGE` | Colon-separated locale list | `pt_BR:es:en` | 1 (Highest) |
| `LC_ALL` | Override all locale settings | `es_ES.UTF-8` | 2 |
| `LC_MESSAGES` | Messages/translations only | `es` | 3 |
| `LANG` | General locale setting | `en_US.UTF-8` | 4 (Lowest) |

## Real-World Examples

### Example 1: Red Hat Customer in Brazil

```bash
# System configuration
export LANG=pt_BR.UTF-8
export LANGUAGE=pt_BR:pt:es

# rhc uses Portuguese translations
./rhc i18n-demo
# "Conectando ao Red Hat..."
```

### Example 2: Multilingual Support Team

```bash
# Support engineer understands Spanish and English
export LANGUAGE=es:en
export LANG=en_US.UTF-8

# Prefers Spanish, falls back to English
./rhc i18n-demo
# Uses Spanish if available
```

### Example 3: CI/CD Pipeline (Force English)

```bash
# Always use English in CI/CD for consistency
export LANG=C
./rhc i18n-demo

# Or explicitly:
LANGUAGE= LC_ALL=C ./rhc i18n-demo
```
