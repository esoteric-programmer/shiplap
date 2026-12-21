package shiplap

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/esoteric-programmer/shiplap/internal/layout"
	"github.com/esoteric-programmer/shiplap/internal/text"
)

// lineWidths returns, per paragraph, the widths of its lines and the
// available width.
func lineWidths(d *Document) (lines [][]float64, avail []float64) {
	for _, p := range d.lpages() {
		p.Box.Descendants(func(b *layout.Box) {
			if b.Kind != layout.KBlock || len(b.Children) == 0 || b.Children[0].Kind != layout.KLine {
				return
			}
			var ws []float64
			for _, l := range b.Children {
				if l.Kind == layout.KLine {
					ws = append(ws, l.W)
				}
			}
			lines = append(lines, ws)
			avail = append(avail, b.W)
		})
	}
	return
}

func TestTextWrapPretty(t *testing.T) {
	txt := strings.Repeat("Die Donaudampfschifffahrtsgesellschaft beantragte beim Bundesverfassungsgericht eine Überprüfung der Rechtschreibreform, weil die Silbentrennung uneinheitlich war. ", 3)
	for _, width := range []string{"40mm", "70mm", "100mm"} {
		for _, align := range []string{"justify", "left"} {
			src := `<style>p{font:11pt serif;hyphens:auto;width:` + width + `;text-align:` + align + `}</style>` +
				`<p lang=de>` + txt + `</p><p lang=de style="text-wrap-style:pretty">` + txt + `</p>`
			doc, _ := render(t, src, nil)
			lines, avail := lineWidths(doc)
			if len(lines) < 2 {
				t.Fatalf("got %d paragraphs", len(lines))
			}
			lines, avail = lines[len(lines)-2:], avail[len(avail)-2:]
			for k, ws := range lines {
				for _, w := range ws {
					if w > avail[k]+0.5 {
						t.Errorf("%s %s paragraph %d: line of %.1f in %.1f", width, align, k, w, avail[k])
					}
				}
			}
			if len(lines[1]) > len(lines[0])+1 {
				t.Errorf("%s %s: pretty uses %d lines, greedy %d", width, align, len(lines[1]), len(lines[0]))
			}
		}
	}
}

func TestTextWrapBalance(t *testing.T) {
	doc, _ := render(t, `<h1 style="width:300px;font:20px serif;text-wrap:balance">A rather long heading that wraps onto a second line</h1>`, nil)
	lines, _ := lineWidths(doc)
	ws := lines[len(lines)-1]
	if len(ws) != 2 {
		t.Fatalf("lines %v", lines)
	}
	if d := ws[0] - ws[1]; d > 40 || d < -40 {
		t.Errorf("unbalanced lines %v", ws)
	}
}

func TestTextWrapMode(t *testing.T) {
	doc, _ := render(t, `<p style="width:100px;text-wrap-mode:nowrap">one two three four five six</p>`, nil)
	lines, _ := lineWidths(doc)
	if ws := lines[len(lines)-1]; len(ws) != 1 {
		t.Fatalf("nowrap: lines %v", lines)
	}
}

func TestHyphenationRules(t *testing.T) {
	src := `<style>p{width:30px;hyphens:auto;font:16px serif}</style><p lang=de>Silbentrennung</p>`
	count := func(opts *Options) int {
		doc, _ := render(t, src, opts)
		lines, _ := lineWidths(doc)
		return len(lines[len(lines)-1])
	}
	if n := count(nil); n < 2 {
		t.Fatalf("built-in: %d lines", n)
	}
	if n := count(&Options{HyphenationRules: []HyphenationRules{{Lang: "de", Exceptions: []byte("Silbentrennung")}}}); n != 1 {
		t.Errorf("exception: %d lines", n)
	}
}

