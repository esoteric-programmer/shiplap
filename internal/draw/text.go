package draw

import (
	"github.com/esoteric-programmer/weasyprint-go/internal/bidi"
	"math"
	"sort"
	"unicode"

	"github.com/esoteric-programmer/weasyprint-go/internal/css"
	"github.com/esoteric-programmer/weasyprint-go/internal/fonts"
	"github.com/esoteric-programmer/weasyprint-go/internal/images"
	"github.com/esoteric-programmer/weasyprint-go/internal/layout"
	"github.com/esoteric-programmer/weasyprint-go/internal/pdf"
	"github.com/esoteric-programmer/weasyprint-go/internal/text"
)

type glyphRun struct {
	face   *fonts.Face
	size   float64
	x, y   float64 // start, y relative to the baseline (down)
	offset bool    // a single offset glyph
	actual string  // ActualText of a single glyph
	mapped bool    // glyphs of a mapped cluster
	items  []any
}

// glyphText returns the text of glyph i for text extraction: the text of
// its cluster, or its own character in clusters of several glyphs.
func glyphText(runes []rune, glyphs []text.Glyph, i int) string {
	g := glyphs[i]
	same := func(j int) bool {
		return j >= 0 && j < len(glyphs) && glyphs[j].Start == g.Start && glyphs[j].End == g.End
	}
	if !same(i-1) && !same(i+1) {
		return string(runes[g.Start:g.End])
	}
	if g.Char != 0 {
		return string(g.Char)
	}
	return ""
}

func (cv *canvas) fontName(f *fonts.Font) (string, *fontEntry) {
	e := cv.r.fm.get(f)
	cv.fonts[e.name] = e.ref
	return e.name, e
}

