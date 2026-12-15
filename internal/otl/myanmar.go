package otl

// The Myanmar shaper, ported from HarfBuzz 8.3 (hb-ot-shaper-myanmar.cc,
// Old MIT license, see LICENSE.harfbuzz).

var myanmarShaper = shaperDef{
	name: "myanmar",
	collectFeatures: func(b *mapBuilder, p *Plan) {
		b.addGSUBPause(func(s *shaper) { s.brokenSyllable = s.findSyllables(myanmarMachine) })
		b.enableFeature("locl", fPerSyllable)
		b.enableFeature("ccmp", fPerSyllable)
		b.addGSUBPause(reorderMyanmar)
		for _, tag := range []string{"rphf", "pref", "blwf", "pstf"} {
			b.enableFeature(tag, fManualZWJ|fPerSyllable)
			b.addGSUBPause(nil)
		}
		b.addGSUBPause(nil)
		for _, tag := range []string{"pres", "abvs", "blws", "psts"} {
			b.enableFeature(tag, fManualZWJ)
		}
	},
	setupMasks: func(s *shaper) {
		for i := range s.buf {
			s.buf[i].shCat = uint8(indicCategories(s.buf[i].cp))
		}
	},
	norm:      normComposedDiacriticsNoShortCircuit,
	zeroMarks: zeroMarksEarly,
}

const consonantFlagsMyanmar = 1<<myanmarCatC | 1<<myanmarCatCS | 1<<myanmarCatRa | 1<<myanmarCatIV |
	1<<myanmarCatGB | 1<<myanmarCatDOTTEDCIRCLE

func reorderMyanmar(s *shaper) {
	if s.brokenSyllable {
		s.insertDottedCircles(myanmarBrokenCluster, myanmarCatDOTTEDCIRCLE, -1, -1)
	}
	s.forEachSyllable(func(start, end int) int {
		switch s.buf[start].syllable & 0x0f {
		case myanmarBrokenCluster, myanmarConsonantSyllable:
			s.reorderConsonantSyllableMyanmar(start, end)
		}
		return end
	})
}

func (s *shaper) reorderConsonantSyllableMyanmar(start, end int) {
	info := s.buf
	base := end
	hasReph := false
	limit := start
	if start+3 <= end && info[start].shCat == myanmarCatRa && info[start+1].shCat == myanmarCatAs &&
		info[start+2].shCat == myanmarCatH {
		limit += 3
		base = start
		hasReph = true
	}
	if !hasReph {
		base = limit
	}
	for i := limit; i < end; i++ {
		if isOneOf(&info[i], consonantFlagsMyanmar) {
			base = i
			break
		}
	}
	i := start
	if hasReph {
		for ; i < start+3; i++ {
			info[i].shPos = posAfterMain
		}
	}
	for ; i < base; i++ {
		info[i].shPos = posPreC
	}
	if i < end {
		info[i].shPos = posBaseC
		i++
	}
	pos := uint8(posAfterMain)
	for ; i < end; i++ {
		c := info[i].shCat
		switch {
		case c == myanmarCatMR:
			info[i].shPos = posPreC
		case c == myanmarCatVPre:
			info[i].shPos = posPreM
		case c == myanmarCatVS:
			info[i].shPos = info[i-1].shPos
		case pos == posAfterMain && c == myanmarCatVBlw:
			pos = posBelowC
			info[i].shPos = pos
		case pos == posBelowC && c == myanmarCatA:
			info[i].shPos = posBeforeSub
		case pos == posBelowC && c == myanmarCatVBlw:
			info[i].shPos = pos
		case pos == posBelowC && c != myanmarCatA:
			pos = posAfterSub
			info[i].shPos = pos
		default:
			info[i].shPos = pos
		}
	}
	s.sortMerge(start, end)
	// Flip the left-matra sequence.
	first, last := end, end
	for i := start; i < end; i++ {
		if info[i].shPos == posPreM {
			if first == end {
				first = i
			}
			last = i
		}
	}
	if first < last {
		s.reverseRange(first, last+1)
		i := first
		for j := i; j <= last; j++ {
			if info[j].shCat == myanmarCatVPre {
				s.reverseRange(i, j+1)
				i = j + 1
			}
		}
	}
}

// sortMerge sorts [start, end) by shaper position, merging the clusters of
// moved glyphs (hb_buffer_t::sort).
func (s *shaper) sortMerge(start, end int) {
	for i := start + 1; i < end; i++ {
		j := i
		for j > start && s.buf[j-1].shPos > s.buf[i].shPos {
			j--
		}
		if i == j {
			continue
		}
		s.mergeClusters(j, i+1)
		s.moveGlyph(i, j)
	}
}