func TestHyphenateWord(t *testing.T) {
	r, err := HyphenateWord("Silbentrennung", "de", nil)
	if err != nil || r.Hyphenated != "Sil-ben-tren-nung" || len(r.Positions) != 3 || r.Positions[0] != 3 ||
		r.Dictionary == "" || r.Left != 2 {
		t.Errorf("de: %+v %v", r, err)
	}
	// Parts between non-letters are hyphenated separately.
	r, _ = HyphenateWord("e-mail-Adresse", "de", nil)
	if len(r.Positions) != 1 || r.Positions[0] != 12 {
		t.Errorf("e-mail-Adresse: %+v", r)
	}
	// User exceptions.
	r, err = HyphenateWord("Weasyprint", "en", &Options{HyphenationRules: []HyphenationRules{{Lang: "en", Exceptions: []byte("weasy-print")}}})
	if err != nil || r.Hyphenated != "Weasy-print" || len(r.Exceptions) != 1 || !strings.HasSuffix(r.Dictionary, "+ user rules") {
		t.Errorf("exception: %+v %v", r, err)
	}
	// No patterns.
	r, _ = HyphenateWord("word", "xx", nil)
	if r.Dictionary != "" || len(r.Positions) != 0 || r.Hyphenated != "word" {
		t.Errorf("xx: %+v", r)
	}
}

func TestHyphenationRuleLayers(t *testing.T) {
	// A program's list, the user's global configuration and the
	// document's configuration, in that order: later lists win.
	opts := &Options{HyphenationRules: []HyphenationRules{
		{Lang: "en", Exceptions: []byte("weasy-print ta-ble")},
		{Lang: "en", Exceptions: []byte("weasyp-rint")},
		{Lang: "en-GB", Exceptions: []byte("weas-yprint")},
	}}
	for _, c := range [][3]string{{"Weasyprint", "en", "Weasyp-rint"}, {"Weasyprint", "en-GB", "Weas-yprint"},
		{"table", "en-GB", "ta-ble"}, {"hyphenation", "en", "hy-phen-ation"}} {
		r, err := HyphenateWord(c[0], c[1], opts)
		if err != nil || r.Hyphenated != c[2] {
			t.Errorf("%s (%s): %+v %v, want %s", c[0], c[1], r, err, c[2])
		}
	}
}

// lineTexts returns the text of each line of the paragraphs, with the
// hyphens added at breaks.
func lineTexts(d *Document) [][]string {
	var out [][]string
	for _, p := range d.lpages() {
		p.Box.Descendants(func(b *layout.Box) {
			if b.Kind != layout.KBlock || len(b.Children) == 0 || b.Children[0].Kind != layout.KLine {
				return
			}
			var lines []string
			for _, l := range b.Children {
				var s strings.Builder
				l.Descendants(func(t *layout.Box) {
					if t.Kind == layout.KText {
						s.WriteString(t.AllText() + t.Hyphen)
					}
				})
				lines = append(lines, strings.TrimSpace(s.String()))
			}
			out = append(out, lines)
		})
	}
	return out
}

// With overflow-wrap: anywhere, lines break between letters only when no
// space or hyphenation point fits, with greedy and pretty wrapping. With
// word-break: break-all, letters are ordinary break opportunities, filled
// greedily like in browsers (CSS Text 3 treats them as ideographs), unless
// BreakAllLastResort asks for WeasyPrint's behavior.
func TestAnywherePrefersGoodBreaks(t *testing.T) {
	txt := "The international representatives discussed extraordinary circumstances regarding incomprehensibilities and the reorganization."
	long := "a " + strings.Repeat("x", 40) + " yy zz"
	doc, _ := render(t, `<html lang=en><style>p{width:150px;font:12px 'DejaVu Sans';word-break:break-all}</style><p>`+txt+`</p>`, nil)
	inside := false
	for _, l := range lineTexts(doc)[0] {
		inside = inside || !strings.HasSuffix(l, " ") && !strings.HasSuffix(l, ".") && !strings.Contains(" "+txt+" ", " "+strings.Fields(l)[len(strings.Fields(l))-1]+" ")
	}
	if !inside {
		t.Error("break-all lines all end at word boundaries")
	}
	// The same for break-all with BreakAllLastResort (--break-all-last-resort),
	// like WeasyPrint.
	for _, style := range []string{"overflow-wrap:anywhere", "word-break:break-all"} {
		for _, wrap := range []string{"auto", "pretty"} {
			src := `<html lang=en><style>p{width:150px;font:12px 'DejaVu Sans';text-align:justify;hyphens:auto;` +
				style + `;text-wrap-style:` + wrap + `}</style><p>` + txt + `</p><p>` + long + `</p>`
			doc, _ := render(t, src, &Options{BreakAllLastResort: true})
			paras := lineTexts(doc)
			if len(paras) != 2 {
				t.Fatalf("%d paragraphs", len(paras))
			}
			words := map[string]bool{}
			for _, w := range strings.Fields(strings.TrimSuffix(txt, ".")) {
				words[w] = true
			}
			for _, l := range paras[0][:len(paras[0])-1] {
				f := strings.Fields(l)
				lastWord := f[len(f)-1]
				if !strings.HasSuffix(lastWord, "‐") && !words[lastWord] {
					t.Errorf("%s %s: line %q ends inside a word without a hyphen", style, wrap, l)
				}
			}
			// The long word is broken between letters, but only it.
			// (Pretty wrapping may leave "zz" alone on the last line
			// rather than the end of the long word on an unjustified
			// line.)
			ls := paras[1]
			joined := " " + strings.Join(ls, " ") + " "
			if len(ls) < 3 || ls[0] != "a" || !strings.Contains(joined, " yy ") || !strings.HasSuffix(joined, " zz ") {
				t.Errorf("%s %s: long word lines %q", style, wrap, ls)
			}
		}
	}
}

