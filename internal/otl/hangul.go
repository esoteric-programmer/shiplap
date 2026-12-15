package otl

// The Hangul shaper, ported from HarfBuzz 8.3 (hb-ot-shaper-hangul.cc,
// Old MIT license, see LICENSE.harfbuzz).

const (
	hangulLBase  = 0x1100
	hangulVBase  = 0x1161
	hangulTBase  = 0x11a7
	hangulLCount = 19
	hangulVCount = 21
	hangulTCount = 28
	hangulSBase  = 0xac00
	hangulNCount = hangulVCount * hangulTCount
	hangulSCount = hangulLCount * hangulNCount
)

// Jamo features, in the order of hangulPlan.masks.
const (
	hangulJmo = iota
	hangulLjmo
	hangulVjmo
	hangulTjmo
)

type hangulPlan struct{ masks [4]uint32 }

var hangulShaper = shaperDef{
	name: "hangul",
	collectFeatures: func(b *mapBuilder, p *Plan) {
		for _, tag := range []string{"ljmo", "vjmo", "tjmo"} {
			b.addFeature(tag, fNone, 1)
		}
	},
	overrideFeatures: func(b *mapBuilder, p *Plan) {
		// Uniscribe does not apply calt for Hangul, and some fonts apply
		// all of their jamo lookups in calt.
		b.disableFeature("calt")
	},
	dataCreate: func(p *Plan) any {
		return &hangulPlan{[4]uint32{0, p.mask1("ljmo"), p.mask1("vjmo"), p.mask1("tjmo")}}
	},
	preprocessText: preprocessHangul,
	setupMasks: func(s *shaper) {
		hp := s.shaperData.(*hangulPlan)
		for i := range s.buf {
			s.buf[i].mask |= hp.masks[s.buf[i].shCat]
			s.buf[i].shCat = 0
		}
	},
	norm:      normNone,
	zeroMarks: zeroMarksNone,
}

func isCombiningL(u rune) bool { return u >= hangulLBase && u < hangulLBase+hangulLCount }
func isCombiningV(u rune) bool { return u >= hangulVBase && u < hangulVBase+hangulVCount }
func isCombiningT(u rune) bool { return u > hangulTBase && u < hangulTBase+hangulTCount }
func isCombinedS(u rune) bool  { return u >= hangulSBase && u < hangulSBase+hangulSCount }
func isHangulL(u rune) bool    { return u >= 0x1100 && u <= 0x115f || u >= 0xa960 && u <= 0xa97c }
func isHangulV(u rune) bool    { return u >= 0x1160 && u <= 0x11a7 || u >= 0xd7b0 && u <= 0xd7c6 }
func isHangulT(u rune) bool    { return u >= 0x11a8 && u <= 0x11ff || u >= 0xd7cb && u <= 0xd7fb }
func isHangulTone(u rune) bool { return u == 0x302e || u == 0x302f }

func (s *shaper) hasGlyph(u rune) bool { return s.font.GlyphIndex(u) != 0 }

func (s *shaper) isZeroWidthChar(u rune) bool {
	id := s.font.GlyphIndex(u)
	return id != 0 && s.font.Advance(id) == 0
}

// replaceGlyphs replaces n glyphs at i with the characters cps, which
// keep the properties of the first one (hb_buffer_t::replace_glyphs).
func (s *shaper) replaceGlyphs(i, n int, cps ...rune) {
	s.mergeClusters(i, i+n)
	orig := s.buf[i]
	ng := make([]Glyph, len(cps))
	for k, c := range cps {
		ng[k] = orig
		ng[k].cp, ng[k].ID = c, s.nominal(c)
	}
	rest := append([]Glyph(nil), s.buf[i+n:]...)
	s.buf = append(append(s.buf[:i], ng...), rest...)
}

// preprocessHangul composes Hangul syllables the font has, decomposes
// the others into jamo with the ljmo, vjmo and tjmo features, and moves
// tone marks before their syllable.
func preprocessHangul(s *shaper) {
	// The buffer before i is HarfBuzz's output buffer.
	start, end := 0, 0 // the last syllable, if start < end
	for i := 0; i < len(s.buf); {
		u := s.buf[i].cp
		if isHangulTone(u) {
			switch {
			case start < end && end == i:
				// A tone mark after a syllable goes before it, unless it
				// is zero width.
				i++
				if !s.isZeroWidthChar(u) {
					s.mergeClusters(start, end+1)
					s.moveGlyph(end, start)
				}
			case s.hasGlyph(0x25cc):
				if s.isZeroWidthChar(u) {
					s.replaceGlyphs(i, 1, 0x25cc, u)
				} else {
					s.replaceGlyphs(i, 1, u, 0x25cc)
				}
				i += 2
			default:
				i++
			}
			start, end = i, i
			continue
		}
		start = i
		n := len(s.buf)
		if isHangulL(u) && i+1 < n {
			l, v := u, s.buf[i+1].cp
			if isHangulV(v) {
				t, tindex := rune(0), rune(0)
				if i+2 < n {
					if t = s.buf[i+2].cp; isHangulT(t) {
						tindex = t - hangulTBase
					} else {
						t = 0
					}
				}
				if isCombiningL(l) && isCombiningV(v) && (t == 0 || isCombiningT(t)) {
					syl := hangulSBase + (l-hangulLBase)*hangulNCount + (v-hangulVBase)*hangulTCount + tindex
					if s.hasGlyph(syl) {
						k := 2
						if t != 0 {
							k = 3
						}
						s.replaceGlyphs(i, k, syl)
						i++
						end = start + 1
						continue
					}
				}
				// Old Hangul, or a syllable missing in the font: jamo.
				s.buf[i].shCat, s.buf[i+1].shCat = hangulLjmo, hangulVjmo
				i += 2
				if t != 0 {
					s.buf[i].shCat = hangulTjmo
					i++
				}
				end = i
				s.mergeClusters(start, end)
				continue
			}
		} else if isCombinedS(u) {
			hasGlyph := s.hasGlyph(u)
			lindex := (u - hangulSBase) / hangulNCount
			nindex := (u - hangulSBase) % hangulNCount
			vindex, tindex := nindex/hangulTCount, nindex%hangulTCount
			if tindex == 0 && i+1 < n && isCombiningT(s.buf[i+1].cp) {
				// <LV,T>: try to combine.
				syl := u + s.buf[i+1].cp - hangulTBase
				if s.hasGlyph(syl) {
					s.replaceGlyphs(i, 2, syl)
					i++
					end = start + 1
					continue
				}
			}
			// Decompose syllables the font lacks, and <LV,T> with a
			// non-combining T.
			if !hasGlyph || tindex == 0 && i+1 < n && isHangulT(s.buf[i+1].cp) {
				dec := []rune{hangulLBase + lindex, hangulVBase + vindex, hangulTBase + tindex}
				if s.hasGlyph(dec[0]) && s.hasGlyph(dec[1]) && (tindex == 0 || s.hasGlyph(dec[2])) {
					k := 2
					if tindex != 0 {
						k = 3
					}
					s.replaceGlyphs(i, 1, dec[:k]...)
					i += k
					if hasGlyph && tindex == 0 {
						// The following T is part of the syllable.
						i++
						k++
					}
					end = start + k
					s.buf[start].shCat, s.buf[start+1].shCat = hangulLjmo, hangulVjmo
					if start+2 < end {
						s.buf[start+2].shCat = hangulTjmo
					}
					s.mergeClusters(start, end)
					continue
				}
			}
			if hasGlyph {
				end = start + 1
			}
		}
		i++
	}
}
