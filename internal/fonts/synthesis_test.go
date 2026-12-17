package fonts

import "testing"

func TestSynthesisRules(t *testing.T) {
	fc := defaultSynthesis()
	shear := [4]float64{1, 0.2, 0, 1}
	id := [4]float64{1, 0, 0, 1}
	for _, c := range []struct {
		weight    float64
		italic    bool
		reqWeight float64
		reqItalic bool
		bold      bool
		matrix    [4]float64
	}{
		{400, false, 400, false, false, id},
		{400, false, 700, false, true, id},
		{400, false, 600, false, false, id}, // fontconfig: only from bold
		{500, false, 900, true, true, shear},
		{600, false, 700, false, false, id},
		{400, true, 400, true, false, id},
		{700, false, 700, true, false, shear},
	} {
		bold, m := fc.synthesis(nil, c.weight, c.italic, c.reqWeight, c.reqItalic)
		if bold != c.bold || m != c.matrix {
			t.Errorf("%+v: got %v %v", c, bold, m)
		}
	}
	// Later rules override earlier ones, and family tests restrict them.
	fc2 := &FontConfig{}
	fc2.parseConfig(`<fontconfig>
<match target="font"><test target="pattern" name="weight" compare="more_eq"><int>200</int></test>
	<edit name="embolden"><bool>true</bool></edit></match>
<match target="font"><test name="family"><string>No Fake</string></test>
	<edit name="embolden"><bool>false</bool></edit></match>
</fontconfig>`)
	if bold, _ := fc2.synthesis(&FaceInfo{Families: []string{"other"}}, 400, false, 700, false); !bold {
		t.Error("not emboldened")
	}
	if bold, _ := fc2.synthesis(&FaceInfo{Families: []string{"no fake"}}, 400, false, 700, false); bold {
		t.Error("emboldened despite the rule")
	}
}