// Preserved spaces of pre-wrap text hang at the end of lines: a line of
// spaces is kept, and they do not move right-aligned text.
func TestPreWrapHangingSpaces(t *testing.T) {
	doc, _ := render(t, `<style>@page{margin:0} body{margin:0} div{font:20px monospace;white-space:pre-wrap}</style>
<div id=a style="width:24px"> XX</div>
<div id=b style="width:36px;text-align:right">XX  X</div>`, nil)
	paras := lineTexts(doc)
	if len(paras) < 2 {
		t.Fatalf("paragraphs %q", paras)
	}
	if a := paras[len(paras)-2]; len(a) != 2 || a[1] != "XX" {
		t.Errorf("leading space: lines %q, want a line of space then XX", a)
	}
	// The first line of b ends with hanging spaces: XX is still flush
	// right.
	var first *layout.Box
	boxesByID(doc)["b"][0].box.Children[0].Descendants(func(bx *layout.Box) {
		if bx.Kind == layout.KText && !bx.Hanging && first == nil {
			first = bx
		}
	})
	if first == nil {
		t.Fatal("no text in b")
	}
	if right := first.X + first.W; math.Abs(right-36) > 0.01 {
		t.Errorf("first line of right-aligned text ends at %v, want 36", right)
	}
}

// text-align-last: justify justifies the last line.
func TestTextAlignLastJustify(t *testing.T) {
	doc, _ := render(t, `<style>@page{margin:0} body{margin:0}</style><p style="width:300px;text-align-last:justify">a b</p>`, nil)
	var xs []float64
	doc.lpages()[0].Box.Descendants(func(b *layout.Box) {
		if b.Kind == layout.KText {
			xs = append(xs, b.X+b.W)
		}
	})
	if len(xs) == 0 || xs[len(xs)-1] < 299 {
		t.Errorf("last line not justified: text ends at %v", xs)
	}
}

// overflow-wrap does not break lines that cannot wrap.
func TestOverflowWrapNowrap(t *testing.T) {
	doc, _ := render(t, `<p style="width:50px;overflow-wrap:break-word;white-space:nowrap">aaaaaaaaaaaaaaaaaaaa</p>`, nil)
	n := 0
	doc.lpages()[0].Box.Descendants(func(b *layout.Box) {
		if b.Kind == layout.KLine {
			n++
		}
	})
	if n != 1 {
		t.Errorf("%d lines, want 1", n)
	}
}

// hyphens: none: soft hyphens are no break opportunities.
func TestHyphensNoneSoftHyphen(t *testing.T) {
	doc, _ := render(t, `<p style="width:3em;hyphens:none">aaaa&shy;bbbb&shy;cccc</p>`, nil)
	n := 0
	doc.lpages()[0].Box.Descendants(func(b *layout.Box) {
		if b.Kind == layout.KLine {
			n++
		}
	})
	if n != 1 {
		t.Errorf("%d lines, want 1", n)
	}
}

// text-justify: none disables justification; line-break: loose allows
// breaks before postfixes after ideographs.
func TestTextJustifyNoneAndLooseBreaks(t *testing.T) {
	doc, _ := render(t, `<style>@page{margin:0} body{margin:0}</style><p style="width:300px;text-align-last:justify;text-justify:none">a b</p>`, nil)
	var end float64
	doc.lpages()[0].Box.Descendants(func(b *layout.Box) {
		if b.Kind == layout.KText {
			end = math.Max(end, b.X+b.W)
		}
	})
	if end > 100 {
		t.Errorf("text justified despite text-justify: none (ends at %v)", end)
	}
	if b := text.Breaks([]rune("文\u2103"), text.BreakOptions{Loose: true}); b[1] != text.BreakAllowed {
		t.Error("no loose break before a postfix")
	}
}