// drawGlyphs draws glyphs starting at x on baseline y. advances gives the
// desired advance of each glyph (or nil to use the natural ones).
func (cv *canvas) drawGlyphs(runes []rune, glyphs []text.Glyph, advances []float64, x, y float64, color css.Color) float64 {
	var runs []*glyphRun
	var cur *glyphRun
	type colorGlyph struct {
		im      *images.Image
		x, size float64
		font    *fonts.Font
		id      uint16
	}
	var colored []colorGlyph
	for i, g := range glyphs {
		if g.Face == nil || (g.ID == 0 && clusterIgnorable(runes, g)) {
			if advances != nil {
				x += advances[i]
			} else {
				x += g.Advance
			}
			continue
		}
		_, e := cv.fontName(g.Face.Font)
		text := glyphText(runes, glyphs, i)
		actual := ""
		// Glyphs of mapped characters (emulated small caps: "ß" drawn as
		// "SS") stand for their own character; the cluster gets the
		// original text as ActualText, in a run of its own.
		inMapped := g.Mapped && i > 0 && glyphs[i-1].Mapped && glyphs[i-1].Start == g.Start && cur != nil && cur.mapped
		if g.Mapped {
			text = ""
			if g.Char != 0 {
				text = string(g.Char)
			}
			if !inMapped {
				actual = string(runes[g.Start:g.End])
			}
		} else if prev := e.used[g.ID]; prev != "" && text != "" && prev != text {
			// A glyph already mapped to another text (alternates...)
			// gets its text as ActualText.
			actual = text
		}
		// Glyphs offset from their pen position (attached marks) and
		// glyphs with ActualText get a run of their own.
		offset := g.XOff != 0 || g.YOff != 0
		isolate := offset || actual != ""
		if inMapped && !offset && cur.face == g.Face && cur.size == g.Size {
			// Same run as the previous glyph of the cluster.
		} else if cur == nil || cur.face != g.Face || cur.size != g.Size || isolate || cur.offset {
			cur = &glyphRun{face: g.Face, size: g.Size, x: x + g.XOff, y: -g.YOff, offset: isolate, actual: actual, mapped: g.Mapped && !offset}
			runs = append(runs, cur)
		}
		hs := cv.hscale
		if hs == 0 {
			hs = 1
		}
		natural := g.Face.Font.Advance(g.ID) * g.Size / g.Face.Font.UnitsPerEm * hs
		want := g.Advance
		if advances != nil {
			want = advances[i]
		}
		if g.Face.Font.HasColorBitmaps() {
			if im := cv.r.colorGlyph(g.Face.Font, g.ID); im != nil {
				colored = append(colored, colorGlyph{im, x + g.XOff, g.Size, g.Face.Font, g.ID})
			}
		}
		cur.items = append(cur.items, e.code(g.ID, text))
		if d := want - natural; math.Abs(d) > 1e-6 && (!isolate || cur.mapped) {
			// (Adjustments are scaled with the glyphs.)
			cur.items = append(cur.items, -d*1000/g.Size/hs)
		}
		x += want
	}
	if len(runs) == 0 {
		return x
	}
	cv.c.Save()
	cv.textAlpha = [2]float64{1, 1}
	stroke := cv.textStroke
	fillVisible := color.A > 0
	cv.c.BeginText()
	for _, r := range runs {
		name, _ := cv.fontName(r.face.Font)
		cv.c.SetFont(name, r.size)
		hs := cv.hscale
		if hs == 0 {
			hs = 1
		}
		matrix := func() {
			if m := r.face.SynthMatrix; r.face.SynthItalic {
				// Slanted like fontconfig's matrix (text space is y-up).
				cv.c.SetTextMatrix(m[0]*hs, -m[2]*hs, m[1], -m[3], r.x, y+r.y)
			} else {
				cv.c.SetTextMatrix(hs, 0, 0, -1, r.x, y+r.y)
			}
		}
		show := func() {
			if r.actual != "" {
				cv.c.Op("/Span <</ActualText " + pdf.TextString(r.actual) + ">> BDC")
				cv.c.ShowGlyphs(r.items)
				cv.c.Op("EMC")
			} else {
				cv.c.ShowGlyphs(r.items)
			}
		}
		matrix()
		switch {
		case fillVisible && r.face.SynthBold:
			// Emboldened like FreeType's FT_GlyphSlot_Embolden (used by
			// cairo): outlines grow by 1/24 em.
			cv.setTextColors(color, color)
			cv.c.SetTextRender(2)
			cv.c.SetLineWidth(r.size / 24)
			cv.c.SetLineJoin(1)
		case fillVisible:
			cv.setTextColors(color, css.Color{})
			cv.c.SetTextRender(0)
		}
		if fillVisible {
			show()
		}
		if stroke.width > 0 && stroke.color.A > 0 {
			// -webkit-text-stroke, centered on the outlines.
			if fillVisible {
				matrix()
			}
			cv.setTextColors(css.Color{}, stroke.color)
			cv.c.SetTextRender(1)
			w := stroke.width
			if r.face.SynthBold {
				w += r.size / 24
			}
			cv.c.SetLineWidth(w)
			cv.c.SetLineJoin(0)
			show()
		}
	}
	cv.c.EndText()
	cv.c.Restore()
	// Color bitmap glyphs are drawn as images, placed as WeasyPrint does:
	// the height is the advance of the glyph and the top is at the
	// baseline plus the ascent (in ems) minus the font size.
	for _, cg := range colored {
		f := cg.font
		d := f.Advance(cg.id) / f.UnitsPerEm
		if d <= 0 || cg.im.Height == 0 {
			continue
		}
		a := float64(cg.im.Width) / float64(cg.im.Height) * d
		top := y + f.Ascent/f.UnitsPerEm - cg.size
		cv.paintImage(cg.im, cg.x, top, a*cg.size, d*cg.size)
	}
	return x
}

// textStroke is the outline of text (-webkit-text-stroke).
type textStroke struct {
	width float64
	color css.Color
}

// setTextColors sets the fill and stroke colors of text (a zero color is
// left unchanged), with their alphas.
func (cv *canvas) setTextColors(fill, stroke css.Color) {
	fa, sa := 1.0, 1.0
	if fill != (css.Color{}) {
		f := cv.filterColor(fill)
		if !cv.setSpecialColor(f, false) {
			cv.r.rgbColors = true
			cv.c.SetFillRGB(f.R, f.G, f.B)
		}
		fa = f.A
	}
	if stroke != (css.Color{}) {
		st := cv.filterColor(stroke)
		if !cv.setSpecialColor(st, true) {
			cv.r.rgbColors = true
			cv.c.SetStrokeRGB(st.R, st.G, st.B)
		}
		sa = st.A
	}
	if a := [2]float64{fa, sa}; a != cv.textAlpha {
		cv.c.SetState(cv.alphaState(fa, sa))
		cv.textAlpha = a
	}
}

