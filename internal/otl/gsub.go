package otl

import "math/bits"

// GSUB lookup application.

// applyLookupAll applies a lookup to the whole buffer.
func (s *shaper) applyLookupAll(t *layoutTable, ref lookupRef) {
	l := t.lookup(ref.index)
	if l == nil || l.typ == 0 {
		return
	}
	s.ref = ref
	s.passLen = len(s.buf)
	m := s.inputMatcher(t, l, ref)
	if !t.gpos && l.typ == 8 {
		for i := len(s.buf) - 1; i >= 0; i-- {
			g := &s.buf[i]
			if g.mask&ref.mask == 0 || m.ignoredByFlag(g) {
				continue
			}
			for _, so := range l.subtables {
				if s.reverseChain(t, m, so, i) {
					break
				}
			}
		}
		return
	}
	for i := 0; i < len(s.buf); {
		g := &s.buf[i]
		if g.mask&ref.mask == 0 || m.ignoredByFlag(g) {
			i++
			continue
		}
		next, ok := s.applyAt(t, l, m, i)
		if !ok {
			i++
			continue
		}
		if next <= i {
			next = i + 1
		}
		i = next
	}
}

// applyAt applies the first matching subtable of a lookup at position i,
// returning the position to continue at.
func (s *shaper) applyAt(t *layoutTable, l *lookup, m *matcher, i int) (int, bool) {
	s.depth++
	defer func() { s.depth-- }()
	if s.depth > 16 {
		return 0, false
	}
	for _, so := range l.subtables {
		var next int
		var ok bool
		if t.gpos {
			next, ok = s.applyGPOS(t, l, m, so, i)
		} else {
			next, ok = s.applyGSUB(t, l.typ, m, so, i)
		}
		if ok {
			return next, true
		}
	}
	return 0, false
}

func (s *shaper) applyGSUB(t *layoutTable, typ uint16, m *matcher, so, i int) (int, bool) {
	d := t.d
	g := s.buf[i].ID
	switch typ {
	case 1: // single
		ci := d.coverage(so+int(d.u16(so+2)), g)
		if ci < 0 {
			return 0, false
		}
		switch d.u16(so) {
		case 1:
			s.setGlyph(i, g+d.u16(so+4), 0)
		case 2:
			if ci >= int(d.u16(so+4)) {
				return 0, false
			}
			s.setGlyph(i, d.u16(so+6+2*ci), 0)
		default:
			return 0, false
		}
		return i + 1, true
	case 2: // multiple
		ci := d.coverage(so+int(d.u16(so+2)), g)
		if ci < 0 || ci >= int(d.u16(so+4)) {
			return 0, false
		}
		seq := so + int(d.u16(so+6+2*ci))
		n := int(d.u16(seq))
		return s.multiple(i, d, seq+2, n), true
	case 3: // alternate
		ci := d.coverage(so+int(d.u16(so+2)), g)
		if ci < 0 || ci >= int(d.u16(so+4)) {
			return 0, false
		}
		set := so + int(d.u16(so+6+2*ci))
		n := int(d.u16(set))
		mask := s.ref.mask
		value := int((mask & s.buf[i].mask) >> bits.TrailingZeros32(mask))
		if value < 1 || value > n {
			return 0, false
		}
		s.setGlyph(i, d.u16(set+2*value), 0)
		return i + 1, true
	case 4: // ligature
		return s.ligature(d, m, so, i)
	case 5:
		return s.context(t, m, so, i)
	case 6:
		return s.chainContext(t, m, so, i)
	}
	return 0, false
}

