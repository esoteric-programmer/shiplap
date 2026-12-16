package images

import (
	"os"
	"path/filepath"
	"testing"
)

func FuzzDecode(f *testing.F) {
	recoverPanics, maxPixels = false, 1<<22
	f.Cleanup(func() { recoverPanics, maxPixels = true, MaxPixels })
	files, _ := filepath.Glob("testdata/*")
	for _, name := range files {
		if st, err := os.Stat(name); err == nil && st.Size() < 16<<10 {
			if data, err := os.ReadFile(name); err == nil {
				f.Add(data)
			}
		}
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		im, err := Decode(data, "", "http://fuzz.invalid/i")
		if err != nil || im == nil {
			return
		}
		if im.SVG == nil && im.EPS == nil && im.JPEG == nil && im.Pixels != nil {
			if c := im.Components; c > 0 && len(im.Pixels) < im.Width*im.Height*c {
				t.Fatalf("%d pixel bytes for %dx%dx%d", len(im.Pixels), im.Width, im.Height, c)
			}
		}
		im.IntrinsicSize()
		for _, a := range []int{90, 180, 270} {
			im.Oriented(Orientation{Angle: a, Flip: true})
		}
	})
}

func FuzzSVG(f *testing.F) {
	for _, s := range []string{
		`<svg xmlns="http://www.w3.org/2000/svg" width="1in" height="2em" viewBox="0 0 10 10"><style>@font-face{font-family:x;src:url(a)} rect{fill:red}</style><rect id="a" width="5" height="5"/><use href="#a"/></svg>`,
		`<svg><path d="M1,2 3,4zm5 6c1 2 3 4 5 6s1 2 3 4t5 6a1 2 3 1 0 4 5"/></svg>`,
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if _, err := ParseSVG(data, "http://fuzz.invalid/i.svg"); err != nil {
			return
		}
		ParsePath(string(data))
		ParseNumbers(string(data))
	})
}
