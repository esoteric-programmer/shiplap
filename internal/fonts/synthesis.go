package fonts

import (
	"strconv"
	"strings"
	"sync"
)

// Synthetic bold and oblique, decided like fontconfig: <match
// target="font"> rules (90-synthetic.conf on most systems) set the
// embolden flag and the matrix of fonts lacking the requested weight or
// slant, and Pango draws them emboldened and slanted.

type synthTest struct {
	pattern bool   // tests the requested pattern instead of the font
	name    string // weight, slant, family
	compare string // eq, not_eq, less, less_eq, more, more_eq, contains, not_contains
	num     float64
	str     string
}

type synthRule struct {
	tests    []synthTest
	embolden *bool
	matrix   *[4]float64 // xx, xy, yx, yy
	multiply bool        // the matrix multiplies the current one
	weight   *float64
	slant    *float64
}

// fontconfig constants, on its weight and slant scales.
var fcConsts = map[string]float64{
	"thin": 0, "extralight": 40, "ultralight": 40, "light": 50, "demilight": 55, "semilight": 55,
	"book": 75, "regular": 80, "normal": 80, "medium": 100, "demibold": 180, "semibold": 180,
	"bold": 200, "extrabold": 205, "ultrabold": 205, "black": 210, "heavy": 210,
	"roman": 0, "italic": 100, "oblique": 110,
}

// fcWeight converts a CSS (OpenType) weight to fontconfig's scale, like
// FcWeightFromOpenTypeDouble.
func fcWeight(w float64) float64 {
	ot := []float64{100, 200, 300, 350, 380, 400, 500, 600, 700, 800, 900}
	fc := []float64{0, 40, 50, 55, 75, 80, 100, 180, 200, 205, 210}
	if w <= ot[0] {
		return fc[0]
	}
	for i := 1; i < len(ot); i++ {
		if w <= ot[i] {
			return fc[i-1] + (w-ot[i-1])*(fc[i]-fc[i-1])/(ot[i]-ot[i-1])
		}
	}
	return fc[len(fc)-1]
}

// synthValue reads a constant, a number or a boolean of a test or edit.
func synthValue(n *xmlNode) (float64, string, bool) {
	if len(n.Children) != 1 {
		return 0, "", false
	}
	c := &n.Children[0]
	text := strings.TrimSpace(c.Text)
	switch c.XMLName.Local {
	case "const":
		v, ok := fcConsts[text]
		return v, "", ok
	case "int", "double":
		v, err := strconv.ParseFloat(text, 64)
		return v, "", err == nil
	case "string":
		return 0, text, true
	case "bool":
		if text == "true" {
			return 1, "", true
		}
		return 0, "", text == "false"
	}
	return 0, "", false
}

// synthMatrix reads a <matrix> element.
func synthMatrix(n *xmlNode) (*[4]float64, bool) {
	if n.XMLName.Local != "matrix" || len(n.Children) != 4 {
		return nil, false
	}
	var m [4]float64
	for i := range n.Children {
		v, err := strconv.ParseFloat(strings.TrimSpace(n.Children[i].Text), 64)
		if err != nil {
			return nil, false
		}
		m[i] = v
	}
	return &m, true
}

// addSynthRule reads a <match target="font"> rule editing the synthesis
// flags; rules testing or editing other properties are ignored.
func (fc *FontConfig) addSynthRule(n *xmlNode) {
	var r synthRule
	for i := range n.Children {
		c := &n.Children[i]
		switch c.XMLName.Local {
		case "test":
			t := synthTest{pattern: c.attr("target", "default") == "pattern", name: c.attr("name", ""), compare: c.attr("compare", "eq")}
			if t.name != "weight" && t.name != "slant" && t.name != "family" {
				return
			}
			v, str, ok := synthValue(c)
			if !ok || (t.name == "family") != (str != "") {
				return
			}
			t.num, t.str = v, str
			r.tests = append(r.tests, t)
		case "edit":
			mode := c.attr("mode", "assign")
			if mode != "assign" && mode != "assign_replace" {
				continue
			}
			switch c.attr("name", "") {
			case "embolden":
				v, _, ok := synthValue(c)
				if !ok {
					return
				}
				b := v != 0
				r.embolden = &b
			case "weight", "slant":
				v, _, ok := synthValue(c)
				if !ok {
					return
				}
				if c.attr("name", "") == "weight" {
					r.weight = &v
				} else {
					r.slant = &v
				}
			case "matrix":
				if len(c.Children) != 1 {
					return
				}
				e := &c.Children[0]
				if m, ok := synthMatrix(e); ok {
					r.matrix = m
				} else if e.XMLName.Local == "times" && len(e.Children) == 2 && e.Children[0].XMLName.Local == "name" {
					m, ok := synthMatrix(&e.Children[1])
					if !ok {
						return
					}
					r.matrix, r.multiply = m, true
				} else {
					return
				}
			}
		}
	}
	if r.embolden != nil || r.matrix != nil {
		fc.synth = append(fc.synth, r)
	}
}

