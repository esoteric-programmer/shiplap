package weasyprint

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/esoteric-programmer/weasyprint-go/internal/layout"
)

var errNotFound = errors.New("not found")

func collectText(b *layout.Box, out *strings.Builder) {
	if b.Kind == layout.KText {
		out.WriteString(b.Text)
	}
	for _, ch := range b.Children {
		collectText(ch, out)
	}
}

func renderString(t *testing.T, src string) *Document {
	t.Helper()
	doc, err := HTMLFromString(src, "").Render(&Options{Uncompressed: true})
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestDocumentNavigation(t *testing.T) {
	doc := renderString(t, `<style>@page{size:200px 200px;margin:0;bleed:5px}body{margin:0}
		h1,h2{font-size:10px;margin:0;height:20px}</style>
		<h1 id=a>One</h1><h2>Two</h2><a href="#a" style="display:block;height:10px">x</a>
		<a href="https://example.com/" style="display:block;height:10px">y</a>
		<h1 style="break-before:page">Three</h1>`)
	if len(doc.Pages) != 2 {
		t.Fatalf("%d pages", len(doc.Pages))
	}
	p := doc.Pages[0]
	if p.Bleed != [4]float64{5, 5, 5, 5} {
		t.Errorf("bleed %v", p.Bleed)
	}
	if a, ok := p.Anchors["a"]; !ok || a.Y != 0 {
		t.Errorf("anchors %v", p.Anchors)
	}
	if len(p.Links) != 2 || p.Links[0].Type != "internal" || p.Links[0].Target != "a" ||
		p.Links[1].Type != "external" || p.Links[1].Y != 50 || p.Links[1].Height != 10 {
		t.Errorf("links %+v", p.Links)
	}
	tree := doc.BookmarkTree()
	if len(tree) != 2 || tree[0].Label != "One" || len(tree[0].Children) != 1 ||
		tree[0].Children[0].Label != "Two" || tree[1].Label != "Three" || tree[1].Page != 1 {
		t.Errorf("bookmark tree %+v", tree)
	}
	if _, missing := doc.ResolveLinks(); len(missing) != 0 {
		t.Errorf("missing %v", missing)
	}
}

func TestDocumentCopy(t *testing.T) {
	a := renderString(t, `<style>@page{size:100px 100px}</style><p>a1</p><p style="break-before:page">a2</p>`)
	b := renderString(t, `<style>@page{size:200px 300px}</style><title>B</title><p>b1</p>`)
	all := a.Copy(nil)
	all.Pages = append(all.Pages, b.Pages...)
	all.Metadata.Title = "Combined"
	out, err := all.PDF()
	if err != nil {
		t.Fatal(err)
	}
	if n := len(all.Pages); n != 3 {
		t.Errorf("%d pages", n)
	}
	if !bytes.Contains(out, []byte("Combined")) {
		t.Error("title not written")
	}
	// Page selection.
	sel := a.Copy(a.Pages[1:])
	out, err = sel.PDF()
	if err != nil {
		t.Fatal(err)
	}
	if n := bytes.Count(out, []byte("/MediaBox")); n != 1 {
		t.Errorf("%d pages, want 1", n)
	}
	if len(a.Pages) != 2 {
		t.Error("copy changed the original document")
	}
	if _, err := (&Document{Pages: []*Page{{Width: 10, Height: 10}}}).PDF(); err == nil {
		t.Error("pages without layout accepted")
	}
}

func TestFinisher(t *testing.T) {
	doc, err := HTMLFromString(`<p>x</p>`, "").Render(&Options{Uncompressed: true})
	if err != nil {
		t.Fatal(err)
	}
	var pages int
	var b bytes.Buffer
	err = doc.WritePDFWithOptions(&b, PDFOptions{Finisher: func(d *Document, f *PDFFile) {
		pages = len(f.Pages())
		f.Info()["Custom"] = PDFString("finished")
		f.Catalog()["PageLayout"] = PDFName("SinglePage")
	}})
	if err != nil {
		t.Fatal(err)
	}
	if pages != 1 {
		t.Errorf("%d pages", pages)
	}
	if !bytes.Contains(b.Bytes(), []byte("/PageLayout /SinglePage")) || !bytes.Contains(b.Bytes(), []byte("(finished)")) {
		t.Error("finisher changes not written")
	}
}

func TestResourceFetcherEncoding(t *testing.T) {
	fetcher := func(url string) (*Resource, error) {
		switch {
		case strings.HasSuffix(url, "doc.html"):
			// "é" in Latin-1, declared by the fetcher only.
			return &Resource{Data: []byte("<link rel=stylesheet href=s.css><p>caf\xe9</p>"), MIMEType: "text/html", Encoding: "iso-8859-1"}, nil
		case strings.HasSuffix(url, "s.css"):
			return &Resource{Data: []byte("p::after{content:'\xe9'}"), MIMEType: "text/css", Encoding: "iso-8859-1"}, nil
		}
		return nil, errNotFound
	}
	h, err := HTMLFromURLWithFetcher("http://example.com/doc.html", fetcher)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := h.Render(nil)
	if err != nil {
		t.Fatal(err)
	}
	var text strings.Builder
	for _, p := range doc.lpages() {
		collectText(p.Box, &text)
	}
	if !strings.Contains(text.String(), "café") || !strings.Contains(text.String(), "é") || strings.Contains(text.String(), "�") {
		t.Errorf("text %q", text.String())
	}
}
