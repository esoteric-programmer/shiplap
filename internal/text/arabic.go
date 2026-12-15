package text

import (
	"github.com/esoteric-programmer/weasyprint-go/internal/bidi"
	"github.com/esoteric-programmer/weasyprint-go/internal/fonts"
	"github.com/esoteric-programmer/weasyprint-go/internal/otl"
)

// Joining forms.
const (
	formNone = otl.FormNone
	formIsol = otl.FormIsol
	formFina = otl.FormFina
	formInit = otl.FormInit
	formMedi = otl.FormMedi
)

// lamAlef returns the presentation-form ligature of lam followed by an
// alef, for fonts without GSUB ligatures.
func lamAlef(f *fonts.Font, lamForm uint8, alef rune) uint16 {
	k := 0
	if lamForm == formFina || lamForm == formMedi {
		k = 1
	}
	if cp, ok := bidi.LamAlef[[2]rune{rune(k), alef}]; ok {
		return f.GlyphIndex(cp)
	}
	return 0
}
