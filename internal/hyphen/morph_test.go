package hyphen

import (
	"reflect"
	"testing"
)

func TestLigatureBreaksGerman(t *testing.T) {
	for word, want := range map[string][]int{
		"Auflage":     {3},
		"Schilfflöte": {6},
		"Kaufleute":   {4},
		"offen":       nil,
		"Pfiff":       nil,
		"Stofffluss":  {5},
		"Auffahrt":    {3},
		"Schiff":      nil,
		"Dorffest":    {4},
	} {
		got := LigatureBreaks("de", word)
		if len(got) == 0 && len(want) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %v, want %v", word, got, want)
		}
	}
}

func TestLigatureBreaksEnglish(t *testing.T) {
	for word, want := range map[string][]int{
		"shelfful": {5},
		"selfish":  {4},
		"halflife": {4},
		"offline":  {3},
		"office":   nil,
		"chiefly":  {5},
		"fluffy":   nil,
		"offing":   {3},
	} {
		got := LigatureBreaks("en-US", word)
		if len(got) == 0 && len(want) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %v, want %v", word, got, want)
		}
	}
	if LigatureBreaks("fr", "shelfful") != nil {
		t.Error("French words are not broken")
	}
}

func TestGrades(t *testing.T) {
	g := GraderFor("de-DE")
	d := ForLang("de-DE")
	for word, want := range map[string]string{
		"Mineralwasser":             "Mi3ne3ral1was3ser",
		"Dienstaufsichtsbeschwerde": "",
		"Mineralwasserflasche":      "",
	} {
		pts := d.Positions(word, 2, 2)
		gr := g.Grades(word, pts)
		rs := []rune(word)
		out := ""
		last := 0
		for i, p := range pts {
			out += string(rs[last:p]) + string(rune('0'+gr[i]))
			last = p
		}
		out += string(rs[last:])
		t.Logf("%s", out)
		if want != "" && out != want {
			t.Errorf("%s: got %s, want %s", word, out, want)
		}
	}
	if GraderFor("en") != nil {
		t.Error("English is not graded")
	}
}