// multiple replaces buf[i] by n glyphs read at off.
func (s *shaper) multiple(i int, d data, off, n int) int {
	if n == 1 {
		s.setGlyph(i, d.u16(off), 0)
		return i + 1
	}
	orig := s.buf[i]
	if n == 0 {
		// Deletion (hb_buffer_t::delete_glyph): unless a neighbor shares
		// the cluster, it is merged backward, or forward at the start.
		c := s.buf[i].Cluster
		switch {
		case i+1 < len(s.buf) && s.buf[i+1].Cluster == c, i > 0 && s.buf[i-1].Cluster == c:
		case i > 0:
			if old := s.buf[i-1].Cluster; c < old {
				for k := i; k > 0 && s.buf[k-1].Cluster == old; k-- {
					s.buf[k-1].Cluster = c
				}
			}
		case i+1 < len(s.buf):
			s.mergeClusters(i, i+2)
		}
		s.buf = append(s.buf[:i], s.buf[i+1:]...)
		return i
	}
	ng := make([]Glyph, n)
	for k := 0; k < n; k++ {
		ng[k] = orig
		ng[k].ID = d.u16(off + 2*k)
		if k > 0 {
			ng[k].cp = 0
		}
		ng[k].multiplied = true
		ng[k].substituted = true
		if orig.ligID == 0 {
			// Components of a glyph attached to a ligature keep that.
			ng[k].ligComp = uint8(k & 0x0f)
		}
		klass := uint8(0)
		if orig.props&propLig != 0 {
			klass = propBase
		}
		s.setProps(&ng[k], klass)
	}
	rest := append([]Glyph(nil), s.buf[i+1:]...)
	s.buf = append(append(s.buf[:i], ng...), rest...)
	return i + n
}

func (s *shaper) ligature(d data, m *matcher, so, i int) (int, bool) {
	ci := d.coverage(so+int(d.u16(so+2)), s.buf[i].ID)
	if ci < 0 || ci >= int(d.u16(so+4)) {
		return 0, false
	}
	set := so + int(d.u16(so+6+2*ci))
	n := int(d.u16(set))
	for k := 0; k < n; k++ {
		lo := set + int(d.u16(set+2+2*k))
		lig := d.u16(lo)
		count := int(d.u16(lo + 2))
		pos, ok := m.matchInput(i, count, func(g uint16, k int) bool { return g == d.u16(lo+4+2*(k-1)) })
		if !ok || s.spansBoundary(pos) {
			continue
		}
		s.ligate(pos, lig)
		return i + 1, true
	}
	return 0, false
}

// spansBoundary reports whether a ligature of the glyphs at pos would
// join characters across a boundary of Input.NoLigature.
func (s *shaper) spansBoundary(pos []int) bool {
	for k := pos[0] + 1; k <= pos[len(pos)-1]; k++ {
		if s.buf[k].noLig {
			return true
		}
	}
	return false
}

// ligate replaces the glyphs at pos by a ligature glyph.
func (s *shaper) ligate(pos []int, lig uint16) {
	first, last := pos[0], pos[len(pos)-1]
	// As in HarfBuzz's ligate_input: a base or mark followed by marks
	// keeps its ligature properties; other ligatures get a new ID.
	isBaseLig := s.buf[first].props&propBase != 0
	isMarkLig := s.buf[first].props&propMark != 0
	for _, p := range pos[1:] {
		if s.buf[p].props&propMark == 0 {
			isBaseLig, isMarkLig = false, false
			break
		}
	}
	isLig := !isBaseLig && !isMarkLig
	numComps := func(g *Glyph) int {
		if g.props&propLig != 0 && g.ligID != 0 && g.ligComps > 0 {
			return int(g.ligComps)
		}
		return 1
	}
	total := 0
	for _, p := range pos {
		total += numComps(&s.buf[p])
	}
	var ligID uint8
	klass := uint8(0)
	if isLig {
		klass = propLig
		s.nextLigID++
		if s.nextLigID == 0 {
			s.nextLigID = 1
		}
		ligID = s.nextLigID
	}
	s.mergeClusters(first, last+1)
	isComponent := map[int]bool{}
	for _, p := range pos {
		isComponent[p] = true
	}
	lastLig := s.buf[first].ligID
	lastNum := numComps(&s.buf[first])
	soFar := lastNum
	for j := first + 1; j <= last; j++ {
		g := &s.buf[j]
		if isComponent[j] {
			lastLig = g.ligID
			lastNum = numComps(g)
			soFar += lastNum
			continue
		}
		if isLig {
			// Glyphs between components belong to the component before them.
			comp := int(g.ligComp)
			if comp == 0 {
				comp = lastNum
			}
			g.ligID = ligID
			g.ligComp = uint8(soFar - lastNum + min(comp, lastNum))
		}
	}
	// Marks after the ligature that belonged to its last component.
	if !isMarkLig && lastLig != 0 {
		for j := last + 1; j < len(s.buf) && s.buf[j].ligID == lastLig; j++ {
			comp := int(s.buf[j].ligComp)
			if comp == 0 {
				break
			}
			s.buf[j].ligID = ligID
			s.buf[j].ligComp = uint8(soFar - lastNum + min(comp, lastNum))
		}
	}
	g := &s.buf[first]
	g.ID = lig
	g.cp = 0
	if isLig {
		g.ligID = ligID
		g.ligComp = 0
		g.ligComps = uint8(min(total, 15))
	}
	g.multiplied = false
	g.ligated = true
	g.substituted = true
	s.setProps(g, klass)
	// Remove the other components.
	out := s.buf[:first+1]
	for j := first + 1; j < len(s.buf); j++ {
		if j <= last && isComponent[j] {
			continue
		}
		out = append(out, s.buf[j])
	}
	s.buf = out
}

