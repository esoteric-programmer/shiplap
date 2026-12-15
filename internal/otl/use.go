package otl

// The Universal Shaping Engine, ported from HarfBuzz 8.3
// (hb-ot-shaper-use.cc, Old MIT license, see LICENSE.harfbuzz).

// useArabicJoining are the USE scripts with Arabic-like joining: their
// joining forms come from the caller (Input.Masks).
var useArabicJoining = map[string]bool{
	"Adlm": true, "Chrs": true, "Rohg": true, "Mand": true, "Mani": true, "Mong": true, "Nkoo": true,
	"Ougr": true, "Phag": true, "Phlp": true, "Sogd": true, "Syrc": true,
}

type usePlan struct {
	rphf  uint32
	topo  [4]uint32 // isol, init, medi, fina
	topoA uint32
}

var useShaper = shaperDef{
	name: "use",
	collectFeatures: func(b *mapBuilder, p *Plan) {
		b.addGSUBPause(setupSyllablesUSE)
		b.enableFeature("locl", fPerSyllable)
		b.enableFeature("ccmp", fPerSyllable)
		b.enableFeature("nukt", fPerSyllable)
		b.enableFeature("akhn", fManualZWJ|fPerSyllable)
		b.addGSUBPause(clearSubstitutionFlags)
		b.addFeature("rphf", fManualZWJ|fPerSyllable, 1)
		b.addGSUBPause(recordRphfUSE)
		b.addGSUBPause(clearSubstitutionFlags)
		b.enableFeature("pref", fManualZWJ|fPerSyllable)
		b.addGSUBPause(recordPrefUSE)
		for _, tag := range []string{"rkrf", "abvf", "blwf", "half", "pstf", "vatu", "cjct"} {
			b.enableFeature(tag, fManualZWJ|fPerSyllable)
		}
		b.addGSUBPause(reorderUSE)
		b.addGSUBPause(nil)
		for _, tag := range []string{"isol", "init", "medi", "fina"} {
			b.addFeature(tag, fNone, 1)
		}
		b.addGSUBPause(nil)
		for _, tag := range []string{"abvs", "blws", "haln", "pres", "psts"} {
			b.enableFeature(tag, fManualZWJ)
		}
	},
	dataCreate: func(p *Plan) any {
		up := &usePlan{rphf: p.mask1("rphf")}
		if !useArabicJoining[p.script] {
			for i, tag := range []string{"isol", "init", "medi", "fina"} {
				m := p.mask1(tag)
				if m == p.globalMask {
					m = 0
				}
				up.topo[i] = m
				up.topoA |= m
			}
		}
		return up
	},
	preprocessText: func(s *shaper) { s.vowelConstraintsPreprocess() },
	compose: func(s *shaper, a, b rune) (rune, bool) {
		if isUnicodeMark(a) {
			return 0, false
		}
		return unormCompose(a, b)
	},
	setupMasks: func(s *shaper) {
		for i := range s.buf {
			s.buf[i].shCat = useCategory(s.buf[i].cp)
		}
	},
	norm:      normComposedDiacriticsNoShortCircuit,
	zeroMarks: zeroMarksEarly,
}

func clearSubstitutionFlags(s *shaper) {
	for i := range s.buf {
		s.buf[i].substituted = false
	}
}

