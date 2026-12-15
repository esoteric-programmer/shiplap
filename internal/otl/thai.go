package otl

// The Thai and Lao shaper, ported from HarfBuzz 8.3
// (hb-ot-shaper-thai.cc, Old MIT license, see LICENSE.harfbuzz).

var thaiShaper = shaperDef{
	name:           "thai",
	preprocessText: preprocessThai,
	norm:           normComposedDiacritics,
	zeroMarks:      zeroMarksLate,
}

func isSaraAm(r rune) bool { return r&^0x80 == 0x0e33 }

func isAboveBaseMarkThai(r rune) bool {
	r &^= 0x80
	return r >= 0x0e34 && r <= 0x0e37 || r >= 0x0e47 && r <= 0x0e4e || r == 0x0e31 || r == 0x0e3b
}

// preprocessThai decomposes sara am into nikhahit and sara aa, moving the
// nikhahit before the above-base marks, then does the PUA fallback
// shaping for Thai fonts without Thai GSUB.
func preprocessThai(s *shaper) {
	for i := 0; i < len(s.buf); i++ {
		u := s.buf[i].cp
		if !isSaraAm(u) {
			continue
		}
		nikhahit, aa := s.buf[i], s.buf[i]
		nikhahit.cp = u - 0x0e33 + 0x0e4d
		aa.cp = u - 1
		for _, g := range []*Glyph{&nikhahit, &aa} {
			s.setUnicodeProps(g)
			g.ID = s.nominal(g.cp)
		}
		nikhahit.nonSpacing, nikhahit.unicodeMark = true, true
		s.buf = append(s.buf[:i+1], s.buf[i:]...)
		s.buf[i], s.buf[i+1] = nikhahit, aa
		end := i + 2
		start := i
		for start > 0 && isAboveBaseMarkThai(s.buf[start-1].cp) {
			start--
		}
		if start+2 < end {
			s.mergeClusters(start, end)
			s.moveGlyph(end-2, start)
		} else if start > 0 {
			s.mergeClusters(start-1, end)
		}
		i++
	}
	if s.script == "Thai" && !s.foundScript() {
		s.thaiPUAShaping()
	}
}

// foundScript tells whether GSUB has one of the plan's script tags (not
// a fallback to DFLT, dflt or latn).
func (s *shaper) foundScript() bool {
	switch s.chosenScript[0] {
	case "", "DFLT", "dflt", "latn":
		return false
	}
	return true
}

const (
	thaiNC = iota
	thaiAC
	thaiRC
	thaiDC
	thaiNotConsonant
)

func thaiConsonantType(u rune) int {
	switch {
	case u == 0x0e1b || u == 0x0e1d || u == 0x0e1f:
		return thaiAC
	case u == 0x0e0d || u == 0x0e10:
		return thaiRC
	case u == 0x0e0e || u == 0x0e0f:
		return thaiDC
	case u >= 0x0e01 && u <= 0x0e2e:
		return thaiNC
	}
	return thaiNotConsonant
}

const (
	thaiAV = iota
	thaiBV
	thaiT
	thaiNotMark
)

func thaiMarkType(u rune) int {
	switch {
	case u == 0x0e31 || u >= 0x0e34 && u <= 0x0e37 || u == 0x0e47 || u >= 0x0e4d && u <= 0x0e4e:
		return thaiAV
	case u >= 0x0e38 && u <= 0x0e3a:
		return thaiBV
	case u >= 0x0e48 && u <= 0x0e4c:
		return thaiT
	}
	return thaiNotMark
}

const (
	thaiNOP = iota
	thaiSD  // shift combining mark down
	thaiSL  // shift combining mark left
	thaiSDL // shift combining mark down-left
	thaiRD  // remove descender from base
)

// thaiPUA maps characters to their Windows and Mac PUA variants, per action.
var thaiPUA = [5][][3]rune{
	thaiSD: {{0x0e48, 0xf70a, 0xf88b}, {0x0e49, 0xf70b, 0xf88e}, {0x0e4a, 0xf70c, 0xf891}, {0x0e4b, 0xf70d, 0xf894},
		{0x0e4c, 0xf70e, 0xf897}, {0x0e38, 0xf718, 0xf89b}, {0x0e39, 0xf719, 0xf89c}, {0x0e3a, 0xf71a, 0xf89d}},
	thaiSDL: {{0x0e48, 0xf705, 0xf88c}, {0x0e49, 0xf706, 0xf88f}, {0x0e4a, 0xf707, 0xf892}, {0x0e4b, 0xf708, 0xf895},
		{0x0e4c, 0xf709, 0xf898}},
	thaiSL: {{0x0e48, 0xf713, 0xf88a}, {0x0e49, 0xf714, 0xf88d}, {0x0e4a, 0xf715, 0xf890}, {0x0e4b, 0xf716, 0xf893},
		{0x0e4c, 0xf717, 0xf896}, {0x0e31, 0xf710, 0xf884}, {0x0e34, 0xf701, 0xf885}, {0x0e35, 0xf702, 0xf886},
		{0x0e36, 0xf703, 0xf887}, {0x0e37, 0xf704, 0xf888}, {0x0e47, 0xf712, 0xf889}, {0x0e4d, 0xf711, 0xf899}},
	thaiRD: {{0x0e0d, 0xf70f, 0xf89a}, {0x0e10, 0xf700, 0xf89e}},
}

func (s *shaper) thaiPUAShape(g *Glyph, action int) {
	for _, m := range thaiPUA[action] {
		if m[0] != g.cp {
			continue
		}
		for _, pua := range m[1:] {
			if id := s.font.GlyphIndex(pua); id != 0 {
				g.cp, g.ID = pua, id
				return
			}
		}
		return
	}
}

var (
	thaiAboveStart = [5]int{0, 1, 0, 0, 3}
	thaiBelowStart = [5]int{0, 0, 1, 2, 2}
	// [state][mark type] = {action, next state}
	thaiAbove = [4][3][2]int{
		{{thaiNOP, 3}, {thaiNOP, 0}, {thaiSD, 3}},
		{{thaiSL, 2}, {thaiNOP, 1}, {thaiSDL, 2}},
		{{thaiNOP, 3}, {thaiNOP, 2}, {thaiSL, 3}},
		{{thaiNOP, 3}, {thaiNOP, 3}, {thaiNOP, 3}},
	}
	thaiBelow = [3][3][2]int{
		{{thaiNOP, 0}, {thaiNOP, 2}, {thaiNOP, 0}},
		{{thaiNOP, 1}, {thaiRD, 2}, {thaiNOP, 1}},
		{{thaiNOP, 2}, {thaiSD, 2}, {thaiNOP, 2}},
	}
)

func (s *shaper) thaiPUAShaping() {
	above, below := thaiAboveStart[thaiNotConsonant], thaiBelowStart[thaiNotConsonant]
	base := 0
	for i := range s.buf {
		mt := thaiMarkType(s.buf[i].cp)
		if mt == thaiNotMark {
			ct := thaiConsonantType(s.buf[i].cp)
			above, below = thaiAboveStart[ct], thaiBelowStart[ct]
			base = i
			continue
		}
		ae, be := thaiAbove[above][mt], thaiBelow[below][mt]
		above, below = ae[1], be[1]
		action := ae[0]
		if action == thaiNOP {
			action = be[0]
		}
		if action == thaiRD {
			s.thaiPUAShape(&s.buf[base], action)
		} else if action != thaiNOP {
			s.thaiPUAShape(&s.buf[i], action)
		}
	}
}