func (cv *canvas) drawText(b *layout.Box, decos []decoration) {
	if b.Shaped == nil || b.Style.Kw(css.PVisibility) != "visible" {
		return
	}
	sh := b.Shaped
	glyphs := sh.GlyphsInRange(b.Start, b.End)
	advances := make([]float64, len(glyphs))
	total := 0.0
	tabs := 0
	scale := b.Expansion
	if scale == 0 {
		scale = 1
	}
	for i, g := range glyphs {
		advances[i] = g.Advance
		if scale != 1 {
			switch sh.Runes[g.Start] {
			case ' ', 0xa0, '\t', '\n':
			default:
				advances[i] *= scale
			}
		}
		for k := g.Start; k < g.End; k++ {
			switch sh.Runes[k] {
			case ' ', 0xa0:
				advances[i] += b.JustifySpacing
			case '\t':
				tabs++
			case '\n':
				advances[i] = 0
			}
		}
		total += advances[i]
	}
	var hsh *text.Shaped
	if b.Hyphen != "" {
		hsh = cv.r.shaper.Shape(b.Hyphen, b.Spec)
	}
	if tabs > 0 {
		tw := layout.TabWidths(b)
		k := 0
		for i, g := range glyphs {
			if sh.Runes[g.Start] == '\t' && k < len(tw) {
				advances[i] = tw[k]
				k++
			}
		}
	}
	runes := sh.Runes
	if b.BlockEllipsis != "" && !b.Spec.RTL {
		glyphs, advances, runes = cv.blockEllipsize(b, glyphs, advances, hsh != nil)
		hsh = nil
	}
	if cv.ellipsisRight != 0 && b.X+total > cv.ellipsisRight+1e-6 && !b.Spec.RTL {
		glyphs, advances, runes = cv.ellipsize(b, glyphs, advances, cv.ellipsisRight-b.X)
	}
	glyphs, advances = visualOrder(b, glyphs, advances)
	baseline := b.Y + b.Baseline
	cv.hscale = scale
	defer func() { cv.hscale = 0 }()
	// Text shadows.
	if shadows, ok := b.Style.Get(css.PTextShadow).([]css.Shadow); ok {
		for i := len(shadows) - 1; i >= 0; i-- {
			s := shadows[i]
			col := b.Style.ResolveColor(s.Color)
			cv.drawGlyphs(runes, glyphs, advances, b.X+s.X.V, baseline+s.Y.V, col)
		}
	}
	// Underlines and overlines are drawn below the text, line-through above.
	if len(decos) > 0 {
		cv.inkGlyphs = cv.inkGlyphs[:0]
		gx := b.X
		for i, g := range glyphs {
			cv.inkGlyphs = append(cv.inkGlyphs, inkGlyph{g, gx + g.XOff, baseline - g.YOff})
			gx += advances[i]
		}
	}
	cv.drawDecorations(b, decos, baseline, false)
	fill := b.Style.Color(css.PWebkitTextFillColor)
	if w, ok := b.Style.Get(css.PWebkitTextStrokeWidth).(css.Length); ok && w.V > 0 {
		cv.textStroke = textStroke{w.V, b.Style.Color(css.PWebkitTextStrokeColor)}
	}
	x := cv.drawGlyphs(runes, glyphs, advances, b.X, baseline, fill)
	cv.hscale = 0
	if hsh != nil {
		cv.drawGlyphs(hsh.Runes, hsh.Glyphs, nil, x, baseline, fill)
	}
	cv.textStroke = textStroke{}
	cv.drawEmphasis(b, runes, glyphs, advances, baseline)
	cv.drawDecorations(b, decos, baseline, true)
}

