package lang

import (
	"sync"
	"sync/atomic"

	"github.com/jeandeaual/go-locale"
	"golang.org/x/text/language"

	"fyne.io/fyne/v2"
)

// SystemLocale returns the primary locale on the current system.
// This may refer to a language that Fyne does not have translations for.
func SystemLocale() fyne.Locale {
	loc, err := locale.GetLocale()
	if err != nil {
		fyne.LogError("Failed to look up user locale", err)
	}
	if len(loc) < 2 {
		loc = "en"
	}

	tag, err := language.Parse(loc)
	if err != nil {
		fyne.LogError("Error parsing user locale "+loc, err)
	}
	return localeFromTag(tag)
}

var (
	localeOverride atomic.Pointer[fyne.Locale]
	systemLocale   = sync.OnceValue(SystemLocale)
)

// CurrentLocale returns the locale that Fyne uses for translations and for language specific text shapes.
// It is the one set by SetLocale, or the primary system locale if there is none.
//
// Since: 2.9
func CurrentLocale() fyne.Locale {
	if l := localeOverride.Load(); l != nil {
		return *l
	}
	return systemLocale()
}

// SetLocale makes the application use l instead of the system locale, for translations and for the
// language specific glyph forms of fonts, such as the Serbian italic Cyrillic letters.
// An empty locale goes back to the system locale.
// Widgets that are already showing text need a Refresh to pick up the change.
//
// Since: 2.9
func SetLocale(l fyne.Locale) {
	if l == "" {
		localeOverride.Store(nil)
		updateLocalizer()
		return
	}

	localeOverride.Store(&l)
	setupLang(l.LanguageString())
}

func closestSupportedLocale(locs []string) fyne.Locale {
	matcher := language.NewMatcher(translated)

	tags := make([]language.Tag, len(locs))
	for i, loc := range locs {
		tag, err := language.Parse(loc)
		if err != nil && loc != "C" {
			fyne.LogError("Error parsing user locale "+loc, err)
		}
		tags[i] = tag
	}
	best, _, conf := matcher.Match(tags...)
	// When confidence is No the matcher may pick a language that shares only a script
	// (for example Serbian Cyrillic resolving to Russian). Prefer the default fallback
	// in that case rather than presenting an unrelated language.
	if conf == language.No && len(translated) > 0 {
		best = translated[0]
	}
	return localeFromTag(best)
}

func localeFromTag(in language.Tag) fyne.Locale {
	b, s, r := in.Raw()
	ret := b.String()

	if r.String() != "ZZ" {
		ret += "-" + r.String()

		if s.String() != "Zzzz" {
			ret += "-" + s.String()
		}
	}

	return fyne.Locale(ret)
}
