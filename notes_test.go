package weasyprint

import (
	"testing"

	"github.com/esoteric-programmer/weasyprint-go/internal/layout"
)

// Notes are shown by the note area of the page of their call, which
// pushes the page content down.
func TestNotes(t *testing.T) {
	doc := renderString(t, `<style>@page{size:100px 40px;margin:0}
		body{margin:0;font:10px/1 sans-serif}
		span{display:block;position:note(note)}</style>
		<p style="margin:0">a<span>first</span></p>
		<p style="margin:0;break-before:page">b<span>second</span>c<span>third</span></p>`)
	if len(doc.Pages) != 2 {
		t.Fatalf("%d pages", len(doc.Pages))
	}
	for i, want := range [][]string{{"1. first"}, {"2. second", "3. third"}} {
		var area *layout.Box
		for _, ch := range doc.lpages()[i].Box.Children {
			if ch.Pseudo == "note-area" {
				area = ch
			}
		}
		if area == nil || len(area.Children) != len(want) {
			t.Fatalf("page %d: note area %v", i+1, area)
		}
		root := doc.lpages()[i].Box.Children[0]
		if root.Y < area.Y+area.H-0.01 {
			t.Errorf("page %d: content at %v above the end of the note area %v", i+1, root.Y, area.Y+area.H)
		}
	}
	// Calls link to notes and back.
	var internal int
	for _, p := range doc.Pages {
		for _, l := range p.Links {
			if l.Type == "internal" {
				internal++
			}
		}
	}
	if internal != 6 {
		t.Errorf("%d internal links, want 6", internal)
	}
	if _, missing := doc.ResolveLinks(); len(missing) != 0 {
		t.Errorf("missing anchors %v", missing)
	}
}
