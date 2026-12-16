package layout

import (
	"math"
	"strings"

	"github.com/esoteric-programmer/weasyprint-go/internal/css"
	"github.com/esoteric-programmer/weasyprint-go/internal/images"
	"github.com/esoteric-programmer/weasyprint-go/internal/text"
)

// Page is a laid-out page.
type Page struct {
	Box        *Box // KPage box
	Width      float64
	Height     float64
	Type       css.PageType
	Counters   map[string][]int
	StringSets map[string][]string
	Running    map[string][]*Box
	Blank      bool
	// Shaper and Images are those of the document of the page, used to
	// draw it (pages of several documents can be drawn together).
	Shaper *text.Shaper
	Images *images.Cache
}

// A4 is the default page size, used when @page size is auto (CSS px).
var A4 = [2]float64{210 * 96 / 25.4, 297 * 96 / 25.4}

func (c *Context) pageGeometry(style *css.Style) *Box {
	w, h := A4[0], A4[1]
	if c.DefaultPageSize[0] > 0 && c.DefaultPageSize[1] > 0 {
		w, h = c.DefaultPageSize[0], c.DefaultPageSize[1]
	}
	if ps, ok := style.Get(css.PSize).(css.PageSize); ok {
		w, h = ps[0].V, ps[1].V
	}
	page := &Box{Kind: KPage, Style: style}
	page.X, page.Y = 0, 0
	// Vertical percentages refer to the page height (CSS Paged Media, like
	// WeasyPrint).
	page.PT, page.PR, page.PB, page.PL = style.Px(css.PPaddingTop, h), style.Px(css.PPaddingRight, w), style.Px(css.PPaddingBottom, h), style.Px(css.PPaddingLeft, w)
	page.BT, page.BR, page.BB, page.BL = style.BorderWidth(0), style.BorderWidth(1), style.BorderWidth(2), style.BorderWidth(3)
	// The size and margins of the page box are calculated like those of a
	// block in normal flow, horizontally and vertically (CSS Paged Media,
	// WeasyPrint's page_width_or_height): width, height and auto margins.
	margin := func(id css.PropID, base float64) (float64, bool) {
		v, ok := lengthOrAuto(style, id, base)
		return v, !ok
	}
	solve := func(inner, remaining float64, a, b *float64, aAuto, bAuto bool) float64 {
		switch {
		case math.IsNaN(inner):
			inner = remaining - *a - *b
		case aAuto && bAuto:
			*a = (remaining - inner) / 2
			*b = *a
		case aAuto:
			*a = remaining - inner - *b
		case bAuto:
			*b = remaining - inner - *a
		}
		return inner
	}
	sizeAndMargins := func(inner, size, pb, mn, mx float64, a, b *float64, aAuto, bAuto bool) float64 {
		a0, b0 := *a, *b
		v := solve(inner, size-pb, a, b, aAuto, bAuto)
		if v > mx {
			*a, *b = a0, b0
			v = solve(mx, size-pb, a, b, aAuto, bAuto)
		}
		if v < mn {
			*a, *b = a0, b0
			v = solve(mn, size-pb, a, b, aAuto, bAuto)
		}
		return v
	}
	var mlA, mrA, mtA, mbA bool
	page.ML, mlA = margin(css.PMarginLeft, w)
	page.MR, mrA = margin(css.PMarginRight, w)
	page.MT, mtA = margin(css.PMarginTop, h)
	page.MB, mbA = margin(css.PMarginBottom, h)
	mnW, mxW := minMaxWidth(page, w)
	page.W = sizeAndMargins(specifiedWidth(page, w), w, page.PL+page.PR+page.BL+page.BR, mnW, mxW, &page.ML, &page.MR, mlA, mrA)
	cb := cbInfo{W: w, H: h}
	mnH, mxH := minMaxHeight(page, cb)
	page.H = sizeAndMargins(specifiedHeight(page, cb), h, page.PT+page.PB+page.BT+page.BB, mnH, mxH, &page.MT, &page.MB, mtA, mbA)
	return page
}

