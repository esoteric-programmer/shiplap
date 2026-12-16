package css

import (
	"testing"

	"github.com/esoteric-programmer/weasyprint-go/internal/html"
)

func FuzzStylesheet(f *testing.F) {
	for _, s := range []string{
		`@import url(x.css) screen; @charset "utf-8"; a:not(.b) > c ~ d + e[f^="g" i]::before { content: "x" counter(c, roman) attr(y); color: rgb(1 2 3 / 50%) }`,
		`@media (min-width: 10em) and (not (color)) { @supports (display: grid) or selector(:has(a)) { p { margin: calc(1px + 2em * var(--x, 3)) !important } } }`,
		`@page :first { size: A4 landscape; @top-left { content: string(t) } } @font-face { font-family: X; src: url(a.woff2) format("woff2"), local(Y); unicode-range: U+0-7F }`,
		`@counter-style c { system: cyclic; symbols: a b; suffix: ") " } @layer a, b; @layer a { :root { --x: { a: b } } } @container (width > 1px) { p { inset: 1px auto } }`,
		`p { grid-template: [a] "x y" 1fr [b] / repeat(auto-fill, minmax(10px, 1fr)); background: url(a) no-repeat 10% / cover, linear-gradient(to right, red 10%, 30%, blue); font: italic 700 1em/2 "A", serif; transform: matrix(1,0,0,1,2,3) rotate(1turn); }`,
		`/* unterminated` + "\x00\\\n" + `"str`,
	} {
		f.Add(s)
	}
	doc := html.Parse(`<html><body><p class=b id=c lang=en>x<a href=y>y</a></p></body></html>`)
	f.Fuzz(func(t *testing.T, src string) {
		if len(src) > 1<<14 {
			return
		}
		env := &Env{MediaType: "print", Warn: func(string) {}, Viewport: [2]float64{800, 600}}
		sheet := ParseStylesheet(src, "http://fuzz.invalid/", OriginAuthor, env)
		r := NewResolver(doc, []*Stylesheet{sheet}, "http://fuzz.invalid/")
		r.ResolveAll()
		r.PageStyle(PageType{})
		ParseInlineDeclarations(src)
		ParseInlineDeclarations(src)
		ParseColor(src)
	})
}
