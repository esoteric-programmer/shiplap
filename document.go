package weasyprint

import (
	"errors"
	"sort"

	"github.com/esoteric-programmer/weasyprint-go/internal/draw"
	"github.com/esoteric-programmer/weasyprint-go/internal/layout"
	"github.com/esoteric-programmer/weasyprint-go/internal/pdf"
)

// Page is a rendered page. Positions and sizes are in CSS pixels (1/96
// inch), from the top left corner of the page.
type Page struct {
	Width, Height float64
	// Bleed is the top, right, bottom and left bleed of the page.
	Bleed [4]float64
	// Anchors are the positions of the anchors (id attributes and
	// anchor properties) of the page.
	Anchors map[string]Point
	// Links are the links of the page.
	Links []Link
	// Bookmarks are the bookmarks of the page, in document order.
	Bookmarks []Bookmark

	page *layout.Page
}

// Point is a position on a page.
type Point struct{ X, Y float64 }

// Link is a link area of a page.
type Link struct {
	// Type is "internal" (Target is an anchor name), "external" (Target
	// is a URL) or "attachment" (Target is the URL of a file embedded in
	// the PDF file).
	Type   string
	Target string
	// X, Y, Width and Height are the border box of the link (without
	// transforms).
	X, Y, Width, Height float64
}

// Bookmark is a bookmark of a page (bookmark-level, bookmark-label and
// bookmark-state properties).
type Bookmark struct {
	Level int
	Label string
	X, Y  float64
	// Open tells whether the bookmark is open in the outline.
	Open bool
}

// BookmarkNode is a bookmark in the bookmark tree of a document.
type BookmarkNode struct {
	Label string
	// Page is the index of the page of the bookmark in Document.Pages.
	Page     int
	X, Y     float64
	Open     bool
	Children []*BookmarkNode
}

func newPage(p *layout.Page) *Page {
	anchors, links, marks := draw.Navigation(p)
	out := &Page{Width: p.Width, Height: p.Height, Bleed: draw.PageBleed(p), Anchors: map[string]Point{}, page: p}
	for name, pos := range anchors {
		out.Anchors[name] = Point{pos[0], pos[1]}
	}
	for _, l := range links {
		out.Links = append(out.Links, Link{l.Type, l.Target, l.Rect[0], l.Rect[1], l.Rect[2], l.Rect[3]})
	}
	for _, m := range marks {
		out.Bookmarks = append(out.Bookmarks, Bookmark{m.Level, m.Label, m.X, m.Y, m.Open})
	}
	return out
}

// Copy returns a document with the given pages, which may come from other
// documents, and the metadata, options, fonts and fetcher of d, like
// WeasyPrint's Document.copy. With nil pages, it copies the pages of d.
//
// Combining documents:
//
//	all := docs[0].Copy(nil)
//	for _, doc := range docs[1:] {
//		all.Pages = append(all.Pages, doc.Pages...)
//	}
func (d *Document) Copy(pages []*Page) *Document {
	c := *d
	if pages == nil {
		pages = d.Pages
	}
	c.Pages = append([]*Page(nil), pages...)
	c.Metadata.Authors = append([]string(nil), d.Metadata.Authors...)
	c.Metadata.Keywords = append([]string(nil), d.Metadata.Keywords...)
	c.Metadata.Custom = append([][2]string(nil), d.Metadata.Custom...)
	c.Metadata.Attachments = append([]Attachment(nil), d.Metadata.Attachments...)
	return &c
}

// BookmarkTree returns the bookmarks of the pages as a tree, like
// WeasyPrint's Document.make_bookmark_tree: bookmarks are nested by level.
func (d *Document) BookmarkTree() []*BookmarkNode {
	root := &BookmarkNode{}
	type entry struct {
		node  *BookmarkNode
		level int
	}
	stack := []entry{{root, 0}}
	for i, p := range d.Pages {
		for _, b := range p.Bookmarks {
			n := &BookmarkNode{Label: b.Label, Page: i, X: b.X, Y: b.Y, Open: b.Open}
			for len(stack) > 1 && stack[len(stack)-1].level >= b.Level {
				stack = stack[:len(stack)-1]
			}
			parent := stack[len(stack)-1].node
			parent.Children = append(parent.Children, n)
			stack = append(stack, entry{n, b.Level})
		}
	}
	return root.Children
}

// ResolveLinks returns the internal links of each page whose target
// anchor is on a page of the document, and the internal links whose
// anchor is missing, like WeasyPrint's Document.resolve_links.
func (d *Document) ResolveLinks() (resolved [][]Link, missing []string) {
	known := map[string]bool{}
	for _, p := range d.Pages {
		for name := range p.Anchors {
			known[name] = true
		}
	}
	seen := map[string]bool{}
	for _, p := range d.Pages {
		var links []Link
		for _, l := range p.Links {
			if l.Type != "internal" {
				links = append(links, l)
				continue
			}
			if known[l.Target] {
				links = append(links, l)
			} else if !seen[l.Target] {
				seen[l.Target] = true
				missing = append(missing, l.Target)
			}
		}
		resolved = append(resolved, links)
	}
	sort.Strings(missing)
	return resolved, missing
}

func (d *Document) layoutPages() ([]*layout.Page, error) {
	pages := make([]*layout.Page, len(d.Pages))
	for i, p := range d.Pages {
		if p == nil || p.page == nil {
			return nil, errors.New("weasyprint: pages must come from rendered documents")
		}
		pages[i] = p.page
	}
	return pages, nil
}

// PDF objects, for finishers (see PDFOptions.Finisher).
type (
	// PDFRef is an indirect reference to an object of a PDF file.
	PDFRef = pdf.Ref
	// PDFDict is a PDF dictionary.
	PDFDict = pdf.Dict
	// PDFArray is a PDF array.
	PDFArray = pdf.Array
	// PDFName is a PDF name (/Name).
	PDFName = pdf.Name
	// PDFString is a PDF string.
	PDFString = pdf.String
	// PDFStream is a PDF stream.
	PDFStream = pdf.Stream
)

// PDFFile is a PDF file being written, given to finishers. Values are
// PDFDict, PDFArray, PDFName, PDFString, PDFStream, PDFRef, strings
// (written as names), numbers and booleans.
type PDFFile struct {
	doc     *pdf.Document
	catalog pdf.Dict
	info    pdf.Dict
	pages   []pdf.Ref
}

// Catalog returns the document catalog, which may be changed.
func (f *PDFFile) Catalog() PDFDict { return f.catalog }

// Info returns the document information dictionary, which may be changed.
func (f *PDFFile) Info() PDFDict { return f.info }

// Pages returns the references of the page objects.
func (f *PDFFile) Pages() []PDFRef { return append([]PDFRef(nil), f.pages...) }

// Add adds an indirect object and returns its reference.
func (f *PDFFile) Add(obj any) PDFRef { return f.doc.Add(obj) }

// Get returns an indirect object.
func (f *PDFFile) Get(ref PDFRef) any { return f.doc.Get(ref) }

// Set replaces an indirect object.
func (f *PDFFile) Set(ref PDFRef, obj any) { f.doc.Set(ref, obj) }

// lpages returns the layout pages of the document, for tests.
func (d *Document) lpages() []*layout.Page {
	pages, _ := d.layoutPages()
	return pages
}