// FirstPageSize returns the page area and the page box of the first page,
// for viewport units.
func (c *Context) FirstPageSize(root *Box) (area, box [2]float64) {
	name := ""
	if root != nil {
		name, _ = pageValues(root)
	}
	st := c.R.PageStyle(css.PageType{Name: name, Side: "right", First: true})
	p := c.pageGeometry(st)
	area = [2]float64{p.W, p.H}
	box = [2]float64{p.W + p.ML + p.MR + p.PL + p.PR + p.BL + p.BR, p.H + p.MT + p.MB + p.PT + p.PB + p.BT + p.BB}
	return area, box
}

// LayoutDocument lays out the root box into pages.
func (c *Context) LayoutDocument(root *Box) []*Page {
	var pages []*Page
	if root == nil {
		return pages
	}
	rtl := root.Style.Kw(css.PDirection) == "rtl"
	var skip Skip
	nextBreak := "any"
	forced := false
	nextName, _ := pageValues(root)
	counters := map[string][]int{}
	var fixedSources []*Box
	c.LastStringSets = map[string]string{}
	c.fn = footnotes{enabled: c.Builder != nil && c.Builder.HasFootnotes, state: map[*Box]fnState{}, claim: map[*Box]int{}}
	contentDone := false
	floatsOnly := false
	stalled := 0
	var res blockResult
pageLoop:
	for index := 0; index < 100000; index++ {
		side := "right"
		if (index%2 == 1) != rtl {
			side = "left"
		}
		blank := false
		switch nextBreak {
		case "left", "verso":
			blank = side != "left"
		case "right", "recto":
			blank = side != "right"
		}
		if (nextBreak == "recto" || nextBreak == "verso") && rtl {
			blank = !blank
		}
		if contentDone {
			// Only reported footnotes are left.
			blank = true
		}
		pt := css.PageType{Name: nextName, Side: side, Blank: blank, First: index == 0, Index: index}
		style := c.R.PageStyle(pt)
		c.applyPageCounters(style, counters)
		// Pages with notes are laid out again with the notes of the
		// previous layout in their note area, until they don't change.
		var notes map[string][]*Box
		var p *Page
		warn := c.Warn
		var warnings []string
		if c.Builder != nil && c.Builder.HasNotes {
			c.Warn = func(s string) { warnings = append(warnings, s) }
		}
		for attempt := 0; ; attempt++ {
			var snap *layoutSnapshot
			if c.Builder != nil && c.Builder.HasNotes {
				snap = c.snapshot(fixedSources)
			}
			warnings = warnings[:0]
			page := c.pageGeometry(style)
			p = &Page{Box: page, Type: pt, Blank: blank, StringSets: map[string][]string{}, Running: map[string][]*Box{}}
			p.Width = page.MarginWidth()
			p.Height = page.MarginHeight()
			p.Counters = snapshot(counters)
			c.PageIndex = index
			c.excluded = nil
			c.bfcStack = nil
			c.curBFC, c.opaqueBFC = nil, 0
			c.pageRunning = map[string][]*Box{}
			c.PageBottom = page.ContentY() + page.H
			c.PageTop = page.ContentY()
			c.startPageFootnotes(pt, style, page)
			if blank {
				if area := c.finishPageFootnotes(page); area != nil {
					page.Children = append(page.Children, area)
				}
				pages = append(pages, p)
				nextBreak = "any"
				forced = true
				c.Warn = warn
				for _, w := range warnings {
					c.warn(w)
				}
				if contentDone && len(c.fn.reported) == 0 {
					break pageLoop
				}
				continue pageLoop
			}
			c.forcedBreak = forced && index > 0
			abs, fixed := &absList{}, &absList{}
			// Floats broken on the previous page continue at the top.
			// (They are excluded shapes of the root formatting context.)
			pending := c.brokenFloats
			c.brokenFloats = nil
			var continued []*Box
			c.seededExcluded = nil
			var absCont []*Box
			for _, bf := range pending {
				fb := bf.box.Copy()
				fb.Y = page.ContentY()
				if bf.abs {
					// A continued absolutely positioned box: at the top of
					// the page, painted as a child of the page.
					fb.MT = 0
					if fb.Style.IsAuto(css.PHeight) {
						fb.H = math.NaN()
					}
					c.pushBFC(fb)
					res := c.blockContainerLayout(fb, 0, bf.resume, true, abs, fixed, nil, false, bf.cbi)
					c.finishBFC(res.box)
					if res.box != nil {
						res.box.NoStartDecor = true
						absCont = append(absCont, res.box)
						if res.resume != nil {
							res.box.NoEndDecor = true
							c.brokenFloats = append(c.brokenFloats, &brokenFloat{frag: res.box, box: bf.box, cb: bf.cb, cbi: bf.cbi, resume: res.resume, abs: true})
						}
					}
					continue
				}
				if bf.ctx == nil {
					continued = append(continued, c.floatLayoutSkip(fb, bf.cb, bf.cbi, abs, fixed, 0, bf.resume))
					continue
				}
				// A float of a nested formatting context is an excluded shape
				// of that context when it is laid out again on this page.
				c.pushBFC(bf.ctx)
				c.excluded = c.seededExcluded[bf.ctx]
				f := c.floatLayoutSkip(fb, bf.cb, bf.cbi, abs, fixed, 0, bf.resume)
				if c.seededExcluded == nil {
					c.seededExcluded = map[*Box][]*Box{}
				}
				c.seededExcluded[bf.ctx] = c.excluded
				c.finishBFC(nil)
				continued = append(continued, f)
			}
			// The note area, at the top of the page content in the flow, or
			// floated or absolutely positioned.
			area := c.noteArea(pt, style, page, p, notes)
			rootY := page.ContentY()
			var areaFloat, areaAbs *Box
			if area != nil {
				cbi := cbInfo{W: page.W, H: page.H, Root: true, Style: style}
				switch {
				case area.IsFloated():
					area.X, area.Y = page.ContentX(), page.ContentY()
					areaFloat = c.floatLayoutSkip(area, page, cbi, abs, fixed, 0, nil)
				case area.IsAbsolutelyPositioned():
					areaAbs = area.Copy()
					areaAbs.IsAbsPlaceholder = true
					areaAbs.Orig = area
					areaAbs.X, areaAbs.Y = page.ContentX(), page.ContentY()
				default:
					area.X, area.Y = page.ContentX(), page.ContentY()
					ar := c.blockLevelLayout(area, 0, nil, page, cbi, true, abs, fixed, nil, false)
					if ar.box != nil {
						area = ar.box
						rootY = area.Y + area.MarginHeight()
					}
				}
			}
			res = blockResult{}
			if floatsOnly {
				res.resume = skip
			} else {
				r := root
				r.X, r.Y = page.ContentX(), rootY
				cbi := cbInfo{W: page.W, H: page.H, Root: true, Style: style}
				// (A page starting with continued floats is not empty.)
				res = c.blockLevelLayout(r, 0, skip, page, cbi, len(continued)+len(absCont) == 0, abs, fixed, nil, false)
			}
			if res.box == nil && !floatsOnly && len(continued)+len(absCont) > 0 {
				// Only continued floats fit on this page: lay out the boxes
				// being resumed empty, covering the page (like WeasyPrint).
				r := root.Copy()
				parent := r
				for s := skip; len(s) == 1; {
					var i int
					var next Skip
					for k, v := range s {
						i, next = k, v
					}
					if i >= len(parent.Children) || !isFlowBlockContainer(parent.Children[i]) {
						break
					}
					ch := parent.Children[i].Copy()
					parent.Children[i] = ch
					parent, s = ch, next
				}
				parent.Children = nil
				parent.forceFragment = true
				r.X, r.Y = page.ContentX(), page.ContentY()
				cbi := cbInfo{W: page.W, H: page.H, Root: true, Style: style}
				res = c.blockLevelLayout(r, 0, skip, page, cbi, true, abs, fixed, nil, false)
				res.resume = skip
				res.next = nextPage{Break: "any"}
			}
			if res.box != nil {
				res.box.Children = append(continued, res.box.Children...)
				page.Children = append(page.Children, res.box)
			} else {
				page.Children = append(page.Children, continued...)
			}
			page.Children = append(page.Children, absCont...)
			switch {
			case areaFloat != nil:
				page.Children = append(page.Children, areaFloat)
			case areaAbs != nil:
				page.Children = append(page.Children, areaAbs)
				c.absoluteLayout(areaAbs, page, fixed)
			case area != nil:
				page.Children = append(page.Children, area)
			}
			for _, a := range abs.boxes {
				c.absoluteLayout(a, page, fixed)
			}
			// Fixed boxes repeat on every page.
			for _, src := range fixedSources {
				ph := src.Copy()
				ph.IsAbsPlaceholder = true
				ph.Orig = src
				page.Children = append(page.Children, ph)
				c.absoluteLayout(ph, page, fixed)
			}
			for _, f := range fixed.boxes {
				if f.IsAbsPlaceholder {
					fixedSources = append(fixedSources, f.Original())
					c.absoluteLayout(f, page, fixed)
				}
			}
			if area := c.finishPageFootnotes(page); area != nil {
				page.Children = append(page.Children, area)
			}
			c.collectStringSets(page, p)
			p.Running = c.pageRunning
			got := c.pageNotes(c.pageRunning)
			// Like WeasyPrint, notes whose calls are pushed to the next
			// page by the note area stay on this page.
			if snap == nil || subsetNotes(got, notes) && (len(notes) > 0 || len(got) == 0) || attempt >= 4 {
				for _, boxes := range notes {
					for _, n := range boxes {
						c.renderedNotes[n] = true
					}
				}
				break
			}
			got = unionNotes(notes, got)
			c.restore(snap)
			fixedSources = snap.fixedSources
			notes = got
		}
		c.Warn = warn
		for _, w := range warnings {
			c.warn(w)
		}
		pages = append(pages, p)
		if floatsOnly || res.resume == nil {
			if len(c.brokenFloats) > 0 {
				// The in-flow content is done, broken floats are not.
				floatsOnly = true
				nextBreak = "any"
				continue
			}
		}
		if res.resume == nil || floatsOnly {
			if len(c.fn.reported) == 0 {
				break
			}
			contentDone = true
			nextBreak = "any"
			continue
		}
		// Content that makes no progress (a layout bug) would fill
		// pages until memory runs out: stop after a few repeats.
		if skipsEqual(res.resume, skip) {
			if stalled++; stalled >= 3 {
				c.warn("Layout made no progress on several pages; the rest of the document is dropped")
				break
			}
		} else {
			stalled = 0
		}
		skip = res.resume
		nextBreak = res.next.Break
		forced = forcePageBreak(nextBreak) || res.next.Page != nextName
		if nextBreak == "" || nextBreak == "page" || nextBreak == "always" || nextBreak == "column" {
			nextBreak = "any"
		}
		nextName = res.next.Page
	}
	// Margin boxes need the total page count.
	c.layoutMarginBoxes(pages)
	return pages
}

