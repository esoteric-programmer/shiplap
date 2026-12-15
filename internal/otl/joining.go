package otl

import "unicode"

// Cursive joining of Arabic, Syriac, Mongolian, N'Ko and other joining
// scripts, ported from HarfBuzz 8.3 (hb-ot-shaper-arabic.cc, Old MIT
// license, see LICENSE.harfbuzz).

// Joining forms, as returned by JoiningForms.
const (
	FormNone = iota
	FormIsol
	FormFina
	FormInit
	FormMedi
	FormFin2
	FormFin3
	FormMed2
)

// Joining types and groups (columns of the state machine).
const (
	jtU = iota
	jtL
	jtR
	jtD
	jgAlaph
	jgDalathRish
	jtT = 7
	jtX = 8
)

func joiningType(r rune) int {
	for _, rg := range joiningRanges {
		if r >= rg[0] && r <= rg[1] {
			if t := int(joiningTable[r-rg[0]+rg[2]]); t != jtX {
				return t
			}
			break
		}
	}
	if unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf) {
		return jtT
	}
	return jtU
}

// joiningStates is HarfBuzz's arabic_state_table: per state and joining
// type, the action for the previous character, the action for the
// current one and the next state.
var joiningStates = [7][6][3]uint8{
	// 0: prev was U, not willing to join.
	{{FormNone, FormNone, 0}, {FormNone, FormIsol, 2}, {FormNone, FormIsol, 1}, {FormNone, FormIsol, 2}, {FormNone, FormIsol, 1}, {FormNone, FormIsol, 6}},
	// 1: prev was R or ISOL/ALAPH, not willing to join.
	{{FormNone, FormNone, 0}, {FormNone, FormIsol, 2}, {FormNone, FormIsol, 1}, {FormNone, FormIsol, 2}, {FormNone, FormFin2, 5}, {FormNone, FormIsol, 6}},
	// 2: prev was D/L in ISOL form, willing to join.
	{{FormNone, FormNone, 0}, {FormNone, FormIsol, 2}, {FormInit, FormFina, 1}, {FormInit, FormFina, 3}, {FormInit, FormFina, 4}, {FormInit, FormFina, 6}},
	// 3: prev was D in FINA form, willing to join.
	{{FormNone, FormNone, 0}, {FormNone, FormIsol, 2}, {FormMedi, FormFina, 1}, {FormMedi, FormFina, 3}, {FormMedi, FormFina, 4}, {FormMedi, FormFina, 6}},
	// 4: prev was FINA ALAPH, not willing to join.
	{{FormNone, FormNone, 0}, {FormNone, FormIsol, 2}, {FormMed2, FormIsol, 1}, {FormMed2, FormIsol, 2}, {FormMed2, FormFin2, 5}, {FormMed2, FormIsol, 6}},
	// 5: prev was FIN2/FIN3 ALAPH, not willing to join.
	{{FormNone, FormNone, 0}, {FormNone, FormIsol, 2}, {FormIsol, FormIsol, 1}, {FormIsol, FormIsol, 2}, {FormIsol, FormFin2, 5}, {FormIsol, FormIsol, 6}},
	// 6: prev was DALATH/RISH, not willing to join.
	{{FormNone, FormNone, 0}, {FormNone, FormIsol, 2}, {FormNone, FormIsol, 1}, {FormNone, FormIsol, 2}, {FormNone, FormFin3, 5}, {FormNone, FormIsol, 6}},
}

// HasJoining tells whether a text has characters of a joining script.
func HasJoining(runes []rune) bool {
	for _, r := range runes {
		if t := joiningType(r); t >= jtL && t <= jgDalathRish && (r < 0x200c || r > 0x2069) {
			return true
		}
	}
	return false
}

// JoiningForms returns the joining form of each character of a text
// (HarfBuzz's arabic_joining).
func JoiningForms(runes []rune) []uint8 { return JoiningFormsContext(nil, runes, nil) }

// JoiningFormsContext is JoiningForms with the characters before and
// after the text (HarfBuzz's buffer context), for texts split in inline
// boxes.
func JoiningFormsContext(before, runes, after []rune) []uint8 {
	forms := make([]uint8, len(runes))
	prev, state := -1, uint8(0)
	for i := len(before) - 1; i >= 0; i-- {
		if t := joiningType(before[i]); t != jtT {
			state = joiningStates[state][t][2]
			break
		}
	}
	for i, r := range runes {
		t := joiningType(r)
		if t == jtT {
			continue
		}
		e := joiningStates[state][t]
		if e[0] != FormNone && prev >= 0 {
			forms[prev] = e[0]
		}
		forms[i] = e[1]
		prev, state = i, e[2]
	}
	for _, r := range after {
		if t := joiningType(r); t != jtT {
			if e := joiningStates[state][t]; e[0] != FormNone && prev >= 0 {
				forms[prev] = e[0]
			}
			break
		}
	}
	// Mongolian variation selectors take the form of their base.
	for i := 1; i < len(runes); i++ {
		if r := runes[i]; (r >= 0x180b && r <= 0x180d || r == 0x180f) && runes[i-1] >= 0x1800 && runes[i-1] <= 0x18af {
			forms[i] = forms[i-1]
		}
	}
	return forms
}

// JoiningScript tells whether a script (ISO 15924) is shaped with
// joining forms.
func JoiningScript(iso string) bool {
	return iso == "Arab" || iso == "Syrc" || useArabicJoining[iso]
}
