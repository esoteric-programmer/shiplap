package layout

import (
	"github.com/esoteric-programmer/weasyprint-go/internal/css"
)

// Character protrusion (optical margin alignment), an extension enabled by
// "-weasyprint-go-margin-protrusion: auto", like pdfTeX's \pdfprotrudechars
// as set up by microtype: the characters at the start and at the end of
// each line go a little into the margins, by a fraction of their width
// that depends on the character (punctuation, hyphens and quotes most,
// some round or open letters a little), so that the edges of the text
// look straight. Justified lines are stretched by the protruding
// amounts. As with \pdfprotrudechars=1, lines are broken without the
// protrusion. Only left-to-right lines protrude, and only characters of
// text boxes at the edges of their lines (not after the padding or border
// of an inline box).

// protrudeLeft and protrudeRight are the fractions of the advance of a
// character that go into the left and right margins.
var (
	protrudeLeft = map[rune]float64{
		'"': 0.5, '\'': 0.5, '‘': 0.5, '’': 0.5, '“': 0.5, '”': 0.5,
		'„': 0.5, '‚': 0.5, '«': 0.4, '»': 0.4, '‹': 0.4, '›': 0.4,
		'(': 0.05, '[': 0.05, '{': 0.05,
		'–': 0.3, '—': 0.2, '-': 0.3, '‐': 0.3,
		'A': 0.05, 'J': 0.05, 'T': 0.05, 'V': 0.05, 'W': 0.05, 'X': 0.05,
		'Y': 0.05, 'v': 0.03, 'w': 0.03, 'x': 0.03, 'y': 0.03,
		'1': 0.1, '7': 0.05,
	}
	protrudeRight = map[rune]float64{
		'.': 0.6, ',': 0.6, ':': 0.4, ';': 0.35, '!': 0.15, '?': 0.15,
		'…': 0.3, '·': 0.4,
		'-': 0.7, '‐': 0.7, '‑': 0.7, '\u00ad': 0.7, '–': 0.4, '—': 0.25,
		'"': 0.5, '\'': 0.5, '‘': 0.5, '’': 0.5, '“': 0.5, '”': 0.5,
		'«': 0.4, '»': 0.4, '‹': 0.4, '›': 0.4,
		')': 0.05, ']': 0.05, '}': 0.05,
		'A': 0.05, 'K': 0.05, 'L': 0.05, 'T': 0.05, 'V': 0.05, 'W': 0.05,
		'X': 0.05, 'Y': 0.05, 'k': 0.03, 'r': 0.05, 't': 0.05, 'v': 0.03,
		'w': 0.03, 'x': 0.03, 'y': 0.03,
	}
)

// lineProtrusion returns how far the content of a line protrudes into
// the left and right margins.
func lineProtrusion(line *Box) (left, right float64) {
	st := line.Style
	if st == nil || st.Kw(css.PMarginProtrusion) != "auto" || st.Kw(css.PDirection) == "rtl" {
		return 0, 0
	}
	if t := edgeText(line, false); t != nil {
		sh := t.Shaped
		k := t.Start
		left = protrudeLeft[sh.Runes[k]] * (sh.Pos[k+1] - sh.Pos[k])
	}
	if t := edgeText(line, true); t != nil {
		if t.Hyphen != "" {
			if f, ok := protrudeRight[[]rune(t.Hyphen)[0]]; ok {
				right = f * t.HyphenW
			}
		} else {
			sh := t.Shaped
			k := t.End - 1
			right = protrudeRight[sh.Runes[k]] * (sh.Pos[k+1] - sh.Pos[k])
		}
	}
	return left, right
}

// edgeText returns the text box at the start (or end) of a line whose
// first (or last) character is the first (or last) thing on the line, or
// nil.
func edgeText(b *Box, end bool) *Box {
	n := len(b.Children)
	for i := 0; i < n; i++ {
		ch := b.Children[i]
		if end {
			ch = b.Children[n-1-i]
		}
		switch {
		case ch.IsFloated() || ch.IsAbsPlaceholder || ch.IsAbsolutelyPositioned():
			continue
		case end && ch.Hanging:
			continue
		case ch.Kind == KText:
			if ch.Shaped == nil || ch.End <= ch.Start {
				continue
			}
			if ch.Style.Kw(css.PMarginProtrusion) != "auto" {
				return nil
			}
			return ch
		case ch.Kind == KInline:
			edge := ch.ML + ch.BL + ch.PL
			if end {
				edge = ch.MR + ch.BR + ch.PR
			}
			if edge != 0 {
				return nil
			}
			if t := edgeText(ch, end); t != nil {
				return t
			}
			if len(ch.Children) > 0 {
				return nil
			}
		default:
			return nil
		}
	}
	return nil
}