func snapshot(m map[string][]int) map[string][]int {
	out := map[string][]int{}
	for k, v := range m {
		out[k] = append([]int(nil), v...)
	}
	return out
}

func (c *Context) applyPageCounters(style *css.Style, counters map[string][]int) {
	for _, op := range style.Counters(css.PCounterReset) {
		counters[op.Name] = []int{op.Value}
	}
	for _, op := range style.Counters(css.PCounterSet) {
		counters[op.Name] = []int{op.Value}
	}
	incPage := true
	for _, op := range style.Counters(css.PCounterIncrement) {
		if op.Name == "page" {
			incPage = false
		}
		v := counters[op.Name]
		if len(v) == 0 {
			v = []int{0}
		}
		v[len(v)-1] += op.Value
		counters[op.Name] = v
	}
	if incPage {
		v := counters["page"]
		if len(v) == 0 {
			v = []int{0}
		}
		v[len(v)-1]++
		counters["page"] = v
	}
}

func (c *Context) collectStringSets(page *Box, p *Page) {
	var walk func(b *Box)
	walk = func(b *Box) {
		if !b.NoStartDecor || b.Kind == KText {
			for _, ss := range b.StringSets {
				p.StringSets[ss.Name] = append(p.StringSets[ss.Name], ss.Value)
			}
		}
		for _, ch := range b.Children {
			walk(ch)
		}
	}
	for _, ch := range page.Children {
		walk(ch)
	}
}

