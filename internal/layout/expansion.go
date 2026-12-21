package layout

import (
	"math"

	"github.com/esoteric-programmer/weasyprint-go/internal/css"
)

// Font expansion (pdfTeX's \pdfadjustspacing, as microtype's default).
//
// Justified lines with text-justify: auto share their adjustment between
// the spaces and the glyphs: the glyphs of a line are scaled horizontally
// by the same factor, at most 2% wider or narrower (microtype's default
// stretch and shrink of 20). As in pdfTeX, the adjustment ratio of the
// line applies to the stretch (or shrink) of the spaces and of the
// glyphs together, the glyphs never going beyond their limit; the spaces
// take the rest. Spaces are not scaled, and lines without spaces are not
// justified. CSS Text 3 lets justification use "glyph compression" when
// text-justify is auto; text-justify: inter-word keeps the glyphs, and so
// does Context.NoFontExpansion everywhere.
//
// Line breaking (pretty.go) counts the glyphs' stretch and shrink in the
// adjustment ratio of justified lines, so that lines can be a little
// tighter or looser at no cost to the spaces.

const maxExpansion = 0.02

// expands reports whether the lines of the paragraph expand their glyphs.
func (it *lineIterator) expands() bool {
	st := it.src.Style
	return !it.c.NoFontExpansion && st.Kw(css.PTextAlignAll) == "justify" && st.Kw(css.PTextJustify) == "auto"
}

// expansionCapacity returns how much the glyphs of a line of the given
// width with spaces stretchable spaces can stretch or shrink.
func (it *lineIterator) expansionCapacity(width float64, spaces int) float64 {
	if spaces <= 0 || !it.expands() {
		return 0
	}
	// The glyphs: the line without its spaces (a quarter em each).
	g := width - float64(spaces)*it.src.Style.FontSize()/4
	return math.Max(g, 0) * maxExpansion
}

// expandLine scales the glyphs of a line to be justified by extra (with
// n spaces) and returns the width they add.
func (it *lineIterator) expandLine(line *Box, extra float64, n int) float64 {
	if !it.expands() || extra == 0 {
		return 0
	}
	tabs := false
	line.Descendants(func(d *Box) {
		tabs = tabs || d.Kind == KText && d.Shaped != nil && hasTabs(d)
	})
	g := glyphWidth(line)
	if g <= 0 || tabs {
		// (Text with tabs is measured again by positionInline.)
		return 0
	}
	em := it.src.Style.FontSize()
	font := g * maxExpansion
	var e float64
	if extra > 0 {
		r := extra / (float64(n)*em/6 + font)
		e = math.Min(r, 1) * maxExpansion
	} else {
		r := extra / (float64(n)*em/9 + font)
		e = math.Max(r, -1) * maxExpansion
	}
	if math.Abs(e) < 1e-5 {
		return 0
	}
	return expandBoxes(line, 1+e)
}

// glyphWidth returns the width of the text of a line without its spaces.
func glyphWidth(b *Box) float64 {
	w := 0.0
	for _, ch := range b.Children {
		switch {
		case ch.Hanging:
		case ch.Kind == KText && ch.Shaped != nil:
			w += textGlyphWidth(ch)
		case ch.Kind == KInline:
			w += glyphWidth(ch)
		}
	}
	return w
}

func textGlyphWidth(t *Box) float64 {
	sh := t.Shaped
	w := 0.0
	for k := t.Start; k < t.End && k+1 < len(sh.Pos); k++ {
		switch sh.Runes[k] {
		case ' ', 0xa0, '\t', '\n':
		default:
			w += sh.Pos[k+1] - sh.Pos[k]
		}
	}
	return w
}

// expandBoxes scales the glyphs of the text boxes of a line and returns
// the width added.
func expandBoxes(b *Box, scale float64) float64 {
	added := 0.0
	for _, ch := range b.Children {
		switch {
		case ch.Hanging:
		case ch.Kind == KText && ch.Shaped != nil:
			d := textGlyphWidth(ch) * (scale - 1)
			ch.Expansion = scale
			ch.W += d
			added += d
		case ch.Kind == KInline:
			// (Inline boxes are measured again by positionInline.)
			added += expandBoxes(ch, scale)
		}
	}
	return added
}