func TestPrettyWeightedHyphenation(t *testing.T) {
	// Compounds are broken at their joints (Mineral-wasser-flasche) more
	// often than by greedy wrapping, which treats all points alike.
	joints := map[string][]string{
		"Mineralwasserflasche":      {"Mineral", "Mineralwasser"},
		"Dienstaufsichtsbeschwerde": {"Dienst", "Dienstaufsichts"},
		"Jahresabschlussbericht":    {"Jahres", "Jahresabschluss"},
	}
	count := func(style string) (atJoint, other int) {
		for w := 60; w <= 160; w += 2 {
			src := `<style>p{font:10.5pt "DejaVu Serif";hyphens:auto;width:` + strconv.Itoa(w) + `mm;text-align:justify;text-wrap-style:` + style + `}</style>` +
				`<p lang=de>Hier steht ein Satz über die Mineralwasserflasche im Kühlschrank der Kantine, die Dienstaufsichtsbeschwerde und den Jahresabschlussbericht. ` +
				`Der Jahresabschlussbericht nennt die Mineralwasserflasche und die Dienstaufsichtsbeschwerde noch einmal.</p>`
			doc, _ := render(t, src, nil)
			for _, ls := range lineTexts(doc) {
				for _, l := range ls {
					if !strings.HasSuffix(l, "‐") {
						continue
					}
					fields := strings.Fields(l)
					last := strings.TrimSuffix(fields[len(fields)-1], "‐")
					for word, js := range joints {
						if !strings.HasPrefix(word, last) {
							continue
						}
						found := false
						for _, j := range js {
							found = found || j == last
						}
						if found {
							atJoint++
						} else {
							other++
						}
					}
				}
			}
		}
		return
	}
	pj, po := count("pretty")
	gj, gOther := count("auto")
	t.Logf("pretty: %d at joints, %d elsewhere; greedy: %d at joints, %d elsewhere", pj, po, gj, gOther)
	if pj*(gj+gOther) <= gj*(pj+po) {
		t.Errorf("pretty: %d at joints, %d elsewhere; greedy: %d at joints, %d elsewhere", pj, po, gj, gOther)
	}
}

func TestPrettyWholeParagraph(t *testing.T) {
	// Whole paragraphs: never worse than the window (no overflowing line,
	// no more lines), and laid out the same over several pages.
	txt := strings.Repeat("Typography is the art and technique of arranging type to make written language legible, readable and appealing when displayed. ", 40)
	src := `<style>@page{size:A6}p{font:10pt "DejaVu Serif";hyphens:auto;text-align:justify;text-wrap-style:pretty}</style><p lang=en>` + txt + `</p>`
	doc, _ := render(t, src, nil)
	lines, avail := lineWidths(doc)
	if len(lines) < 2 {
		t.Fatalf("expected several pages, got %d", len(lines))
	}
	for k, ws := range lines {
		for _, w := range ws {
			if w > avail[k]+0.5 {
				t.Errorf("page %d: line of %.1f in %.1f", k, w, avail[k])
			}
		}
	}
}

func TestFontExpansion(t *testing.T) {
	txt := strings.Repeat("Typography is the art and technique of arranging type to make written language legible, readable and appealing. ", 4)
	for _, justify := range []string{"auto", "inter-word"} {
		for _, wrap := range []string{"auto", "pretty"} {
			src := `<style>p{font:10pt "DejaVu Serif";width:80mm;text-align:justify;text-justify:` + justify + `;text-wrap-style:` + wrap + `}</style><p lang=en>` + txt + `</p>`
			doc, _ := render(t, src, nil)
			expanded := 0
			for _, p := range doc.lpages() {
				p.Box.Descendants(func(b *layout.Box) {
					if b.Kind != layout.KLine {
						return
					}
					scale := 0.0
					b.Descendants(func(d *layout.Box) {
						if d.Kind == layout.KText && d.Expansion != 0 {
							if scale != 0 && d.Expansion != scale {
								t.Errorf("line with several expansions")
							}
							scale = d.Expansion
						}
					})
					if scale != 0 {
						expanded++
						if math.Abs(scale-1) > 0.02+1e-9 {
							t.Errorf("%s %s: expansion %v", justify, wrap, scale)
						}
					}
				})
			}
			if justify == "auto" && expanded == 0 {
				t.Errorf("%s %s: no line expanded", justify, wrap)
			}
			if justify == "inter-word" && expanded != 0 {
				t.Errorf("%s %s: %d lines expanded", justify, wrap, expanded)
			}
			if justify == "auto" {
				off, _ := render(t, src, &Options{NoFontExpansion: true})
				for _, p := range off.lpages() {
					p.Box.Descendants(func(b *layout.Box) {
						if b.Kind == layout.KText && b.Expansion != 0 {
							t.Errorf("%s: expanded with NoFontExpansion", wrap)
						}
					})
				}
			}
			lines, avail := lineWidths(doc)
			for k, ws := range lines {
				for i, w := range ws[:len(ws)-1] {
					if math.Abs(w-avail[k]) > 0.01 {
						t.Errorf("%s %s: line %d of %.2f in %.2f", justify, wrap, i, w, avail[k])
					}
				}
			}
		}
	}
}

