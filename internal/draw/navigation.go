package draw

import "github.com/esoteric-programmer/weasyprint-go/internal/layout"

// NavLink is a link of a page, in CSS pixels.
type NavLink struct {
	// Type is "internal" (Target is an anchor name), "external" (Target
	// is a URL) or "attachment" (Target is the URL of a file to embed).
	Type   string
	Target string
	Rect   [4]float64 // x, y, width, height of the border box
}

// NavBookmark is a bookmark of a page, in CSS pixels.
type NavBookmark struct {
	Level int
	Label string
	X, Y  float64
	Open  bool
}

// Navigation returns the anchors, links and bookmarks of a page, like
// WeasyPrint's Page.anchors, Page.links and Page.bookmarks. Positions are
// those of the border boxes, without transforms.
func Navigation(p *layout.Page) (anchors map[string][2]float64, links []NavLink, marks []NavBookmark) {
	anchors = map[string][2]float64{}
	var walk func(b *layout.Box)
	walk = func(b *layout.Box) {
		if b.Anchor != "" && !b.NoStartDecor {
			if _, ok := anchors[b.Anchor]; !ok {
				anchors[b.Anchor] = [2]float64{b.BorderBoxX(), b.BorderBoxY()}
			}
		}
		if b.BookmarkLevel > 0 && !b.NoStartDecor && b.BookmarkLabel != "" {
			marks = append(marks, NavBookmark{b.BookmarkLevel, b.BookmarkLabel, b.BorderBoxX(), b.BorderBoxY(), b.BookmarkOpen})
		}
		if b.Link != nil && b.BorderWidth() > 0 && b.BorderHeight() > 0 {
			t := "external"
			switch {
			case b.Link.Internal:
				t = "internal"
			case isAttachmentLink(b):
				t = "attachment"
			}
			links = append(links, NavLink{t, b.Link.Target, [4]float64{b.BorderBoxX(), b.BorderBoxY(), b.BorderWidth(), b.BorderHeight()}})
		}
		for _, ch := range b.Children {
			walk(ch)
		}
	}
	for _, ch := range p.Box.Children {
		walk(ch)
	}
	return anchors, links, marks
}

// PageBleed returns the top, right, bottom and left bleed of a page.
func PageBleed(p *layout.Page) [4]float64 {
	return pageBleed(p.Box.Style)
}