// ---------------------------------------------------------------- margin boxes

type marginEval struct {
	page       *Page
	total      int
	prevString map[string]string // last value before this page
	prevRun    map[string]*Box
}

func (c *Context) layoutMarginBoxes(pages []*Page) {
	lastString := map[string]string{}
	lastRunning := map[string]*Box{}
	for _, p := range pages {
		ev := &marginEval{page: p, total: len(pages), prevString: copyStrings(lastString), prevRun: copyRunning(lastRunning)}
		c.makeMarginBoxes(p, ev)
		for name, vals := range p.StringSets {
			if len(vals) > 0 {
				lastString[name] = vals[len(vals)-1]
			}
		}
		for name, boxes := range p.Running {
			if len(boxes) > 0 {
				lastRunning[name] = boxes[len(boxes)-1]
			}
		}
	}
}

func copyStrings(m map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range m {
		out[k] = v
	}
	return out
}

func copyRunning(m map[string]*Box) map[string]*Box {
	out := map[string]*Box{}
	for k, v := range m {
		out[k] = v
	}
	return out
}

func (ev *marginEval) stringValue(name, which string) string {
	vals := ev.page.StringSets[name]
	prev, hasPrev := ev.prevString[name]
	switch which {
	case "start":
		if len(vals) > 0 {
			// Approximation: the value assigned first on the page.
			if hasPrev {
				return prev
			}
			return vals[0]
		}
	case "last":
		if len(vals) > 0 {
			return vals[len(vals)-1]
		}
	case "first-except":
		if len(vals) > 0 {
			return ""
		}
	default: // first
		if len(vals) > 0 {
			return vals[0]
		}
	}
	return prev
}