func TestMarginProtrusion(t *testing.T) {
	txt := `„Typography is the art and technique of arranging type, to make written language legible, readable and appealing.” `
	for _, prot := range []string{"none", "auto"} {
		src := `<style>p{font:10pt "DejaVu Serif";width:60mm;text-align:justify;hyphens:auto;-shiplap-margin-protrusion:` + prot + `}</style><p lang=en>` + strings.Repeat(txt, 3) + `</p>`
		doc, _ := render(t, src, nil)
		var left, right []float64
		var x0, x1 float64
		for _, p := range doc.lpages() {
			p.Box.Descendants(func(b *layout.Box) {
				if b.Kind == layout.KBlock && len(b.Children) > 0 && b.Children[0].Kind == layout.KLine {
					x0, x1 = b.ContentX(), b.ContentX()+b.W
					for _, l := range b.Children[:len(b.Children)-1] {
						first, last := l.Children[0], l.Children[len(l.Children)-1]
						left = append(left, first.X)
						right = append(right, last.X+last.W)
					}
				}
			})
		}
		out := 0
		for i := range left {
			if left[i] < x0-0.01 || right[i] > x1+0.01 {
				out++
			}
		}
		if prot == "none" && out != 0 {
			t.Errorf("none: %d lines outside the box", out)
		}
		if prot == "auto" && out == 0 {
			t.Errorf("auto: no line protrudes")
		}
		for i := range left {
			if left[i] < x0-5 || right[i] > x1+5 {
				t.Errorf("%s: line %d from %.2f to %.2f in %.2f..%.2f", prot, i, left[i], right[i], x0, x1)
			}
		}
	}
}

func TestPrettyPageBreaks(t *testing.T) {
	// Paragraphs broken over pages are set a line shorter or longer
	// rather than leaving a widow (and a gap at the bottom of the page),
	// and pages do not end with a hyphen.
	words := strings.Fields("Der Bericht zeigt, dass die Auflage im vergangenen Geschäftsjahr erheblich gestiegen ist und die Kaufleute die Berechnungen sorgfältig geprüft haben, weil es wichtig war")
	docs, gaps, hyphens := 0, 0, 0
	for n := 60; n < 400; n += 7 {
		var sb strings.Builder
		for i := 0; i < n; i++ {
			sb.WriteString(words[(i*7)%len(words)] + " ")
		}
		src := `<style>@page{size:100mm 60mm;margin:5mm}body{margin:0}p{margin:0;font:10pt/14pt "DejaVu Serif";text-align:justify;hyphens:auto;text-wrap-style:pretty}</style><p lang=de>` + sb.String() + `</p>`
		doc, _ := render(t, src, nil)
		pages := doc.lpages()
		if len(pages) < 2 {
			continue
		}
		docs++
		capacity := 0
		for i, p := range pages {
			k := 0
			var last *layout.Box
			p.Box.Descendants(func(b *layout.Box) {
				if b.Kind == layout.KLine {
					k++
					last = b
				}
			})
			capacity = max(capacity, k)
			if i == len(pages)-1 {
				break
			}
			if k < capacity {
				gaps++
			}
			last.Descendants(func(b *layout.Box) {
				if b.Kind == layout.KText && b.Hyphen != "" {
					hyphens++
				}
			})
		}
	}
	t.Logf("%d documents: %d pages with a gap, %d ending with a hyphen", docs, gaps, hyphens)
	if gaps > docs/8 || hyphens > docs/10 {
		t.Errorf("%d documents: %d pages with a gap, %d ending with a hyphen", docs, gaps, hyphens)
	}
}

