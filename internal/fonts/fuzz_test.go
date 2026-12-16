package fonts

import (
	"os"
	"path/filepath"
	"testing"
)

func FuzzParse(f *testing.F) {
	files, _ := filepath.Glob("testdata/*")
	for _, name := range files {
		if data, err := os.ReadFile(name); err == nil {
			f.Add(data)
		}
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		n := NumFaces(data)
		if n > 4 {
			n = 4
		}
		for i := 0; i < n || i == 0; i++ {
			font, err := Parse(data, i)
			if err != nil {
				continue
			}
			font.Families()
			glyphs := map[uint16]bool{0: true}
			for _, r := range "AVfi1é😀ا" {
				glyphs[font.GlyphIndex(r)] = true
			}
			for g := uint16(0); g < 16; g++ {
				glyphs[g] = true
			}
			for g := range glyphs {
				font.Advance(g)
				font.GlyphOutline(g)
				font.GlyphExtents(g)
				font.GlyphPNG(g)
				font.KernTable(g, g+1)
			}
			for _, a := range font.Axes() {
				font.Normalize(map[string]float64{a.Tag: a.Max})
			}
			font.NamedInstances()
			font.CFFCIDs()
			font.Subset(glyphs)
			font.Subset(glyphs, true)
			font.Standalone()
		}
	})
}
