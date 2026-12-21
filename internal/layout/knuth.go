package layout

import (
	"container/heap"
	"encoding/binary"
	"hash/fnv"
	"math"

	"github.com/esoteric-programmer/shiplap/internal/css"
)

// Paragraph-wide line breaking for text-wrap-style: pretty (Knuth and
// Plass, as TeX's line_break).
//
// From the start of a line, the breaks of the rest of the paragraph are
// chosen together: a forward dynamic program over the break positions
// keeps, for each position, line number class, fitness class of the
// line ending there and run of hyphenated lines, the best total of
// demerits (TeX's active nodes). A position stops being active when the
// next lines cannot reach beyond it: only the candidates of one line are
// measured from each position, so the work grows linearly with the
// length of the paragraph, without a window. The lines are rated like
// the windowed rating (badness, hyphen penalties, consecutive hyphens,
// changes of tightness, a hyphen at the end of the page), with TeX's
// \finalhyphendemerits and a short last line. Like TeX, the first pass
// only takes lines within TeX's tolerance (badness 200); when no sequence
// of such lines exists, a second pass uses the larger tolerance of the
// windowed rating (800), and a last pass any lines, their badness capped
// at TeX's infinite badness (10000), as with LaTeX's \sloppy (tolerance
// 9999). (\emergencystretch, which \sloppy adds, rates loose lines as
// tighter than they are set: it gave looser paragraphs.)
//
// The program assumes that all the following lines have the width of the
// line it starts on, and that each line is one strut high (for the end
// of the page, which is only rated when it is at most 8 lines away: line
// numbers up to it are part of the states). Each line follows the plan while its width and its place
// on the page are those that were assumed; otherwise the rest of the
// paragraph is planned again from that line. Paragraphs planned again too
// often, or too long to plan, use the windowed rating.

const (
	finalHyphen  = 5000 // TeX's \finalhyphendemerits
	texTolerance = 200  // TeX's \tolerance
	// hyphenatedLastLine rates a last line that only holds the end of a
	// hyphenated word ("Kanti-" / "ne.").
	hyphenatedLastLine = 2e8 // more than a line of infinite badness
	maxReplans         = 4
	maxPageLines       = 8 // lines to the end of the page rated for hyphens
	maxKPStates        = 200000
)

// kpKey is a state of the program: a line starts at pos, after line
// lines (counted up to the end of the page), the previous line having
// fitness class fit and ending a run of run hyphenated lines.
type kpKey struct {
	pos            int
	line, fit, run int
}

type kpState struct {
	key   kpKey
	score float64
	prev  *kpState
	cand  breakCand // the line ending at key.pos
	final bool      // the last line of the paragraph
}

// kpPlan is the chosen breaks of the rest of a paragraph.
type kpPlan struct {
	avail, indent0 float64
	pageLast       int            // index of the last line of the page, -1 if none
	end            int            // encoded end of the planned lines
	lines          map[int]kpLine // by encoded start position
}

type kpLine struct {
	cand  breakCand
	index int  // line number from the start of the plan
	final bool // the last line, which ends the paragraph
}

type kpHeap []*kpState

func (h kpHeap) Len() int { return len(h) }
func (h kpHeap) Less(i, j int) bool {
	a, b := h[i].key, h[j].key
	if a.pos != b.pos {
		return a.pos < b.pos
	}
	return a.line < b.line
}
func (h kpHeap) Swap(i, j int)  { h[i], h[j] = h[j], h[i] }
func (h *kpHeap) Push(x any)    { *h = append(*h, x.(*kpState)) }
func (h *kpHeap) Pop() any      { old := *h; x := old[len(old)-1]; *h = old[:len(old)-1]; return x }
func (h kpHeap) empty() bool    { return len(h) == 0 }
func (h *kpHeap) pop() *kpState { return heap.Pop(h).(*kpState) }

