package shiplap

import "github.com/esoteric-programmer/shiplap/internal/layout"

// lpages returns the layout pages of the document, for tests.
func (d *Document) lpages() []*layout.Page {
	pages, _ := d.layoutPages()
	return pages
}