// drawEmphasis draws the emphasis marks of a text box (text-emphasis):
// half the font size, centered over or under each character but spaces,
// controls and punctuation, outside the ascent or descent of the text.
func (cv *canvas) drawEmphasis(b *layout.Box, runes []rune, glyphs []text.Glyph, advances []float64, baseline float64) {
	mark, ok := b.Style.Get(css.PTextEmphasisStyle).(css.EmphasisMark)
	if !ok || mark == "" {
		return
	}
	spec := b.Spec
	spec.Size /= 2
	spec.Caps, spec.Features, spec.FamilyFeatures = "", nil, nil
	msh := cv.r.shaper.Shape(string(mark), spec)
	mw := 0.0
	for _, g := range msh.Glyphs {
		mw += g.Advance
	}
	m := b.Metrics
	if m.Ascent == 0 && m.Descent == 0 {
		m = cv.r.shaper.PrimaryMetrics(b.Spec)
	}
	mm := cv.r.shaper.PrimaryMetrics(spec)
	y := baseline - m.Ascent - mm.Descent
	if b.Style.Kw(css.PTextEmphasisPosition) == "under" {
		y = baseline + m.Descent + mm.Ascent
	}
	color := b.Style.Color(css.PTextEmphasisColor)
	x := b.X
	for i := 0; i < len(glyphs); {
		// A cluster: the glyphs of the same characters.
		j, w := i, 0.0
		for j < len(glyphs) && glyphs[j].Start == glyphs[i].Start {
			w += advances[j]
			j++
		}
		g := glyphs[i]
		if g.Start < len(runes) && emphasized(runes[g.Start]) {
			cv.drawGlyphs(msh.Runes, msh.Glyphs, nil, x+(w-mw)/2, y, color)
		}
		x += w
		i = j
	}
}

// emphasized tells whether a character gets an emphasis mark.
func emphasized(r rune) bool {
	return !unicode.IsSpace(r) && !unicode.IsControl(r) && !unicode.IsPunct(r) && !unicode.Is(unicode.Cf, r)
}

func (cv *canvas) drawDecorations(b *layout.Box, decos []decoration, textBaseline float64, through bool) {
	for _, d := range decos {
		baseline := textBaseline
		if (d.line == "line-through") != through || d.line == "blink" {
			continue
		}
		m := b.Metrics
		if m.UnderlineThick == 0 {
			m = cv.r.shaper.PrimaryMetrics(b.Spec)
		}
		size := b.Spec.Size
		if d.placed {
			// Decorations keep the position of the decorating box
			// across descendants with other fonts or vertical-align.
			m, size, baseline = d.metrics, d.size, d.baseline
		}
		thick := m.UnderlineThick
		if l, ok := d.thickness.(css.Length); ok {
			thick = l.Resolve(size)
		}
		if thick <= 0 {
			thick = size / 16
		}
		var y float64
		switch d.line {
		case "underline":
			// text-underline-position: under puts the line below the
			// descent; text-underline-offset is measured from there, or
			// from the baseline.
			under := d.src.Kw(css.PTextUnderlinePosition) == "under"
			base := baseline
			if under {
				base += m.Descent
			}
			if l, ok := d.src.Get(css.PTextUnderlineOffset).(css.Length); ok {
				y = base + l.Resolve(size) + thick/2
			} else if under {
				y = base + thick/2
			} else {
				y = baseline + m.UnderlinePos + thick/2
			}
		case "overline":
			y = baseline - m.Ascent + thick/2
		case "line-through":
			y = baseline - m.StrikeoutPos
			if m.StrikeoutThick > 0 && d.thickness == css.Keyword("auto") {
				thick = m.StrikeoutThick
			}
		}
		var gaps [][2]float64
		if d.line != "line-through" && d.src.Kw(css.PTextDecorationSkipInk) != "none" {
			// Underlines and overlines skip the ink of glyphs crossing
			// them, with a gap of a line thickness.
			gaps = cv.inkGaps(y-thick/2, y+thick/2, thick)
		}
		cv.drawDecorationLineGaps(b.X, b.X+b.W, y, thick, d.style, d.color, b.X-cv.lineX, gaps)
	}
}

// inkGlyph is a glyph of the text being drawn, at its origin.
type inkGlyph struct {
	g    text.Glyph
	x, y float64
}