// planned returns the planned end of the line starting at start, planning
// the rest of the paragraph if needed.
func (it *lineIterator) planned(start linePos, indent, avail, y float64) (breakCand, bool) {
	if it.kpFailed {
		return breakCand{}, false
	}
	if !it.page.set {
		it.page = pageStart{set: true, pos: start, indent: indent, avail: avail, fit: it.prevFit, run: it.hyphRun, lines: it.count}
	}
	strutH, _ := it.c.strut(it.src.Style)
	pageLast := it.pageLast(y, strutH)
	if it.plan == nil {
		// The plan of an earlier layout of the paragraph, or of its
		// lines on the previous pages.
		it.plan = it.c.kpPlans[it.kpCacheKey()]
	}
	if p := it.plan; p != nil {
		// (A planned last line is only laid out when the rest of the
		// paragraph fits: otherwise the plan is wrong.)
		if l, ok := p.lines[encodePos(start)]; ok && !l.final && p.avail == avail &&
			(l.index == 0 && indent == p.indent0 || l.index > 0 && indent == 0) &&
			// The place on the page must be the assumed one for the
			// rating of a hyphen at the end of the page.
			(p.pageLast < 0 || (pageLast == 0) == (l.index == p.pageLast)) {
			return l.cand, true
		}
		if encodePos(start) < p.end {
			// The line is not the one that was assumed.
			if it.replans >= maxReplans {
				it.kpFailed = true
				return breakCand{}, false
			}
			it.replans++
		}
	}
	if pageLast > maxPageLines {
		// Lines numbered up to the end of the page multiply the
		// states: only an end of the page within a few lines is rated.
		pageLast = -1
	}
	p := it.planFrom(start, indent, avail, pageLast)
	if p == nil {
		it.kpFailed = true
		return breakCand{}, false
	}
	it.plan = p
	if it.c.kpPlans == nil {
		it.c.kpPlans = map[kpCacheKey]*kpPlan{}
	}
	it.c.kpPlans[it.kpCacheKey()] = p
	l, ok := p.lines[encodePos(start)]
	return l.cand, ok
}

// kpCacheKey identifies the paragraph of a line iterator: its line box
// and a hash of its content.
type kpCacheKey struct {
	src  *Box
	hash uint64
}

func (it *lineIterator) kpCacheKey() kpCacheKey {
	if it.kpHash == 0 {
		h := fnv.New64a()
		var buf [8]byte
		for i := range it.fl.items {
			item := &it.fl.items[i]
			binary.LittleEndian.PutUint64(buf[:], uint64(item.kind)<<32|uint64(i))
			_, _ = h.Write(buf[:])
			if item.kind == itText && item.shaped != nil {
				_, _ = h.Write([]byte(string(item.shaped.Runes)))
				binary.LittleEndian.PutUint64(buf[:], math.Float64bits(item.shaped.Pos[len(item.shaped.Runes)]))
				_, _ = h.Write(buf[:])
			}
		}
		it.kpHash = h.Sum64() | 1
	}
	return kpCacheKey{it.src, it.kpHash}
}

// pageLast returns the index of the last line of the page counted from
// the line at y (each line one strut high), or -1.
func (it *lineIterator) pageLast(y, strutH float64) int {
	if it.c.PageBottom <= 0 || strutH <= 0 {
		return -1
	}
	limit := it.c.PageBottom - it.bottomSpace + 1e-6
	for j := 0; j < 10000; j++ {
		if y+float64(j+2)*strutH > limit {
			return j
		}
	}
	return -1
}