func (ev *marginEval) runningElement(name, which string) *Box {
	boxes := ev.page.Running[name]
	switch which {
	case "last":
		if len(boxes) > 0 {
			return boxes[len(boxes)-1]
		}
	case "first-except":
		if len(boxes) > 0 {
			return nil
		}
	case "start":
		if r, ok := ev.prevRun[name]; ok {
			return r
		}
		if len(boxes) > 0 {
			return boxes[0]
		}
	default:
		if len(boxes) > 0 {
			return boxes[0]
		}
	}
	return ev.prevRun[name]
}

// marginContent builds the boxes of a margin box from its content.
func (c *Context) marginContent(style *css.Style, ev *marginEval) []*Box {
	items := style.Content()
	if items == nil {
		return nil
	}
	// (A margin box with an empty content is generated.)
	out := []*Box{}
	var buf strings.Builder
	flush := func() {
		if buf.Len() > 0 {
			if c.Builder != nil {
				out = append(out, c.Builder.textBoxes(buf.String(), style)...)
			}
			buf.Reset()
		}
	}
	counter := func(name string) []int {
		if name == "pages" {
			return []int{ev.total}
		}
		if v, ok := ev.page.Counters[name]; ok && len(v) > 0 {
			return v
		}
		return []int{0}
	}
	depth := 0 // quote depth, of the margin box only
	for _, it := range items {
		switch it.Kind {
		case "string":
			buf.WriteString(it.Str)
		case "counter":
			v := counter(it.Name)
			buf.WriteString(c.R.CounterStyles.Represent(v[len(v)-1], it.Style))
		case "counters":
			v := counter(it.Name)
			parts := make([]string, len(v))
			for i, x := range v {
				parts[i] = c.R.CounterStyles.Represent(x, it.Style)
			}
			buf.WriteString(strings.Join(parts, it.Str))
		case "string-ref":
			buf.WriteString(ev.stringValue(it.Name, it.Which))
		case "open-quote", "close-quote":
			buf.WriteString(quote(style, it.Kind == "open-quote", &depth))
		case "no-open-quote":
			depth++
		case "no-close-quote":
			depth = max(0, depth-1)
		case "url":
			flush()
			if c.Images != nil {
				if im := c.Images.GetOriented(it.Str, Orientation(style)); im != nil {
					out = append(out, &Box{Kind: KReplaced, Style: c.R.AnonymousStyle(style), Image: im, IsInline: true, Anonymous: true})
				}
			}
		case "element":
			flush()
			var boxes []*Box
			if it.Which == "all-once" {
				// All the elements of the page.
				boxes = ev.page.Running[it.Name]
			} else if rb := ev.runningElement(it.Name, it.Which); rb != nil {
				boxes = []*Box{rb}
			}
			for _, rb := range boxes {
				cp := deepCopy(rb)
				cp.RunningName = ""
				out = append(out, cp)
			}
		case "leader":
			flush()
			out = append(out, &Box{Kind: KLeader, Style: style, Leader: it.Str, Anonymous: true})
		}
	}
	flush()
	return out
}

