package weasyprint

import (
	"testing"

	"github.com/esoteric-programmer/weasyprint-go/internal/layout"
)

// An unbreakable line (here only "-", which UAX #14 never breaks before)
// in a grid item whose minimum width is 0 (min-width: 0 or a scroll
// container) is broken by overflow-wrap: break-word at the item's width:
// the item's minimum contribution is not its min-content width.
func TestBreakWordInGridItem(t *testing.T) {
	for _, item := range []string{"min-width: 0", "overflow: hidden"} {
		doc, _ := render(t, `<div style="display: grid; width: 100px"><pre style="`+item+`;
			white-space: pre-wrap; overflow-wrap: break-word; font: 10px monospace; margin: 0">`+
			"----------------------------------------"+`</pre></div>`, nil)
		var pre *layout.Box
		lines := 0
		for _, p := range doc.lpages() {
			p.Box.Descendants(func(b *layout.Box) {
				if b.Element != nil && b.Element.Tag == "pre" && pre == nil {
					pre = b
				}
				if b.Kind == layout.KLine {
					lines++
				}
			})
		}
		if pre == nil || pre.W > 100.01 || lines < 2 {
			t.Errorf("%s: pre %v wide, %d lines", item, pre.W, lines)
		}
	}
}