// planFrom chooses the breaks from start to the end of the paragraph (or
// its next forced break).
func (it *lineIterator) planFrom(start linePos, indent, avail float64, pageLast int) *kpPlan {
	// TeX's passes: within its tolerance (200), within ours (800), and
	// then any lines (LaTeX's \sloppy).
	defer func() { it.tolerance = 0 }()
	for pass := 0; pass < 3; pass++ {
		it.tolerance = []float64{texTolerance, prettyTolerance, sloppyTolerance}[pass]
		final, ok := it.kpRun(start, indent, avail, pageLast)
		if !ok {
			return nil
		}
		if final == nil || final.score >= hyphenatedLastLine && pass < 2 {
			// The next pass may avoid a last line holding only the end
			// of a hyphenated word.
			continue
		}
		p := &kpPlan{avail: avail, indent0: indent, pageLast: pageLast, end: final.key.pos, lines: map[int]kpLine{}}
		var chain []*kpState
		for s := final; s.prev != nil; s = s.prev {
			chain = append(chain, s)
		}
		pos := start
		for i := len(chain) - 1; i >= 0; i-- {
			s := chain[i]
			p.lines[encodePos(pos)] = kpLine{s.cand, len(chain) - 1 - i, s.final}
			pos = decodePos(s.key.pos)
		}
		return p
	}
	return nil
}

// kpRun runs the program; it returns the final state of the best
// sequence of lines (nil if none stays within the tolerance) and false
// when the paragraph is too long to plan.
// kpOpts constrain a run of the program: the lines end at anchor (an
// encoded position; -1: the end of the paragraph), and there are exactly
// target of them (0: any number). fit and run are the fitness class and
// hyphen run before the first line.
type kpOpts struct {
	target, anchor int
	fit, run       int
}

func (it *lineIterator) kpRun(start linePos, indent, avail float64, pageLast int) (*kpState, bool) {
	return it.kpRunWith(start, indent, avail, pageLast, kpOpts{anchor: -1, fit: it.prevFit, run: it.hyphRun})
}

func (it *lineIterator) kpRunWith(start linePos, indent, avail float64, pageLast int, o kpOpts) (*kpState, bool) {
	// The line number class only matters for the first line (its
	// indent) and up to the last line of the page, unless the lines are
	// counted.
	lineCap := max(pageLast+1, 1)
	if o.target > 0 {
		lineCap = math.MaxInt32
	}
	limit, hasLimit := it.hyphenLimit()
	runCap := 1
	if hasLimit && limit > runCap {
		runCap = limit
	}
	states := map[kpKey]*kpState{}
	h := &kpHeap{}
	first := &kpState{key: kpKey{pos: encodePos(start), fit: o.fit, run: min(o.run, runCap)}}
	states[first.key] = first
	heap.Push(h, first)
	var best *kpState
	bestScore := math.Inf(1)
	count := 0
	for !h.empty() {
		s := h.pop()
		count++
		if count > maxKPStates {
			return nil, false
		}
		pos := decodePos(s.key.pos)
		ind, lineAvail := 0.0, avail
		if s.key.line == 0 {
			ind, lineAvail = indent, avail-indent
		}
		cands, end, last := it.measureEnd(pos, ind, avail+it.shrinkRoom(avail))
		// The candidates are measured with room for shrinking spaces,
		// which a last line does not do: it must fit the line as it is.
		fits, fend := last, end
		if last && it.shrinkRoom(avail) > 0 {
			_, fend, fits = it.measureEnd(pos, ind, avail)
		}
		if fits && o.anchor < 0 && (o.target == 0 || s.key.line+1 == o.target) {
			// The rest fits on this line: the last line only costs when
			// it is very short, or after a hyphenated line.
			d := 0.0
			if lw := it.restWidth(pos); lw < lineAvail/6 {
				d = shortLastLine
			}
			if s.key.run > 0 {
				d += finalHyphen
				// The last line only holding the end of a hyphenated
				// word.
				single := true
				for _, c := range cands {
					if !c.hyphen && c.pos.less(fend) {
						single = false
					}
				}
				if single {
					d += hyphenatedLastLine
				}
			}
			if total := s.score + d; total < bestScore {
				bestScore = total
				best = &kpState{key: kpKey{pos: encodePos(fend)}, score: total, prev: s, cand: breakCand{pos: fend}, final: true}
			}
		}
		cands = it.fitting(cands, lineAvail, end)
		lastLine := s.key.line == pageLast
		for _, c := range cands {
			if last && c.pos == end || !pos.less(c.pos) {
				continue
			}
			next := it.skipSpacesAt(c.pos)
			if next.item >= len(it.fl.items) || it.restIsEmpty(next) {
				continue
			}
			d := it.demerits(c, lineAvail, s.key.run, s.key.fit, lastLine)
			if d >= infeasible {
				continue
			}
			run := 0
			if c.hyphen {
				run = min(s.key.run+1, runCap)
			}
			key := kpKey{pos: encodePos(next), line: min(s.key.line+1, lineCap), fit: fitness(it.ratio(c, lineAvail)), run: run}
			score := s.score + d
			if score >= bestScore {
				continue
			}
			if o.anchor >= 0 {
				if key.pos > o.anchor {
					continue
				}
				if key.pos == o.anchor {
					if o.target == 0 || key.line == o.target {
						bestScore = score
						best = &kpState{key: key, score: score, prev: s, cand: c}
					}
					continue
				}
			}
			if o.target > 0 && key.line >= o.target+min(o.anchor, 0)+1 {
				// (Too many lines: target lines end at the anchor,
				// target-1 lines precede the last one.)
				continue
			}
			if old, ok := states[key]; ok {
				if score >= old.score {
					continue
				}
				// States are reached from earlier positions only, before
				// they are taken from the heap.
				old.score, old.prev, old.cand = score, s, c
				continue
			}
			ns := &kpState{key: key, score: score, prev: s, cand: c}
			states[key] = ns
			heap.Push(h, ns)
		}
	}
	return best, true
}

