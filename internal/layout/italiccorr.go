package layout

import (
	"math"
)

// Italic correction (TeX's \/, which LaTeX's \textit and \emph add
// automatically): after italic or oblique text followed by upright text
// on the same line, the room taken by the last italic glyph beyond its
// advance (the top of an "f" or "l" leaning to the right) is added, so
// that the glyph does not run into a following parenthesis or quote:
// "(*leaf*)". As LaTeX's \nocorrlist, no correction is added before a
// period or a comma, nor before spaces. The correction is measured from
// the glyph's outline (OpenType text fonts have no italic correction
// table). Like font expansion, it only applies to justified lines with
// text-justify: auto, unless font expansion is disabled.

// italicCorrection widens the italic text boxes of a line followed by
// upright text, as long as the line keeps room (the corrections are not
// counted when lines are broken); it reports whether a box was widened.
func (it *lineIterator) italicCorrection(line *Box, room float64) bool {
	if !it.expands() || room <= 0 {
		return false
	}
	// The leaves of the line, in order (nil: anything else).
	var leaves []*Box
	var walk func(b *Box)
	walk = func(b *Box) {
		for _, ch := range b.Children {
			switch {
			case ch.IsFloated() || ch.IsAbsPlaceholder || ch.IsAbsolutelyPositioned():
			case ch.Kind == KText && ch.Shaped != nil && ch.End > ch.Start:
				leaves = append(leaves, ch)
			case ch.Kind == KInline:
				walk(ch)
			case ch.Kind == KText:
			default:
				leaves = append(leaves, nil)
			}
		}
	}
	walk(line)
	widened := false
	for i := 0; i+1 < len(leaves); i++ {
		a, b := leaves[i], leaves[i+1]
		if a == nil || b == nil || !a.Spec.Italic || b.Spec.Italic || a.Hyphen != "" {
			continue
		}
		switch a.Shaped.Runes[a.End-1] {
		case ' ', 0xa0, '\t', '\n':
			continue
		}
		switch b.Shaped.Runes[b.Start] {
		case '.', ',', ' ', 0xa0, '\t', '\n':
			continue
		}
		if ic := italicOverhang(a); ic > 0 && ic <= room {
			a.W += ic
			room -= ic
			widened = true
		}
	}
	return widened
}

// italicOverhang returns how far the ink of the last glyph of a text box
// goes beyond its advance.
func italicOverhang(t *Box) float64 {
	sh := t.Shaped
	k := t.End - 1
	for _, g := range sh.Glyphs {
		if g.Start > k || g.End <= k || g.Face == nil || g.Face.Font == nil {
			continue
		}
		f := g.Face.Font
		outline, ok := f.GlyphOutline(g.ID)
		if !ok || len(outline) == 0 {
			return 0
		}
		m := [4]float64{1, 0, 0, 1}
		if g.Face.SynthItalic {
			m = g.Face.SynthMatrix
		}
		// The rightmost ink, on the curves (not their control points).
		xMax := math.Inf(-1)
		x := func(p [2]float64) float64 { return m[0]*p[0] + m[1]*p[1] }
		var cur [2]float64
		for _, s := range outline {
			switch s.Op {
			case 'M', 'L':
				cur = s.P[0]
				xMax = math.Max(xMax, x(cur))
			case 'Q':
				for i := 1; i <= 16; i++ {
					t := float64(i) / 16
					u := 1 - t
					p := [2]float64{u*u*cur[0] + 2*u*t*s.P[0][0] + t*t*s.P[1][0], u*u*cur[1] + 2*u*t*s.P[0][1] + t*t*s.P[1][1]}
					xMax = math.Max(xMax, x(p))
				}
				cur = s.P[1]
			case 'C':
				for i := 1; i <= 16; i++ {
					t := float64(i) / 16
					u := 1 - t
					a, b, c, d := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
					p := [2]float64{a*cur[0] + b*s.P[0][0] + c*s.P[1][0] + d*s.P[2][0], a*cur[1] + b*s.P[0][1] + c*s.P[1][1] + d*s.P[2][1]}
					xMax = math.Max(xMax, x(p))
				}
				cur = s.P[2]
			}
		}
		sc := g.Size / f.UnitsPerEm
		natural := f.Advance(g.ID) * sc
		return math.Max(0, xMax*sc-natural)
	}
	return 0
}
