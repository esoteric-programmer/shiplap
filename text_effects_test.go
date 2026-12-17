package weasyprint

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/esoteric-programmer/weasyprint-go/internal/layout"
)

func testFontFace(t *testing.T) string {
	t.Helper()
	font, err := filepath.Abs("internal/fonts/testdata/sub.ttf")
	if err != nil {
		t.Fatal(err)
	}
	return `<style>@font-face { font-family: T; src: url(file://` + filepath.ToSlash(font) + `) } p { font-family: T; font-size: 20px }</style>`
}

// font-style: oblique <angle> slants by the angle.
func TestObliqueAngle(t *testing.T) {
	face := testFontFace(t)
	for _, c := range []struct{ style, want string }{
		{"font-style: oblique 30deg", " 0.5774 -1 "},
		{"font: oblique -10deg 20px T", " -0.1763 -1 "},
		{"font-style: oblique", " 0.2 -1 "},
		{"font-style: oblique 0deg", " 0 -1 "},
	} {
		_, pdf := render(t, face+`<p style="`+c.style+`">Hello</p>`, &Options{Uncompressed: true})
		if !bytes.Contains(pdf, []byte(c.want)) {
			t.Errorf("%q: no %q text matrix", c.style, c.want)
		}
	}
}

// -webkit-text-stroke outlines text; -webkit-text-fill-color fills it.
func TestTextStroke(t *testing.T) {
	face := testFontFace(t)
	_, pdf := render(t, face+`<p style="-webkit-text-stroke: 2px red; -webkit-text-fill-color: transparent">Hello</p>`, &Options{Uncompressed: true})
	if !bytes.Contains(pdf, []byte("1 Tr")) || !bytes.Contains(pdf, []byte("2 w")) || !bytes.Contains(pdf, []byte("1 0 0 RG")) {
		t.Error("text not stroked")
	}
	if bytes.Contains(pdf, []byte("0 Tr")) {
		t.Error("transparent text filled")
	}
	_, pdf = render(t, face+`<p style="-webkit-text-stroke: 2px red">Hello</p>`, &Options{Uncompressed: true})
	if !bytes.Contains(pdf, []byte("0 Tr")) || !bytes.Contains(pdf, []byte("1 Tr")) {
		t.Error("text not filled and stroked")
	}
}

// Underlines skip the ink of descenders unless skip-ink is none.
func TestSkipInk(t *testing.T) {
	face := testFontFace(t)
	_, pdf := render(t, face+`<p style="text-decoration: underline">gjpqy</p>`, &Options{Uncompressed: true})
	_, none := render(t, face+`<p style="text-decoration: underline; text-decoration-skip-ink: none">gjpqy</p>`, &Options{Uncompressed: true})
	if !bytes.Contains(pdf, []byte("W n")) {
		t.Error("underline not clipped around descenders")
	}
	if bytes.Contains(none, []byte("W n")) {
		t.Error("underline clipped with skip-ink: none")
	}
}

// Emphasis marks are drawn over each letter but spaces and punctuation;
// subscripts and superscripts are emulated without subs and sups.
func TestEmphasisAndPosition(t *testing.T) {
	face := testFontFace(t)
	_, pdf := render(t, face+`<p style="text-emphasis: filled circle">ab, c</p>`, &Options{Uncompressed: true})
	if n := bytes.Count(pdf, []byte(" Tm")); n != 4 {
		t.Errorf("%d text runs, want the text and 3 marks", n)
	}
	doc, _ := render(t, face+`<p>a<span style="font-variant-position: super">2</span><span style="font-variant-position: sub; font-synthesis: none">3</span></p>`, nil)
	var offsets []float64
	for _, p := range doc.lpages() {
		p.Box.Descendants(func(b *layout.Box) {
			if b.Kind == layout.KText && b.Shaped != nil && strings.ContainsAny(b.Text, "23") {
				offsets = append(offsets, b.Shaped.Glyphs[b.Start].YOff)
			}
		})
	}
	if len(offsets) != 2 || offsets[0] <= 0 || offsets[1] != 0 {
		t.Errorf("glyph offsets %v, want raised superscript and unchanged subscript", offsets)
	}
}
