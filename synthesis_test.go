package weasyprint

import (
	"bytes"
	"path/filepath"
	"testing"
)

// Fonts without bold or italic faces are emboldened and slanted, as
// fontconfig's synthesis flags ask, unless font-synthesis disables it.
func TestSyntheticBoldItalic(t *testing.T) {
	font, err := filepath.Abs("internal/fonts/testdata/sub.ttf")
	if err != nil {
		t.Fatal(err)
	}
	face := `<style>@font-face { font-family: T; src: url(file://` + filepath.ToSlash(font) + `) } p { font-family: T }</style>`
	for _, c := range []struct {
		style       string
		bold, slant bool
	}{
		{"", false, false},
		{"font-weight: bold", true, false},
		{"font-style: italic", false, true},
		{"font-weight: bold; font-style: oblique", true, true},
		{"font-weight: bold; font-style: italic; font-synthesis: none", false, false},
		{"font-weight: bold; font-style: italic; font-synthesis: style", false, true},
		{"font-style: italic; font-synthesis-style: oblique-only", false, false},
		{"font-weight: 600", true, false},
		{"font-weight: 500", false, false},
	} {
		_, pdf := render(t, face+`<p style="`+c.style+`">Hello</p>`, &Options{Uncompressed: true})
		if got := bytes.Contains(pdf, []byte("2 Tr")); got != c.bold {
			t.Errorf("%q: emboldened %v", c.style, got)
		}
		if got := bytes.Contains(pdf, []byte(" 0.2 -1 ")); got != c.slant {
			t.Errorf("%q: slanted %v", c.style, got)
		}
	}
	// NoFontSynthesis disables it whatever the document says.
	_, pdf := render(t, face+`<p style="font-weight: bold; font-style: italic; font-synthesis: weight style">Hello</p>`,
		&Options{Uncompressed: true, NoFontSynthesis: true})
	if bytes.Contains(pdf, []byte("2 Tr")) || bytes.Contains(pdf, []byte(" 0.2 -1 ")) {
		t.Error("synthesized with NoFontSynthesis")
	}
}