// applyNested applies the lookups of a context match.
func (s *shaper) applyNested(t *layoutTable, pos []int, records data, roff, n int) int {
	end := pos[len(pos)-1] + 1
	for r := 0; r < n; r++ {
		seq := int(records.u16(roff + 4*r))
		li := int(records.u16(roff + 4*r + 2))
		if seq >= len(pos) {
			continue
		}
		p := pos[seq]
		if p >= len(s.buf) {
			continue
		}
		l := t.lookup(li)
		if l == nil || l.typ == 0 {
			continue
		}
		m := s.inputMatcher(t, l, s.ref)
		if m.ignoredByFlag(&s.buf[p]) {
			continue
		}
		before := len(s.buf)
		if _, ok := s.applyAt(t, l, m, p); !ok {
			continue
		}
		delta := len(s.buf) - before
		if delta != 0 {
			end += delta
			for k := seq + 1; k < len(pos); k++ {
				pos[k] += delta
			}
		}
	}
	return end
}

// context applies a (GSUB type 5 / GPOS type 7) context subtable.
func (s *shaper) context(t *layoutTable, m *matcher, so, i int) (int, bool) {
	d := t.d
	g := s.buf[i].ID
	cm := m
	switch d.u16(so) {
	case 1:
		ci := d.coverage(so+int(d.u16(so+2)), g)
		if ci < 0 || ci >= int(d.u16(so+4)) {
			return 0, false
		}
		set := so + int(d.u16(so+6+2*ci))
		n := int(d.u16(set))
		for k := 0; k < n; k++ {
			r := set + int(d.u16(set+2+2*k))
			count := int(d.u16(r))
			nl := int(d.u16(r + 2))
			pos, ok := cm.matchInput(i, count, func(g uint16, k int) bool { return g == d.u16(r+4+2*(k-1)) })
			if ok {
				return s.applyNested(t, pos, d, r+4+2*(count-1), nl), true
			}
		}
	case 2:
		if d.coverage(so+int(d.u16(so+2)), g) < 0 {
			return 0, false
		}
		cd := so + int(d.u16(so+4))
		c := d.class(cd, g)
		if c >= int(d.u16(so+6)) {
			return 0, false
		}
		so2 := d.u16(so + 8 + 2*c)
		if so2 == 0 {
			return 0, false
		}
		set := so + int(so2)
		n := int(d.u16(set))
		for k := 0; k < n; k++ {
			r := set + int(d.u16(set+2+2*k))
			count := int(d.u16(r))
			nl := int(d.u16(r + 2))
			pos, ok := cm.matchInput(i, count, func(g uint16, k int) bool { return d.class(cd, g) == int(d.u16(r+4+2*(k-1))) })
			if ok {
				return s.applyNested(t, pos, d, r+4+2*(count-1), nl), true
			}
		}
	case 3:
		count := int(d.u16(so + 2))
		nl := int(d.u16(so + 4))
		if count == 0 || d.coverage(so+int(d.u16(so+6)), g) < 0 {
			return 0, false
		}
		pos, ok := cm.matchInput(i, count, func(g uint16, k int) bool { return d.coverage(so+int(d.u16(so+6+2*k)), g) >= 0 })
		if ok {
			return s.applyNested(t, pos, d, so+6+2*count, nl), true
		}
	}
	return 0, false
}