func setupSyllablesUSE(s *shaper) {
	// The machine skips CGJ and ZWNJ before marks.
	var cats []uint8
	var index []int
	for i := range s.buf {
		c := s.buf[i].shCat
		if c == useCatCGJ {
			continue
		}
		if c == useCatZWNJ {
			skip := false
			for j := i + 1; j < len(s.buf); j++ {
				if s.buf[j].shCat != useCatCGJ {
					skip = s.buf[j].unicodeMark
					break
				}
			}
			if skip {
				continue
			}
		}
		cats = append(cats, c)
		index = append(index, i)
	}
	s.brokenSyllable = s.findSyllablesIndexed(useMachine, cats, index)
	up := s.shaperData.(*usePlan)
	// Repha.
	if up.rphf != 0 {
		s.forEachSyllable(func(start, end int) int {
			limit := min(3, end-start)
			if s.buf[start].shCat == useCatR {
				limit = 1
			}
			for i := start; i < start+limit; i++ {
				s.buf[i].mask |= up.rphf
			}
			return end
		})
	}
	// Topographical masks.
	if up.topoA == 0 {
		return
	}
	const (
		formIsol = iota
		formInit
		formMedi
		formFina
		formNone
	)
	other := ^up.topoA
	lastStart, lastForm := 0, formNone
	s.forEachSyllable(func(start, end int) int {
		switch s.buf[start].syllable & 0x0f {
		case useHieroglyphCluster, useNonCluster:
			lastForm = formNone
		default:
			join := lastForm == formFina || lastForm == formIsol
			if join {
				if lastForm == formFina {
					lastForm = formMedi
				} else {
					lastForm = formInit
				}
				for i := lastStart; i < start; i++ {
					s.buf[i].mask = s.buf[i].mask&other | up.topo[lastForm]
				}
			}
			lastForm = formIsol
			if join {
				lastForm = formFina
			}
			for i := start; i < end; i++ {
				s.buf[i].mask = s.buf[i].mask&other | up.topo[lastForm]
			}
		}
		lastStart = start
		return end
	})
}

func recordRphfUSE(s *shaper) {
	mask := s.shaperData.(*usePlan).rphf
	if mask == 0 {
		return
	}
	s.forEachSyllable(func(start, end int) int {
		// Mark a substituted repha as R.
		for i := start; i < end && s.buf[i].mask&mask != 0; i++ {
			if s.buf[i].substituted {
				s.buf[i].shCat = useCatR
				break
			}
		}
		return end
	})
}

func recordPrefUSE(s *shaper) {
	s.forEachSyllable(func(start, end int) int {
		// Mark a substituted pref as VPre, as they behave the same way.
		for i := start; i < end; i++ {
			if s.buf[i].substituted {
				s.buf[i].shCat = useCatVPre
				break
			}
		}
		return end
	})
}

func isHalantUSE(g *Glyph) bool {
	return (g.shCat == useCatH || g.shCat == useCatHVM || g.shCat == useCatIS) && !g.ligated
}

const usePostBaseFlags = 1<<useCatFAbv | 1<<useCatFBlw | 1<<useCatFPst | 1<<useCatFMAbv | 1<<useCatFMBlw |
	1<<useCatFMPst | 1<<useCatMAbv | 1<<useCatMBlw | 1<<useCatMPst | 1<<useCatMPre | 1<<useCatVAbv |
	1<<useCatVBlw | 1<<useCatVPst | 1<<useCatVPre | 1<<useCatVMAbv | 1<<useCatVMBlw | 1<<useCatVMPst |
	1<<useCatVMPre

func reorderUSE(s *shaper) {
	if s.brokenSyllable {
		s.insertDottedCircles(useBrokenCluster, useCatB, useCatR, -1)
	}
	s.forEachSyllable(func(start, end int) int {
		s.reorderSyllableUSE(start, end)
		return end
	})
}

func (s *shaper) reorderSyllableUSE(start, end int) {
	switch s.buf[start].syllable & 0x0f {
	case useViramaTerminatedCluster, useSakotTerminatedCluster, useStandardCluster, useSymbolCluster, useBrokenCluster:
	default:
		return
	}
	info := s.buf
	// Move a repha forward, before the first post-base glyph.
	if info[start].shCat == useCatR && end-start > 1 {
		for i := start + 1; i < end; i++ {
			postBase := flag(info[i].shCat)&usePostBaseFlags != 0 || isHalantUSE(&info[i])
			if postBase || i == end-1 {
				if postBase {
					i--
				}
				s.mergeClusters(start, i+1)
				s.moveGlyph(start, i)
				break
			}
		}
	}
	// Move pre-base vowels back.
	j := start
	for i := start; i < end; i++ {
		if isHalantUSE(&info[i]) {
			j = i + 1
		} else if flag(info[i].shCat)&(1<<useCatVPre|1<<useCatVMPre) != 0 && info[i].ligComp == 0 && j < i {
			s.mergeClusters(j, i+1)
			s.moveGlyph(i, j)
		}
	}
}