func deepCopy(b *Box) *Box {
	c := *b
	c.Children = make([]*Box, len(b.Children))
	for i, ch := range b.Children {
		c.Children[i] = deepCopy(ch)
	}
	if b.Marker != nil {
		c.Marker = deepCopy(b.Marker)
	}
	return &c
}

type marginSpec struct {
	name  string
	style *css.Style
	boxes []*Box
}

func (c *Context) makeMarginBoxes(p *Page, ev *marginEval) {
	page := p.Box
	pageW, pageH := p.Width, p.Height
	specs := map[string]*marginSpec{}
	for _, name := range css.MarginBoxNames {
		st := c.R.MarginBoxStyle(p.Type, page.Style, name)
		if st == nil {
			continue
		}
		boxes := c.marginContent(st, ev)
		if boxes == nil {
			continue
		}
		specs[name] = &marginSpec{name, st, boxes}
	}
	if len(specs) == 0 {
		return
	}
	mt, mb, ml, mr := page.MT, page.MB, page.ML, page.MR
	areaX := ml
	areaW := pageW - ml - mr
	areaY := mt
	areaH := pageH - mt - mb
	type rect struct{ x, y, w, h float64 }
	rects := map[string]rect{}
	rects["top-left-corner"] = rect{0, 0, ml, mt}
	rects["top-right-corner"] = rect{pageW - mr, 0, mr, mt}
	rects["bottom-left-corner"] = rect{0, pageH - mb, ml, mb}
	rects["bottom-right-corner"] = rect{pageW - mr, pageH - mb, mr, mb}
	// Variable dimension rules.
	distribute := func(names [3]string, avail float64, vertical bool) [3][2]float64 {
		var sizes [3]float64
		var gen [3]bool
		for i, n := range names {
			if s, ok := specs[n]; ok {
				gen[i] = true
				if vertical {
					sizes[i] = c.marginBoxMaxHeight(s, rects, avail)
				} else {
					sizes[i] = c.marginBoxMaxWidth(s)
				}
				if l, ok := s.style.Get(css.PWidth).(css.Length); ok && !vertical {
					sizes[i] = l.Resolve(avail)
				}
				if l, ok := s.style.Get(css.PHeight).(css.Length); ok && vertical {
					sizes[i] = l.Resolve(avail)
				}
			}
		}
		var out [3][2]float64 // offset, size
		if gen[1] {
			side := math.Max(sizes[0], sizes[2])
			center := sizes[1]
			if center+2*side > avail {
				total := center + 2*side
				if total > 0 {
					center = avail * center / total
				}
			}
			center = math.Min(center, avail)
			sideW := (avail - center) / 2
			out[0] = [2]float64{0, sideW}
			out[1] = [2]float64{sideW, center}
			out[2] = [2]float64{sideW + center, sideW}
			return out
		}
		switch {
		case gen[0] && gen[2]:
			total := sizes[0] + sizes[2]
			a, b := avail/2, avail/2
			if total > 0 {
				a = avail * sizes[0] / total
				b = avail - a
			}
			out[0] = [2]float64{0, a}
			out[2] = [2]float64{a, b}
		case gen[0]:
			out[0] = [2]float64{0, avail}
		case gen[2]:
			out[2] = [2]float64{0, avail}
		}
		return out
	}
	top := distribute([3]string{"top-left", "top-center", "top-right"}, areaW, false)
	bottom := distribute([3]string{"bottom-left", "bottom-center", "bottom-right"}, areaW, false)
	for i, n := range []string{"top-left", "top-center", "top-right"} {
		rects[n] = rect{areaX + top[i][0], 0, top[i][1], mt}
	}
	for i, n := range []string{"bottom-left", "bottom-center", "bottom-right"} {
		rects[n] = rect{areaX + bottom[i][0], pageH - mb, bottom[i][1], mb}
	}
	left := distribute([3]string{"left-top", "left-middle", "left-bottom"}, areaH, true)
	right := distribute([3]string{"right-top", "right-middle", "right-bottom"}, areaH, true)
	for i, n := range []string{"left-top", "left-middle", "left-bottom"} {
		rects[n] = rect{0, areaY + left[i][0], ml, left[i][1]}
	}
	for i, n := range []string{"right-top", "right-middle", "right-bottom"} {
		rects[n] = rect{pageW - mr, areaY + right[i][0], mr, right[i][1]}
	}
	for _, name := range css.MarginBoxNames {
		s, ok := specs[name]
		if !ok {
			continue
		}
		r := rects[name]
		if r.w <= 0 || r.h <= 0 {
			continue
		}
		mb := &Box{Kind: KMargin, Style: s.style, Children: s.boxes, Pseudo: name}
		fixupBlockContainer(c.Builder, mb)
		resolvePercentages(mb, r.w)
		mb.ML, mb.MR, mb.MT, mb.MB = nanTo0(mb.ML), nanTo0(mb.MR), nanTo0(mb.MT), nanTo0(mb.MB)
		mb.X, mb.Y = r.x, r.y
		mb.W = math.Max(0, r.w-mb.ML-mb.MR-mb.PL-mb.PR-mb.BL-mb.BR)
		boxH := math.Max(0, r.h-mb.MT-mb.MB-mb.PT-mb.PB-mb.BT-mb.BB)
		mb.H = math.NaN()
		saved := c.saveBottom()
		c.PageBottom = math.Inf(1)
		c.createBFC()
		res := c.blockContainerLayout(mb, math.Inf(-1), nil, true, &absList{}, &absList{}, nil, false, cbInfo{W: r.w, H: r.h, Style: s.style})
		c.finishBFC(nil)
		c.restoreBottom(saved)
		nb := res.box
		if nb == nil {
			continue
		}
		contentH := nb.H
		nb.H = boxH
		var dy float64
		switch s.style.Kw(css.PVerticalAlign) {
		case "middle":
			dy = (boxH - contentH) / 2
		case "bottom":
			dy = boxH - contentH
		}
		if dy != 0 {
			for _, ch := range nb.Children {
				ch.Translate(0, dy)
			}
		}
		page.Children = append(page.Children, nb)
	}
}

func (c *Context) marginBoxMaxWidth(s *marginSpec) float64 {
	b := &Box{Kind: KMargin, Style: s.style, Children: s.boxes}
	tmp := &Box{Kind: KBlock, Style: s.style, Children: append([]*Box(nil), s.boxes...)}
	fixupBlockContainer(c.Builder, tmp)
	b.Children = tmp.Children
	return c.maxContent(b, true)
}

func (c *Context) marginBoxMaxHeight(s *marginSpec, _ any, avail float64) float64 {
	return avail / 3
}

// isFlowBlockContainer reports whether box is a block container laid out
// in the normal block flow.
func isFlowBlockContainer(box *Box) bool {
	return box.Kind == KBlock && box.IsInNormalFlow() && !box.IsAbsPlaceholder
}