// chainContext applies a (GSUB type 6 / GPOS type 8) chained context
// subtable.
func (s *shaper) chainContext(t *layoutTable, m *matcher, so, i int) (int, bool) {
	d := t.d
	g := s.buf[i].ID
	cm := m
	xm := m.contextMatcher(s.ref.autoZWNJ)
	switch d.u16(so) {
	case 1:
		ci := d.coverage(so+int(d.u16(so+2)), g)
		if ci < 0 || ci >= int(d.u16(so+4)) {
			return 0, false
		}
		set := so + int(d.u16(so+6+2*ci))
		n := int(d.u16(set))
		fast := s.chainFastPath(m, i, n)
		for k := 0; k < n; k++ {
			r := set + int(d.u16(set+2+2*k))
			nb := int(d.u16(r))
			bt := r + 2
			ip := bt + 2*nb
			ni := int(d.u16(ip))
			la := ip + 2 + 2*(ni-1)
			nla := int(d.u16(la))
			lr := la + 2 + 2*nla
			nl := int(d.u16(lr))
			if !fast.accepts(ni, nla, func(j, k int) bool { return s.buf[j].ID == d.u16(ip+2+2*k) },
				func(j, k int) bool { return s.buf[j].ID == d.u16(la+2+2*k) }) {
				continue
			}
			pos, ok := cm.matchInput(i, ni, func(g uint16, k int) bool { return g == d.u16(ip+2+2*(k-1)) })
			if !ok {
				continue
			}
			if !xm.matchBacktrack(i, nb, func(g uint16, k int) bool { return g == d.u16(bt+2*k) }) {
				continue
			}
			if !xm.matchLookahead(i, pos[len(pos)-1], nla, func(g uint16, k int) bool { return g == d.u16(la+2+2*k) }) {
				continue
			}
			return s.applyNested(t, pos, d, lr+2, nl), true
		}
	case 2:
		if d.coverage(so+int(d.u16(so+2)), g) < 0 {
			return 0, false
		}
		bcd := so + int(d.u16(so+4))
		icd := so + int(d.u16(so+6))
		lcd := so + int(d.u16(so+8))
		c := d.class(icd, g)
		if c >= int(d.u16(so+10)) {
			return 0, false
		}
		so2 := d.u16(so + 12 + 2*c)
		if so2 == 0 {
			return 0, false
		}
		set := so + int(so2)
		n := int(d.u16(set))
		fast := s.chainFastPath(m, i, n)
		for k := 0; k < n; k++ {
			r := set + int(d.u16(set+2+2*k))
			nb := int(d.u16(r))
			bt := r + 2
			ip := bt + 2*nb
			ni := int(d.u16(ip))
			la := ip + 2 + 2*(ni-1)
			nla := int(d.u16(la))
			lr := la + 2 + 2*nla
			nl := int(d.u16(lr))
			if !fast.accepts(ni, nla, func(j, k int) bool { return d.class(icd, s.buf[j].ID) == int(d.u16(ip+2+2*k)) },
				func(j, k int) bool { return d.class(lcd, s.buf[j].ID) == int(d.u16(la+2+2*k)) }) {
				continue
			}
			pos, ok := cm.matchInput(i, ni, func(g uint16, k int) bool { return d.class(icd, g) == int(d.u16(ip+2+2*(k-1))) })
			if !ok {
				continue
			}
			if !xm.matchBacktrack(i, nb, func(g uint16, k int) bool { return d.class(bcd, g) == int(d.u16(bt+2*k)) }) {
				continue
			}
			if !xm.matchLookahead(i, pos[len(pos)-1], nla, func(g uint16, k int) bool { return d.class(lcd, g) == int(d.u16(la+2+2*k)) }) {
				continue
			}
			return s.applyNested(t, pos, d, lr+2, nl), true
		}
	case 3:
		nb := int(d.u16(so + 2))
		bt := so + 4
		ip := bt + 2*nb
		ni := int(d.u16(ip))
		la := ip + 2 + 2*ni
		nla := int(d.u16(la))
		lr := la + 2 + 2*nla
		nl := int(d.u16(lr))
		if ni == 0 || d.coverage(so+int(d.u16(ip+2)), g) < 0 {
			return 0, false
		}
		pos, ok := cm.matchInput(i, ni, func(g uint16, k int) bool { return d.coverage(so+int(d.u16(ip+2+2*k)), g) >= 0 })
		if !ok {
			return 0, false
		}
		if !xm.matchBacktrack(i, nb, func(g uint16, k int) bool { return d.coverage(so+int(d.u16(bt+2*k)), g) >= 0 }) {
			return 0, false
		}
		if !xm.matchLookahead(i, pos[len(pos)-1], nla, func(g uint16, k int) bool { return d.coverage(so+int(d.u16(la+2+2*k)), g) >= 0 }) {
			return 0, false
		}
		return s.applyNested(t, pos, d, lr+2, nl), true
	}
	return 0, false
}