// inkGaps returns the x ranges where the glyphs being drawn have ink
// between y0 and y1 (y down), widened by pad.
func (cv *canvas) inkGaps(y0, y1, pad float64) [][2]float64 {
	var gaps [][2]float64
	for _, ig := range cv.inkGlyphs {
		g := ig.g
		if g.Face == nil || g.Face.Font == nil {
			continue
		}
		f := g.Face.Font
		outline, ok := f.GlyphOutline(g.ID)
		if !ok || len(outline) == 0 {
			continue
		}
		sc := g.Size / f.UnitsPerEm
		m := [4]float64{1, 0, 0, 1}
		if g.Face.SynthItalic {
			m = g.Face.SynthMatrix
		}
		bold := 0.0
		if g.Face.SynthBold {
			bold = g.Size / 48
		}
		pt := func(p [2]float64) [2]float64 {
			return [2]float64{ig.x + sc*(m[0]*p[0]+m[1]*p[1]), ig.y - sc*(m[2]*p[0]+m[3]*p[1])}
		}
		lo, hi := math.Inf(1), math.Inf(-1)
		seg := func(a, b [2]float64) {
			// The part of the segment between y0 and y1.
			ya, yb := y0-bold, y1+bold
			if (a[1] < ya && b[1] < ya) || (a[1] > yb && b[1] > yb) {
				return
			}
			clip := func(p, q [2]float64) [2]float64 {
				if p[1] >= ya && p[1] <= yb {
					return p
				}
				yc := ya
				if p[1] > yb {
					yc = yb
				}
				t := (yc - p[1]) / (q[1] - p[1])
				return [2]float64{p[0] + t*(q[0]-p[0]), yc}
			}
			a2, b2 := clip(a, b), clip(b, a)
			lo = math.Min(lo, math.Min(a2[0], b2[0]))
			hi = math.Max(hi, math.Max(a2[0], b2[0]))
		}
		var cur, start [2]float64
		for _, s := range outline {
			switch s.Op {
			case 'M':
				cur = pt(s.P[0])
				start = cur
			case 'L':
				p := pt(s.P[0])
				seg(cur, p)
				cur = p
			case 'Q', 'C':
				n := 1
				if s.Op == 'C' {
					n = 2
				}
				ctrl := []([2]float64){cur}
				for k := 0; k <= n; k++ {
					ctrl = append(ctrl, pt(s.P[k]))
				}
				prev := cur
				for k := 1; k <= 8; k++ {
					t := float64(k) / 8
					p := bezier(ctrl, t)
					seg(prev, p)
					prev = p
				}
				cur = ctrl[len(ctrl)-1]
			case 'Z':
				seg(cur, start)
				cur = start
			}
		}
		if lo <= hi {
			gaps = append(gaps, [2]float64{lo - pad - bold, hi + pad + bold})
		}
	}
	return gaps
}

// bezier evaluates a Bézier curve of control points ctrl at t.
func bezier(ctrl [][2]float64, t float64) [2]float64 {
	pts := append([][2]float64(nil), ctrl...)
	for n := len(pts) - 1; n > 0; n-- {
		for i := 0; i < n; i++ {
			pts[i] = [2]float64{pts[i][0] + t*(pts[i+1][0]-pts[i][0]), pts[i][1] + t*(pts[i+1][1]-pts[i][1])}
		}
	}
	return pts[0]
}

// drawDecorationLineGaps draws a decoration line from x0 to x1, except
// over the gaps.
func (cv *canvas) drawDecorationLineGaps(x0, x1, y, thick float64, style string, color css.Color, offset float64, gaps [][2]float64) {
	if len(gaps) == 0 {
		cv.drawDecorationLine(x0, x1, y, thick, style, color, offset)
		return
	}
	sort.Slice(gaps, func(i, j int) bool { return gaps[i][0] < gaps[j][0] })
	// The line is clipped to the ranges between the gaps.
	cv.c.Save()
	x := x0
	clipped := false
	for _, g := range append(gaps, [2]float64{x1, x1}) {
		if g[0] > x {
			cv.c.Rect(x, y-4*thick, math.Min(g[0], x1)-x, 8*thick)
			clipped = true
		}
		x = math.Max(x, g[1])
		if x >= x1 {
			break
		}
	}
	if clipped {
		cv.c.Clip()
		cv.drawDecorationLine(x0, x1, y, thick, style, color, offset)
	}
	cv.c.Restore()
}

