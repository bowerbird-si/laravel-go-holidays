// Provenance: translation store and bundled locale lookup ported from
// azuyalabs/yasumi 2.13.0 (commit d2fa2136388e068b9501fb0a55ffcb11293af468), MIT License.
// Upstream files: src/Yasumi/Translations.php, src/Yasumi/TranslationsInterface.php.

package holidays

import (
	"maps"
	"slices"
	"sync"
)

// TranslationsProvider supplies localized names for holiday keys.
//
// PHP equivalent: Yasumi\TranslationsInterface.
type TranslationsProvider interface {
	// Translation returns the translation for key in locale, or ("", false) when absent.
	Translation(key, locale string) (string, bool)
	// Translations returns all available locale->name mappings for key.
	Translations(key string) map[string]string
}

// Translations stores holiday name translations indexed by holiday key and locale.
//
// PHP equivalent: Yasumi\Translations.
type Translations struct {
	mu               sync.RWMutex
	availableLocales map[string]struct{}
	data             map[string]map[string]string
}

// NewTranslations returns a new empty [Translations] store validated against
// availableLocales. If availableLocales is empty, all built-in Yasumi locales
// are allowed.
//
// PHP equivalent: new Yasumi\Translations($availableLocales).
func NewTranslations(availableLocales []string) *Translations {
	allowed := make(map[string]struct{}, len(availableLocales))
	if len(availableLocales) == 0 {
		maps.Copy(allowed, availableLocalesSet)
	} else {
		for _, loc := range availableLocales {
			allowed[loc] = struct{}{}
		}
	}
	return &Translations{
		availableLocales: allowed,
		data:             make(map[string]map[string]string),
	}
}

type readOnlyTranslations struct {
	inner *Translations
}

func (r readOnlyTranslations) Translation(key, locale string) (string, bool) {
	return r.inner.Translation(key, locale)
}

func (r readOnlyTranslations) Translations(key string) map[string]string {
	return r.inner.Translations(key)
}

var (
	globalTranslationsOnce sync.Once
	globalTranslationsInst TranslationsProvider
)

// GlobalTranslations returns an immutable read-only view of the bundled Yasumi
// translations.
//
// PHP equivalent: Yasumi's global translations loaded from src/Yasumi/data/translations.
func GlobalTranslations() TranslationsProvider {
	globalTranslationsOnce.Do(func() {
		t := NewTranslations(nil)
		for k, v := range globalTranslationsData {
			cp := make(map[string]string, len(v))
			maps.Copy(cp, v)
			t.data[k] = cp
		}
		globalTranslationsInst = readOnlyTranslations{inner: t}
	})
	return globalTranslationsInst
}

// AddTranslation sets the translation for key in locale. Returns
// [ErrUnknownLocale] when locale is not in the store's allowed locales.
//
// PHP equivalent: Translations::addTranslation.
func (t *Translations) AddTranslation(key, locale, translation string) error {
	if t == nil {
		return newError(ErrInvalidArgument, "AddTranslation", "translations store is nil")
	}
	t.mu.Lock()
	defer t.mu.Unlock()

	if _, ok := t.availableLocales[locale]; !ok {
		return newError(ErrUnknownLocale, "AddTranslation", "locale %q is not a valid locale", locale)
	}
	if t.data[key] == nil {
		t.data[key] = make(map[string]string)
	}
	t.data[key][locale] = translation
	return nil
}

// Translation returns the translation for key in locale, if present.
//
// PHP equivalent: Translations::getTranslation.
func (t *Translations) Translation(key, locale string) (string, bool) {
	if t == nil {
		return "", false
	}
	t.mu.RLock()
	defer t.mu.RUnlock()

	byLoc, ok := t.data[key]
	if !ok {
		return "", false
	}
	val, ok := byLoc[locale]
	return val, ok
}

// Translations returns a defensive copy of all translations for key.
//
// PHP equivalent: Translations::getTranslations.
func (t *Translations) Translations(key string) map[string]string {
	if t == nil {
		return nil
	}
	t.mu.RLock()
	defer t.mu.RUnlock()

	byLoc := t.data[key]
	if len(byLoc) == 0 {
		return nil
	}
	cp := make(map[string]string, len(byLoc))
	maps.Copy(cp, byLoc)
	return cp
}

// AvailableLocales returns a copy of all valid Yasumi locale identifiers.
//
// PHP equivalent: Yasumi::getAvailableLocales.
func AvailableLocales() []string {
	return slices.Clone(availableLocalesList)
}

// IsValidLocale reports whether locale is in Yasumi's built-in locale list.
func IsValidLocale(locale string) bool {
	_, ok := availableLocalesSet[locale]
	return ok
}
