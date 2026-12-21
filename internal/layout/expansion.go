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
	it.fitScale = 1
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
		it.fitScale = 1
		return 0
	}
	it.fitScale = 1 + e
	return expandBoxes(line, 1+e)
}

// fitLastLine sets the last line of a justified paragraph (aligned to
// its start) with half the stretching of its spaces and glyphs of the
// line before it, like e-TeX's \lastlinefit=500: the end of the
// paragraph does not look tighter than the lines above, without copying
// a very loose line (the stretching is at most the normal stretch of the
// spaces, a sixth of an em). A last line that would then not fit (it is
// nearly full) is justified. extra is the room left on the line. It
// reports whether the line was changed.
//
// This is an extension, enabled by "-weasyprint-go-last-line-fit: auto":
// CSS sets the last line with its normal word spacing (it is not
// justified with text-align-last: start).
func (it *lineIterator) fitLastLine(line *Box, extra float64, align string) bool {
	st := it.src.Style
	if st.Kw(css.PLastLineFit) != "auto" || st.Kw(css.PTextAlignAll) != "justify" || st.Kw(css.PTextJustify) == "none" ||
		it.fitSpacing <= 0 || extra <= 0 || st.Kw(css.PDirection) == "rtl" {
		return false
	}
	switch align {
	case "start", "left", "justify":
	default:
		return false
	}
	n := countSpaces(line)
	if n == 0 {
		return false
	}
	scale := it.fitScale
	if scale == 0 {
		scale = 1
	}
	spacing := math.Min(it.fitSpacing, it.src.Style.FontSize()/3) / 2
	scale = 1 + (scale-1)/2
	added := glyphWidth(line)*(scale-1) + spacing*float64(n)
	if added > extra {
		// Nearly full: justified.
		extra -= it.expandLine(line, extra, n)
		addJustification(line, extra/float64(n))
		return true
	}
	if scale != 1 {
		expandBoxes(line, scale)
	}
	addJustification(line, spacing)
	return true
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