// drawDecorationLine draws a text decoration like WeasyPrint's draw_line;
// offset is the distance from the start of the line box, so that patterns
// continue between boxes.
func (cv *canvas) drawDecorationLine(x0, x1, y, thick float64, style string, color css.Color, offset float64) {
	if x1 <= x0 {
		return
	}
	c := cv.c
	c.Save()
	cv.setStroke(color)
	switch style {
	case "dashed":
		c.SetDash([]float64{5 * thick}, offset)
	case "dotted":
		c.SetLineCap(1)
		c.SetDash([]float64{0, 2 * thick}, offset)
	}
	switch style {
	case "double":
		c.SetLineWidth(thick / 3)
		c.MoveTo(x0, y-thick/3)
		c.LineTo(x1, y-thick/3)
		c.MoveTo(x0, y+thick/3)
		c.LineTo(x1, y+thick/3)
	case "wavy":
		r := 0.75 * thick
		c.Rect(x0, y-2*r, x1-x0, 4*r)
		c.Clip()
		c.SetLineWidth(thick)
		x := x0 - offset
		c.MoveTo(x, y)
		up := 1.0
		for x < x1 {
			c.CurveTo(x+r/2, y+up*r, x+3*r/2, y+up*r, x+2*r, y)
			x += 2 * r
			up = -up
		}
	default:
		c.SetLineWidth(thick)
		c.MoveTo(x0, y)
		c.LineTo(x1, y)
	}
	c.Stroke()
	c.Restore()
}

func (cv *canvas) drawLeader(b *layout.Box) {
	if b.W <= 0 || b.Leader == "" || b.Style.Kw(css.PVisibility) != "visible" {
		return
	}
	spec := layout.SpecFor(b.Style)
	sh := cv.r.shaper.Shape(b.Leader, spec)
	w := sh.Pos[len(sh.Runes)]
	if w <= 0 {
		return
	}
	// Leader patterns are aligned on the end of the line, and only whole
	// patterns are drawn.
	anchor := b.X + b.W + b.LeaderAnchor
	start := anchor - math.Floor((anchor-b.X)/w+1e-9)*w
	color := b.Style.Color(css.PColor)
	baseline := b.Y + b.Baseline
	for x := start; x+w <= b.X+b.W+1e-6; x += w {
		cv.drawGlyphs(sh.Runes, sh.Glyphs, nil, x, baseline, color)
	}
}

// clusterIgnorable reports whether the missing glyph g is for a default
// ignorable character: its own when it starts the cluster, or one merged
// into the cluster of the preceding character (a joiner), which is hidden.
func clusterIgnorable(runes []rune, g text.Glyph) bool {
	if isIgnorable(runes[g.Start]) {
		return true
	}
	if g.Char != 0 {
		return isIgnorable(g.Char)
	}
	if g.Advance != 0 {
		return false
	}
	for i := g.Start + 1; i < g.End && i < len(runes); i++ {
		if isIgnorable(runes[i]) {
			return true
		}
	}
	return false
}

// isIgnorable reports whether r is a line break or a default ignorable
// character (not drawn when the font has no glyph for it).
func isIgnorable(r rune) bool {
	switch {
	case r == '\n', r == '\r', r == 0x00ad, r == 0x034f, r == 0x061c, r == 0x115f, r == 0x1160,
		r == 0x17b4, r == 0x17b5, r >= 0x180b && r <= 0x180f,
		r >= 0x200b && r <= 0x200f, r >= 0x202a && r <= 0x202e,
		r >= 0x2060 && r <= 0x206f, r == 0x3164, r >= 0xfe00 && r <= 0xfe0f,
		r == 0xfeff, r == 0xffa0, r >= 0xfff0 && r <= 0xfff8:
		return true
	}
	return false
}

// visualOrder reorders the glyphs of a text box for display with the
// Unicode bidirectional algorithm, the base direction being the direction
// of the box (as Pango does for each WeasyPrint text box), and mirrors
// glyphs on right-to-left levels.
func visualOrder(b *layout.Box, glyphs []text.Glyph, advances []float64) ([]text.Glyph, []float64) {
	if len(glyphs) == 0 {
		return glyphs, advances
	}
	runes := b.Shaped.Runes[b.Start:b.End]
	base := 0
	if b.Style.Kw(css.PDirection) == "rtl" {
		base = 1
	}
	if base == 0 && !bidi.HasRTL(runes) {
		return glyphs, advances
	}
	levels := bidi.Levels(runes, base)
	gl := make([]uint8, len(glyphs))
	for i, g := range glyphs {
		if k := g.Start - b.Start; k >= 0 && k < len(levels) {
			gl[i] = levels[k]
		}
	}
	order := bidi.Reorder(gl)
	og := make([]text.Glyph, len(glyphs))
	oa := make([]float64, len(glyphs))
	for v, l := range order {
		g := glyphs[l]
		// Characters are mirrored when shaped in right-to-left runs; the
		// level of the box's text can differ at its ends.
		if rtl := gl[l]%2 == 1; rtl != g.Mirrored && g.Face != nil && g.End-g.Start == 1 {
			r := b.Shaped.Runes[g.Start]
			if m, ok := bidi.Mirror(r); ok {
				if !rtl {
					m = r
				}
				if id := g.Face.Font.GlyphIndex(m); id != 0 {
					g.ID, g.Mirrored = id, rtl
				}
			}
		}
		og[v] = g
		oa[v] = advances[l]
	}
	return og, oa
}

