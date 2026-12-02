//go:build test

package painter

import (
	"testing"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/language"
	"github.com/stretchr/testify/assert"
	"golang.org/x/image/math/fixed"

	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
)

// glyphIDs shapes s in the bundled italic font for the given language.
func glyphIDs(t *testing.T, s string, l language.Language) []uint32 {
	t.Helper()
	face := loadMeasureFont(theme.DefaultTextItalicFont())
	if face == nil {
		t.Fatal("failed to load bundled italic font")
	}

	orig := shapingLanguage
	shapingLanguage = func() language.Language { return l }
	defer func() { shapingLanguage = orig }()

	shaped := shapeString(fixedFontMap{face: face}, s, fixed.I(16))
	var ids []uint32
	for _, step := range shaped.steps {
		for _, g := range step.out.Glyphs {
			ids = append(ids, uint32(g.GlyphID))
		}
	}
	return ids
}

// Serbian and Russian write the italic of б г д п т differently, which the font selects with its locl feature.
func TestShapeString_UsesLanguageForLocalizedForms(t *testing.T) {
	const text = "бгдпт"
	serbian := glyphIDs(t, text, language.NewLanguage("sr"))
	russian := glyphIDs(t, text, language.NewLanguage("ru"))
	none := glyphIDs(t, text, "")

	assert.Len(t, serbian, 5)
	assert.NotEqual(t, russian, serbian)
	assert.Equal(t, none, russian)
}

func TestShapeString_FollowsSetLocale(t *testing.T) {
	defer lang.SetLocale("")
	face := loadMeasureFont(theme.DefaultTextItalicFont())
	faces := &dynamicFontMap{faces: []*font.Face{face}, fixed: 1}
	ids := func() []uint32 {
		var out []uint32
		for _, step := range shapeString(faces, "бгдпт", fixed.I(16)).steps {
			for _, g := range step.out.Glyphs {
				out = append(out, uint32(g.GlyphID))
			}
		}
		return out
	}

	lang.SetLocale("ru")
	russian := ids()
	lang.SetLocale("sr-Cyrl")
	assert.NotEqual(t, russian, ids()) // the cached russian shape must not be reused
}
