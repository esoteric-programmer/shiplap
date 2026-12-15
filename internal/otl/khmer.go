package otl

// The Khmer shaper, ported from HarfBuzz 8.3 (hb-ot-shaper-khmer.cc, Old
// MIT license, see LICENSE.harfbuzz).

var khmerBasicFeatures = []string{"pref", "blwf", "abvf", "pstf", "cfar"}

type khmerPlan struct {
	pref, blwf, abvf, pstf, cfar uint32
}

var khmerShaper = shaperDef{
	name: "khmer",
	collectFeatures: func(b *mapBuilder, p *Plan) {
		b.addGSUBPause(func(s *shaper) { s.brokenSyllable = s.findSyllables(khmerMachine) })
		b.addGSUBPause(reorderKhmer)
		b.enableFeature("locl", fPerSyllable)
		b.enableFeature("ccmp", fPerSyllable)
		for _, tag := range khmerBasicFeatures {
			b.addFeature(tag, fManualJoiners|fPerSyllable, 1)
		}
		b.addGSUBPause(nil)
		for _, tag := range []string{"pres", "abvs", "blws", "psts"} {
			b.addFeature(tag, fGlobalManualJoiners, 1)
		}
	},
	overrideFeatures: func(b *mapBuilder, p *Plan) {
		b.enableFeature("clig", fNone)
		b.disableFeature("liga")
	},
	dataCreate: func(p *Plan) any {
		return &khmerPlan{pref: p.mask1("pref"), blwf: p.mask1("blwf"), abvf: p.mask1("abvf"),
			pstf: p.mask1("pstf"), cfar: p.mask1("cfar")}
	},
	decompose: func(s *shaper, ab rune) (rune, rune, bool) {
		switch ab {
		case 0x17be, 0x17bf, 0x17c0, 0x17c4, 0x17c5:
			return 0x17c1, ab, true
		}
		return unormDecompose(ab)
	},
	compose: func(s *shaper, a, b rune) (rune, bool) {
		if isUnicodeMark(a) {
			return 0, false
		}
		return unormCompose(a, b)
	},
	setupMasks: func(s *shaper) {
		for i := range s.buf {
			s.buf[i].shCat = uint8(indicCategories(s.buf[i].cp))
		}
	},
	norm:      normComposedDiacriticsNoShortCircuit,
	zeroMarks: zeroMarksNone,
}

func reorderKhmer(s *shaper) {
	kp := s.shaperData.(*khmerPlan)
	if s.brokenSyllable {
		s.insertDottedCircles(khmerBrokenCluster, khmerCatDOTTEDCIRCLE, -1, -1)
	}
	s.forEachSyllable(func(start, end int) int {
		switch s.buf[start].syllable & 0x0f {
		case khmerBrokenCluster, khmerConsonantSyllable:
			s.reorderConsonantSyllableKhmer(kp, start, end)
		}
		return end
	})
}

func (s *shaper) reorderConsonantSyllableKhmer(kp *khmerPlan, start, end int) {
	info := s.buf
	for i := start + 1; i < end; i++ {
		info[i].mask |= kp.blwf | kp.abvf | kp.pstf
	}
	numCoengs := 0
	for i := start + 1; i < end; i++ {
		if info[i].shCat == khmerCatH && numCoengs <= 2 && i+1 < end {
			numCoengs++
			if info[i+1].shCat == khmerCatRa {
				info[i].mask |= kp.pref
				info[i+1].mask |= kp.pref
				// Move the Coeng,Ro sequence to the start.
				s.mergeClusters(start, i+2)
				t0, t1 := info[i], info[i+1]
				copy(info[start+2:i+2], info[start:i])
				info[start], info[start+1] = t0, t1
				if kp.cfar != 0 {
					for j := i + 2; j < end; j++ {
						info[j].mask |= kp.cfar
					}
				}
				numCoengs = 2
			}
		} else if info[i].shCat == khmerCatVPre {
			// Move the left matra piece to the start.
			s.mergeClusters(start, i+1)
			s.moveGlyph(i, start)
		}
	}
}