// reverseChain applies a reverse chaining single substitution at i.
func (s *shaper) reverseChain(t *layoutTable, m *matcher, so, i int) bool {
	d := t.d
	ci := d.coverage(so+int(d.u16(so+2)), s.buf[i].ID)
	if ci < 0 {
		return false
	}
	nb := int(d.u16(so + 4))
	bt := so + 6
	la := bt + 2*nb
	nla := int(d.u16(la))
	sub := la + 2 + 2*nla
	xm := m.contextMatcher(s.ref.autoZWNJ)
	if !xm.matchBacktrack(i, nb, func(g uint16, k int) bool { return d.coverage(so+int(d.u16(bt+2*k)), g) >= 0 }) {
		return false
	}
	if !xm.matchLookahead(i, i, nla, func(g uint16, k int) bool { return d.coverage(so+int(d.u16(la+2+2*k)), g) >= 0 }) {
		return false
	}
	if ci >= int(d.u16(sub)) {
		return false
	}
	s.setGlyph(i, d.u16(sub+2+2*ci), 0)
	return true
}

// chainFast is HarfBuzz's fast path for chained rule sets of more than
// four rules: the first two glyphs after the current one, found with the
// input matcher, prefilter the rules. Joiners the context matcher would
// skip can thus make rules fail, like in HarfBuzz.
type chainFast struct {
	on            bool
	first, second int // -1 if none
}

func (s *shaper) chainFastPath(m *matcher, i, rules int) chainFast {
	if rules <= 4 {
		return chainFast{}
	}
	always := func(*Glyph) bool { return true }
	m.reset(true, i)
	f := chainFast{on: true, first: m.nextMatch(i, always), second: -1}
	if f.first >= 0 {
		if m.maySkip(&s.buf[f.first]) != skipNo {
			return chainFast{} // slow path
		}
		if j := m.nextMatch(f.first, always); j >= 0 && m.maySkip(&s.buf[j]) == skipNo {
			f.second = j
		}
	}
	return f
}

// accepts reports whether a rule with ni input glyphs (with the current
// one) and nla lookahead glyphs passes the prefilter. in(j, k) matches
// glyph j against the k-th input value after the first one, la(j, k)
// against the k-th lookahead value.
func (f chainFast) accepts(ni, nla int, in, la func(j, k int) bool) bool {
	if !f.on {
		return true
	}
	if f.first < 0 {
		return ni <= 1 && nla == 0
	}
	n := max(ni, 1)
	if n > 1 {
		if !in(f.first, 0) {
			return false
		}
	} else if nla > 0 && !la(f.first, 0) {
		return false
	}
	if f.second < 0 {
		return true
	}
	if n > 2 {
		return in(f.second, 1)
	}
	return nla <= 2-n || la(f.second, 2-n)
}