// hyphenLimit returns hyphenate-limit-lines, if set.
func (it *lineIterator) hyphenLimit() (int, bool) {
	if v, ok := it.src.Style.Get(css.PHyphenateLimitLines).(css.Number); ok {
		return int(v), true
	}
	return 0, false
}

// Pages (TeX's \looseness, \widowpenalty, \clubpenalty and
// \brokenpenalty, applied automatically).
//
// When the page ends inside a paragraph broken by the program, the lines
// from the first one on the page are broken again, if that avoids a
// widow (fewer lines than widows on the next page) or an orphan, or a
// hyphen at the end of the page: the paragraph is set one line shorter
// so that it ends on the page, or one line longer so that enough lines
// go to the next page (as \looseness=-1 or 1 would), or with the same
// number of lines but no hyphen on the last line of the page. Only lines
// within the tolerance (800) are taken, and the lines are laid out again.

// pageStart records the start of the first planned line on the page.
type pageStart struct {
	set      bool
	pos      linePos
	indent   float64
	avail    float64
	fit, run int
	lines    int // lines laid out before it
}

// refitPage breaks the lines from the first planned line on the page
// again when fit lines of the paragraph fit on the page (counted from
// the first line laid out by the iterator); it reports whether the
// lines must be laid out again, with the new plan.
func (it *lineIterator) refitPage(fit, widows, orphans int) bool {
	ps := it.page
	p := it.plan
	if !ps.set || p == nil || it.kpFailed || p.avail != ps.avail {
		return false
	}
	l0, ok := p.lines[encodePos(ps.pos)]
	if !ok || l0.index == 0 && p.indent0 != ps.indent || l0.index > 0 && ps.indent != 0 {
		return false
	}
	fit -= ps.lines
	if fit <= 0 {
		return false
	}
	// The planned lines from the start of the page.
	var chain []linePos
	pos := ps.pos
	for {
		l, ok := p.lines[encodePos(pos)]
		if !ok {
			break
		}
		chain = append(chain, pos)
		pos = it.skipSpacesAt(l.cand.pos)
	}
	n := len(chain)
	if n <= fit {
		return false
	}
	paragraphEnd := pos.item >= len(it.fl.items) || it.restIsEmpty(pos)
	rest := n - fit
	type try struct {
		target, anchor int
		hyphen         bool // only against a hyphen at the end of the page
	}
	var tries []try
	if paragraphEnd && (rest < widows || fit < orphans) {
		if rest == 1 {
			// One line shorter: the paragraph ends on this page.
			tries = append(tries, try{target: fit, anchor: -1})
		}
		if rest < widows && widows-rest == 1 && fit >= orphans {
			// One line longer: enough lines for the next page.
			tries = append(tries, try{target: n + 1, anchor: -1})
		}
	}
	if len(tries) == 0 {
		if !p.lines[encodePos(chain[fit-1])].cand.hyphen {
			return false
		}
		// The same number of lines up to a few lines after the page,
		// without a hyphen at its end.
		k := min(fit+8, n)
		anchor := -1
		if k < n {
			anchor = encodePos(chain[k])
		} else if !paragraphEnd {
			return false
		}
		tries = append(tries, try{target: k, anchor: anchor, hyphen: true})
		// Or one line more or less, as long as the lines after the
		// page are not too few.
		for _, d := range []int{1, -1} {
			if anchor >= 0 && k+d > fit || anchor < 0 && (n+d-fit >= widows || n+d == fit) {
				tries = append(tries, try{target: k + d, anchor: anchor, hyphen: true})
			}
		}
	}

	for _, t := range tries {
		np := it.planSegment(p, ps, fit-1, t.target, t.anchor)
		if np == nil {
			continue
		}
		if t.hyphen {
			// Keep the lines if no others are as good without a hyphen.
			pos := ps.pos
			for i := 0; i < fit-1; i++ {
				pos = it.skipSpacesAt(np.lines[encodePos(pos)].cand.pos)
			}
			if np.lines[encodePos(pos)].cand.hyphen {
				continue
			}
		}
		it.plan = np
		it.c.kpPlans[it.kpCacheKey()] = np
		return true
	}
	return false
}