type colorGlyphKey struct {
	font *fonts.Font
	id   uint16
}

// colorGlyph returns the decoded color bitmap of a glyph, or nil.
func (r *Renderer) colorGlyph(f *fonts.Font, id uint16) *images.Image {
	k := colorGlyphKey{f, id}
	if im, ok := r.colorGlyphs[k]; ok {
		return im
	}
	var im *images.Image
	if data := f.GlyphPNG(id); data != nil {
		im, _ = images.Decode(data, "image/png", "")
	}
	r.colorGlyphs[k] = im
	return im
}

// blockEllipsize appends the block-ellipsis of b, removing words at its end
// until the text and the ellipsis fit before b.EllipsisRight, like
// WeasyPrint. A hyphenated last word is removed.
func (cv *canvas) blockEllipsize(b *layout.Box, glyphs []text.Glyph, advances []float64, hyphenated bool) ([]text.Glyph, []float64, []rune) {
	rs := b.Shaped.Runes
	isWord := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.Is(unicode.Mn, r) }
	lastWordEnd := func(end int) int {
		for p := end - 1; p > b.Start; p-- {
			if isWord(rs[p-1]) && !isWord(rs[p]) {
				return p
			}
		}
		return -1
	}
	ell := cv.r.shaper.Shape(b.BlockEllipsis, b.Spec)
	ew := ell.Pos[len(ell.Runes)]
	width := b.EllipsisRight - b.X
	end := b.End
	if hyphenated {
		if e := lastWordEnd(end); e >= 0 {
			end = e
		}
	}
	widthTo := func(end int) float64 {
		w := 0.0
		for i, g := range glyphs {
			if g.End <= end {
				w += advances[i]
			}
		}
		return w
	}
	for widthTo(end)+ew > width+1e-6 {
		e := lastWordEnd(end)
		if e < 0 {
			break
		}
		end = e
	}
	var out []text.Glyph
	var outAdv []float64
	for i, g := range glyphs {
		if g.End <= end {
			out = append(out, g)
			outAdv = append(outAdv, advances[i])
		}
	}
	runes := append(append([]rune{}, rs[:end]...), ell.Runes...)
	for _, g := range ell.Glyphs {
		g.Start, g.End = g.Start+end, g.End+end
		out = append(out, g)
		outAdv = append(outAdv, g.Advance)
	}
	return out, outAdv, runes
}

// ellipsize cuts the end of the text so that it and a "…" fit in width, like
// Pango's end ellipsization used by WeasyPrint for text-overflow: ellipsis.
func (cv *canvas) ellipsize(b *layout.Box, glyphs []text.Glyph, advances []float64, width float64) ([]text.Glyph, []float64, []rune) {
	ell := cv.r.shaper.Shape("\u2026", b.Spec)
	ew := ell.Pos[len(ell.Runes)]
	used := 0.0
	n := 0
	for n < len(glyphs) && used+advances[n]+ew <= width+1e-6 {
		used += advances[n]
		n++
	}
	// Keep whole clusters.
	for n > 0 && n < len(glyphs) && glyphs[n].Start == glyphs[n-1].Start {
		n--
	}
	out := append([]text.Glyph{}, glyphs[:n]...)
	outAdv := append([]float64{}, advances[:n]...)
	end := b.End
	runes := append(append([]rune{}, b.Shaped.Runes[:end]...), '\u2026')
	for _, g := range ell.Glyphs {
		g.Start, g.End = end, end+1
		out = append(out, g)
		outAdv = append(outAdv, g.Advance)
	}
	return out, outAdv, runes
}
