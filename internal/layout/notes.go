package layout

import (
	"github.com/esoteric-programmer/weasyprint-go/internal/css"
)

// Notes (position: note()) are running elements shown by the @note-area of
// the page where they are called, with content: element(name, all-once).
// As the note area comes before the page content, which decides the notes
// of the page, pages with notes are laid out again with the notes found by
// the previous layout, like WeasyPrint remakes them.

// layoutSnapshot is the layout state at the start of a page.
type layoutSnapshot struct {
	brokenFloats   []*brokenFloat
	running        map[string][]*runningEntry
	lastStringSets map[string]string
	fn             footnotes
	fnState        map[*Box]fnState
	fnClaim        map[*Box]int
	forcedBreak    bool
	fixedSources   []*Box
}

func (c *Context) snapshot(fixedSources []*Box) *layoutSnapshot {
	s := &layoutSnapshot{
		brokenFloats:   append([]*brokenFloat(nil), c.brokenFloats...),
		running:        map[string][]*runningEntry{},
		lastStringSets: map[string]string{},
		fn:             c.fn,
		fnState:        map[*Box]fnState{},
		fnClaim:        map[*Box]int{},
		forcedBreak:    c.forcedBreak,
		fixedSources:   append([]*Box(nil), fixedSources...),
	}
	for k, v := range c.Running {
		s.running[k] = append([]*runningEntry(nil), v...)
	}
	for k, v := range c.LastStringSets {
		s.lastStringSets[k] = v
	}
	for k, v := range c.fn.state {
		s.fnState[k] = v
	}
	for k, v := range c.fn.claim {
		s.fnClaim[k] = v
	}
	s.fn.current = append([]*Box(nil), c.fn.current...)
	s.fn.reported = append([]*Box(nil), c.fn.reported...)
	return s
}

func (c *Context) restore(s *layoutSnapshot) {
	c.brokenFloats = append([]*brokenFloat(nil), s.brokenFloats...)
	c.Running = map[string][]*runningEntry{}
	for k, v := range s.running {
		c.Running[k] = append([]*runningEntry(nil), v...)
	}
	c.LastStringSets = map[string]string{}
	for k, v := range s.lastStringSets {
		c.LastStringSets[k] = v
	}
	c.fn = s.fn
	c.fn.state = map[*Box]fnState{}
	for k, v := range s.fnState {
		c.fn.state[k] = v
	}
	c.fn.claim = map[*Box]int{}
	for k, v := range s.fnClaim {
		c.fn.claim[k] = v
	}
	c.fn.current = append([]*Box(nil), s.fn.current...)
	c.fn.reported = append([]*Box(nil), s.fn.reported...)
	c.forcedBreak = s.forcedBreak
}

// pageNotes returns the notes among the running elements of a page that
// no previous page has shown.
func (c *Context) pageNotes(running map[string][]*Box) map[string][]*Box {
	var out map[string][]*Box
	for name, boxes := range running {
		for _, b := range boxes {
			if b.IsNote && !c.renderedNotes[b] {
				if out == nil {
					out = map[string][]*Box{}
				}
				out[name] = append(out[name], b)
			}
		}
	}
	return out
}

// subsetNotes tells whether the notes of a are all in b.
func subsetNotes(a, b map[string][]*Box) bool {
	for name, x := range a {
		in := map[*Box]bool{}
		for _, n := range b[name] {
			in[n] = true
		}
		for _, n := range x {
			if !in[n] {
				return false
			}
		}
	}
	return true
}

// unionNotes returns the notes of a, then those of b missing from a.
func unionNotes(a, b map[string][]*Box) map[string][]*Box {
	out := map[string][]*Box{}
	for name, x := range a {
		out[name] = append([]*Box(nil), x...)
	}
	for name, y := range b {
		in := map[*Box]bool{}
		for _, n := range out[name] {
			in[n] = true
		}
		for _, n := range y {
			if !in[n] {
				out[name] = append(out[name], n)
			}
		}
	}
	return out
}

// noteArea returns the @note-area box of a page showing notes, or nil
// when it is empty.
func (c *Context) noteArea(pt css.PageType, pageStyle *css.Style, page *Box, p *Page, notes map[string][]*Box) *Box {
	if len(notes) == 0 || c.Builder == nil {
		return nil
	}
	st := c.R.MarginBoxStyle(pt, pageStyle, "note-area")
	if st == nil {
		return nil
	}
	ev := &marginEval{page: &Page{Counters: p.Counters, StringSets: map[string][]string{}, Running: notes},
		prevString: map[string]string{}, prevRun: map[string]*Box{}}
	children := c.marginContent(st, ev)
	if len(children) == 0 {
		return nil
	}
	// The area is blockified, like WeasyPrint.
	d := st.Display()
	switch d {
	case "inline", "inline-block", "run-in", "contents":
		d = "block"
	case "inline-flex", "inline-grid", "inline-table":
		d = d[len("inline-"):]
	}
	st.Set(css.PDisplay, css.Keyword(d))
	area := &Box{Kind: displayKind(d), Style: st, Pseudo: "note-area", Anonymous: true, Children: children}
	area = c.Builder.fixup(area)
	return area
}

// forgetRunning unregisters the running elements of lines whose layout is
// undone.
func (c *Context) forgetRunning(boxes []*Box) {
	var walk func(b *Box)
	walk = func(b *Box) {
		for _, r := range b.Runnings {
			c.removeRunning(r)
		}
		for _, ch := range b.Children {
			walk(ch)
		}
	}
	for _, b := range boxes {
		walk(b)
	}
}

func (c *Context) removeRunning(r *Box) {
	name := r.RunningName
	if list := c.pageRunning[name]; len(list) > 0 {
		for i := len(list) - 1; i >= 0; i-- {
			if list[i] == r {
				c.pageRunning[name] = append(list[:i:i], list[i+1:]...)
				break
			}
		}
	}
	if list := c.Running[name]; len(list) > 0 {
		for i := len(list) - 1; i >= 0; i-- {
			if list[i].box == r && list[i].page == c.PageIndex {
				c.Running[name] = append(list[:i:i], list[i+1:]...)
				break
			}
		}
	}
}