// planSegment plans the lines from the start of the page (ps) with
// target lines up to anchor (or the end of the paragraph), the page
// ending after line pageLast, and returns the plan with the lines of p
// after the anchor, or nil.
func (it *lineIterator) planSegment(p *kpPlan, ps pageStart, pageLast, target, anchor int) *kpPlan {
	defer func() { it.tolerance = 0 }()
	for _, tol := range []float64{texTolerance, prettyTolerance} {
		it.tolerance = tol
		final, ok := it.kpRunWith(ps.pos, ps.indent, ps.avail, pageLast, kpOpts{target: target, anchor: anchor, fit: ps.fit, run: ps.run})
		if !ok {
			return nil
		}
		if final == nil || final.score >= hyphenatedLastLine {
			continue
		}
		// (The page break is known: the lines need not be checked
		// against the end of the page.)
		np := &kpPlan{avail: ps.avail, indent0: ps.indent, pageLast: -1, end: p.end, lines: map[int]kpLine{}}
		var seg []*kpState
		for s := final; s.prev != nil; s = s.prev {
			seg = append(seg, s)
		}
		pos := ps.pos
		idx := 0
		for i := len(seg) - 1; i >= 0; i-- {
			np.lines[encodePos(pos)] = kpLine{seg[i].cand, idx, seg[i].final}
			idx++
			pos = it.skipSpacesAt(seg[i].cand.pos)
		}
		if anchor < 0 {
			np.end = final.key.pos
			return np
		}
		// The lines after the anchor, as planned before.
		pos = decodePos(anchor)
		for {
			l, ok := p.lines[encodePos(pos)]
			if !ok {
				break
			}
			np.lines[encodePos(pos)] = kpLine{l.cand, idx, l.final}
			idx++
			pos = it.skipSpacesAt(l.cand.pos)
		}
		return np
	}
	return nil
}
