package weasyprint

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

// End-to-end fuzz tests: documents, images, SVG images and fonts are
// rendered and written as PDF files, which must never panic or hang.
//
//	go test -run '^$' -fuzz FuzzRenderHTML -fuzztime 5m .

const fuzzBase = "http://fuzz.invalid/"

// fuzzRender renders src with the given resources, only reachable through
// fuzzBase URLs, and writes the PDF file.
func fuzzRender(t *testing.T, src string, resources map[string]*Resource) {
	t.Helper()
	repanic = true
	t.Cleanup(func() { repanic = false })
	h := HTMLFromString(src, fuzzBase)
	h.ResourceFetcher = func(url string) (*Resource, error) {
		if r, ok := resources[url]; ok {
			return r, nil
		}
		return nil, errNotFound
	}
	doc, err := h.Render(&Options{Warn: func(string) {}})
	if err != nil {
		return
	}
	_ = doc.WritePDF(io.Discard)
}

// addFiles adds the files matching pattern to the seed corpus.
func addFiles(f *testing.F, pattern string, maxSize int64) {
	files, _ := filepath.Glob(pattern)
	for _, name := range files {
		if st, err := os.Stat(name); err != nil || st.Size() > maxSize {
			continue
		}
		if data, err := os.ReadFile(name); err == nil {
			f.Add(data)
		}
	}
}

func FuzzRenderHTML(f *testing.F) {
	for _, s := range []string{
		`<p>Hello <b>world</b></p>`,
		`<style>@page{size:A6;margin:1cm;@top-center{content:counter(page)}}h1{break-before:page;string-set:t content()}</style><h1>A</h1><p>x</p><h1>B</h1>`,
		`<table><thead><tr><th colspan=2>h<tbody><tr><td rowspan=3>a<td>b<tr><td>c</table>`,
		`<div style="display:flex;flex-wrap:wrap;gap:1em"><span style="flex:1 0 5em">a</span><span>b</span></div>`,
		`<div style="display:grid;grid-template:'a b' auto / 1fr 2fr"><i style="grid-area:b">x</i></div>`,
		`<div style="columns:2;column-rule:1px solid"><p>a</p><h2 style="column-span:all">b</h2><p>c</p></div>`,
		`<p style="float:left;width:30%">f</p><p style="position:absolute;top:1em;z-index:-1">abs</p><p style="clear:both">t</p>`,
		`<ol><li>one<li style="list-style:inside square">two</ol><p style="font:italic small-caps bold 2em/1.2 serif;text-align:justify;hyphens:auto" lang=en>hyphenation justification</p>`,
		`<p>footnote<span style="float:footnote">note</span> and <span style="position:note(note)">side</span></p>`,
		`<p dir=rtl>مرحبا بالعالم <span>שלום</span> 123</p><p>नमस्ते ສະບາຍດີ ภาษาไทย 한국어 日本語</p>`,
		`<svg width=100 height=50><rect width=50 height=50 fill=url(#g)/><defs><linearGradient id=g><stop offset=0 stop-color=red/></linearGradient></defs><text x=5 y=20>t</text></svg>`,
		`<form><input type=checkbox checked><select><option>a</select><textarea>t</textarea></form>`,
		`<p style="background:linear-gradient(45deg,red,blue);border:3px dashed;border-radius:5px;box-shadow:1px 1px 2px;transform:rotate(10deg);opacity:.5">x</p>`,
		`<a href="#x">link</a><h1 id=x style="bookmark-label:'B'">t</h1><p style="content:url(data:image/svg+xml,%3Csvg/%3E)">c</p>`,
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		if len(src) > 1<<14 {
			return
		}
		fuzzRender(t, src, nil)
	})
}

func FuzzRenderImage(f *testing.F) {
	addFiles(f, "internal/images/testdata/*", 16<<10)
	f.Fuzz(func(t *testing.T, data []byte) {
		fuzzRender(t, `<img src=i style="width:40px"><div style="width:30px;height:30px;background:url(i) 0 0/10px repeat"></div><img src=i style="image-orientation:none;image-rendering:pixelated">`,
			map[string]*Resource{fuzzBase + "i": {Data: data}})
	})
}

func FuzzRenderSVG(f *testing.F) {
	for _, s := range []string{
		`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"><circle cx="10" cy="10" r="5" fill="red" stroke="blue"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><defs><pattern id="p" width="2" height="2" patternUnits="userSpaceOnUse"><rect width="1" height="1"/></pattern><clipPath id="c"><circle r="4" cx="5" cy="5"/></clipPath><mask id="m"><rect width="10" height="10" fill="white"/></mask><radialGradient id="r"><stop offset="0" stop-color="red"/><stop offset="1" stop-color="blue"/></radialGradient></defs><rect width="10" height="10" fill="url(#p)" clip-path="url(#c)" mask="url(#m)"/><path d="M0 0L5 5Q7 2 9 9A2 2 0 0 1 1 9Z" fill="url(#r)" transform="rotate(5) scale(.9)"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="30" height="10"><style>text{font:5px serif}</style><text x="1" y="6">a<tspan dx="1" dy="1">b</tspan><textPath xlink:href="#l">c</textPath></text><path id="l" d="M0 8H30"/><use xlink:href="#l" x="1"/><image href="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg'/%3E" width="5" height="5"/><marker id="mk"><circle r="1"/></marker><polyline points="0 0 5 5 9 1" marker-mid="url(#mk)" stroke-dasharray="1 2"/></svg>`,
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		fuzzRender(t, `<img src=i.svg><div style="width:20px;height:20px;background:url(i.svg)"></div>`,
			map[string]*Resource{fuzzBase + "i.svg": {Data: data, MIMEType: "image/svg+xml"}})
	})
}

func FuzzRenderFont(f *testing.F) {
	addFiles(f, "internal/fonts/testdata/*", 64<<10)
	f.Fuzz(func(t *testing.T, data []byte) {
		fuzzRender(t, `<style>@font-face{font-family:F;src:url(f)}
			p{font-family:F;font-feature-settings:"liga","kern","smcp";font-variation-settings:"wght" 600}</style>
			<p>Hello AVA fi ﬁ 123 ½ <i>it</i> <b>bold</b> <span style="font-variant:small-caps">Caps</span>
			مرحبا नमस्ते ສະບາຍດີ 한국어 😀</p>`,
			map[string]*Resource{fuzzBase + "f": {Data: data}})
	})
}