func TestItalicCorrection(t *testing.T) {
	// The italic box before ")" is widened, not the one before ".".
	widened := func(src string, opts *Options) (paren, period bool) {
		doc, _ := render(t, src, opts)
		for _, p := range doc.lpages() {
			p.Box.Descendants(func(b *layout.Box) {
				if b.Kind != layout.KText || !b.Spec.Italic || b.Shaped == nil {
					return
				}
				natural := b.Shaped.Pos[b.End] - b.Shaped.Pos[b.Start]
				if b.Expansion != 0 {
					natural *= b.Expansion
				}
				if b.W > natural+0.01 {
					switch string(b.Shaped.Runes[b.Start:b.End]) {
					case "leaf":
						paren = true
					case "shelf":
						period = true
					}
				}
			})
		}
		return
	}
	src := `<style>p{font:16pt "DejaVu Serif";width:120mm;text-align:justify}</style><p lang=en>The word (<i>leaf</i>) and <i>shelf</i>. Some more text for a second line of the paragraph here.</p>`
	if paren, period := widened(src, nil); !paren || period {
		t.Errorf("justified: before ')': %v, before '.': %v", paren, period)
	}
	if paren, _ := widened(src, &Options{NoFontExpansion: true}); paren {
		t.Errorf("corrected without font expansion")
	}
	if paren, _ := widened(strings.Replace(src, "justify", "left", 1), nil); paren {
		t.Errorf("corrected in ragged text")
	}
}

func TestLastLineFit(t *testing.T) {
	src := `<style>p{font:12pt "DejaVu Serif";width:90mm;text-align:justify}</style><p lang=en>` +
		strings.Repeat("Typography is the art and technique of arranging type to make written language legible. ", 3) + `</p>`
	for _, c := range []struct {
		style string
		fit   bool
	}{{"", false}, {"-shiplap-last-line-fit:auto", true}, {"-shiplap-last-line-fit:auto;text-justify:inter-word", true},
		{"-shiplap-last-line-fit:auto;text-justify:none", false}} {
		doc, _ := render(t, strings.Replace(src, "justify}", "justify;"+c.style+"}", 1), nil)
		var lines []*layout.Box
		for _, p := range doc.lpages() {
			p.Box.Descendants(func(b *layout.Box) {
				if b.Kind == layout.KLine {
					lines = append(lines, b)
				}
			})
		}
		spacing := 0.0
		lines[len(lines)-1].Descendants(func(b *layout.Box) {
			if b.Kind == layout.KText {
				spacing = math.Max(spacing, b.JustifySpacing)
			}
		})
		if (spacing > 0) != c.fit {
			t.Errorf("%q: last line spacing %v", c.style, spacing)
		}
	}
}

func TestPrettyLinesFit(t *testing.T) {
	// No line of a pretty paragraph runs out of the box, the last one
	// included: lines are measured with room for shrinking spaces, which
	// a last line does not do.
	texts := []string{
		"Der Jahresabschlussbericht der Gesellschaft zeigt, dass die Auflage im vergangenen Geschäftsjahr erheblich gestiegen ist und die Kaufleute die Berechnungen sorgfältig geprüft haben.",
		"Typography is the art and technique of arranging type to make written language legible, readable and appealing when displayed, with care for every line.",
	}
	for _, text := range texts {
		for _, align := range []string{"justify", "left"} {
			for w := 40; w <= 160; w += 2 {
				src := `<style>p{font:11pt "DejaVu Serif";margin:0;hyphens:auto;width:` + strconv.Itoa(w) + `mm;text-align:` + align + `;text-wrap-style:pretty}</style><p lang=de>` + text + `</p>`
				doc, _ := render(t, src, nil)
				avail := float64(w) * 96 / 25.4
				for _, p := range doc.lpages() {
					p.Box.Descendants(func(l *layout.Box) {
						if l.Kind != layout.KLine {
							return
						}
						right := l.X
						l.Descendants(func(b *layout.Box) {
							if b.Kind == layout.KText {
								right = math.Max(right, b.X+b.W)
							}
						})
						if right-l.X > avail+0.05 {
							t.Errorf("%s %dmm: line of %.2f in %.2f", align, w, right-l.X, avail)
						}
					})
				}
			}
		}
	}
}
