package ps

import (
	"testing"
	"time"
)

func FuzzRenderEPS(f *testing.F) {
	for _, s := range []string{
		"%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 10 10\nnewpath 0 0 moveto 10 10 lineto stroke 1 0 0 setrgbcolor 0 0 5 5 rectfill\n",
		"/a { 1 add } def 0 10 { a } repeat pop [1 2 3] { 2 mul } forall (str) length 3 dict begin /x 1 def end gsave 2 2 scale grestore showpage",
		"/Helvetica findfont 12 scalefont setfont 1 1 moveto (Hi) show 0 0 1 0 360 arc closepath clip fill",
		"<< /ShadingType 2 /ColorSpace /DeviceRGB /Coords [0 0 1 1] /Function << /FunctionType 2 /Domain [0 1] /C0 [1 0 0] /C1 [0 0 1] /N 1 >> >> shfill",
		"2 2 8 [2 0 0 2 0 0] {<ff00ff00>} image currentfile 4 string readhexstring pop",
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = RenderEPS(data, [4]float64{0, 0, 10, 10}, Options{MaxSteps: 200000, Timeout: 2 * time.Second})
	})
}