// defaultSynthesis are fontconfig's 90-synthetic.conf rules, used without
// fontconfig configuration.
var defaultSynthesis = sync.OnceValue(func() *FontConfig {
	fc := &FontConfig{}
	fc.parseConfig(`<fontconfig>
<match target="font">
	<test name="slant"><const>roman</const></test>
	<test target="pattern" name="slant" compare="not_eq"><const>roman</const></test>
	<edit name="matrix" mode="assign"><times><name>matrix</name>
		<matrix><double>1</double><double>0.2</double><double>0</double><double>1</double></matrix>
	</times></edit>
	<edit name="slant" mode="assign"><const>oblique</const></edit>
</match>
<match target="font">
	<test name="weight" compare="less_eq"><const>medium</const></test>
	<test target="pattern" name="weight" compare="more_eq"><const>bold</const></test>
	<edit name="embolden" mode="assign"><bool>true</bool></edit>
	<edit name="weight" mode="assign"><const>bold</const></edit>
</match>
</fontconfig>`)
	return fc
})

// Synthesis tells whether a face of the given weight and slant, selected
// for the requested CSS weight and style, is emboldened, and the matrix
// (xx, xy, yx, yy) slanting it, according to the fontconfig rules.
//
// Like browsers, weights from 600 ask for bold: fontconfig's rules only
// embolden from 700, so 600 to 699 are tested as 700.
func (l *Library) Synthesis(fi *FaceInfo, weight float64, italic bool, reqWeight float64, reqItalic bool) (bool, [4]float64) {
	fc := l.fontConfig()
	if fc == nil {
		fc = defaultSynthesis()
	}
	if reqWeight >= 600 && reqWeight < 700 {
		reqWeight = 700
	}
	return fc.synthesis(fi, weight, italic, reqWeight, reqItalic)
}

func (fc *FontConfig) synthesis(fi *FaceInfo, weight float64, italic bool, reqWeight float64, reqItalic bool) (bool, [4]float64) {
	slant := func(i bool) float64 {
		if i {
			return 100
		}
		return 0
	}
	fw, fs := fcWeight(weight), slant(italic)
	pw, ps := fcWeight(reqWeight), slant(reqItalic)
	embolden := false
	m := [4]float64{1, 0, 0, 1}
	for _, r := range fc.synth {
		match := true
		for _, t := range r.tests {
			if t.name == "family" {
				eq := false
				if !t.pattern && fi != nil {
					for _, f := range fi.Families {
						eq = eq || familyEqual(f, t.str)
					}
				}
				switch t.compare {
				case "eq", "contains":
				case "not_eq", "not_contains":
					eq = !eq
				default:
					eq = false
				}
				match = match && eq
				continue
			}
			v := map[bool]map[string]float64{false: {"weight": fw, "slant": fs}, true: {"weight": pw, "slant": ps}}[t.pattern][t.name]
			var ok bool
			switch t.compare {
			case "eq":
				ok = v == t.num
			case "not_eq":
				ok = v != t.num
			case "less":
				ok = v < t.num
			case "less_eq":
				ok = v <= t.num
			case "more":
				ok = v > t.num
			case "more_eq":
				ok = v >= t.num
			}
			match = match && ok
		}
		if !match {
			continue
		}
		if r.embolden != nil {
			embolden = *r.embolden
		}
		if r.matrix != nil {
			a := *r.matrix
			if r.multiply {
				m = [4]float64{m[0]*a[0] + m[1]*a[2], m[0]*a[1] + m[1]*a[3], m[2]*a[0] + m[3]*a[2], m[2]*a[1] + m[3]*a[3]}
			} else {
				m = a
			}
		}
		if r.weight != nil {
			fw = *r.weight
		}
		if r.slant != nil {
			fs = *r.slant
		}
	}
	return embolden, m
}
