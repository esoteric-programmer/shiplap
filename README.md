# Shiplap

**S**tyled **H**TML **I**nto **P**DF, **L**ayout **A**nd **P**agination: a
visual rendering engine for HTML and CSS that turns web documents into
print-quality PDF files, written in pure Go.

Shiplap started as a reimplementation of
[WeasyPrint](https://weasyprint.org/) and stays compatible with it: the
same command line options and library model, the same default style
sheet, WeasyPrint's test suite and documents as references. It does not
reproduce WeasyPrint's bugs (they are listed below), supports more of CSS,
and sets text with some of TeX's typography: paragraphs broken as a
whole, weighted hyphenation, font expansion, ligatures kept off
morpheme boundaries. Shiplap is not affiliated with the WeasyPrint
project.

* **Pure Go, zero dependencies.** Only the standard library is used: HTML
  parsing, the CSS engine, OpenType font parsing and subsetting, text
  layout, image decoding and PDF generation are all implemented here.
  `go build` works anywhere without cgo, Pango, Cairo or Python.
* **Same algorithms as WeasyPrint.** Box generation, margin collapsing,
  line strut / `vertical-align` handling, table and page layout follow
  WeasyPrint's implementation, and the default user-agent stylesheet is
  WeasyPrint's own. Output is validated by rendering a corpus of
  documents with both engines and comparing word positions and pixels.
* **TeX-quality typesetting.** Paragraphs broken as a whole like TeX,
  weighted hyphenation, font expansion, ligatures kept off morpheme
  boundaries, and optical margin alignment, see below.
* **Fast.** A 79-page book renders in about 0.3 s.

## Typesetting

Shiplap sets text with some of the typography of TeX and LaTeX's
microtype. Part of it is standard CSS that Shiplap implements in TeX's
way, part of it are `-shiplap-*` extensions. For the best results:

```html
<html lang="de">  <!-- or "en": hyphenation and ligatures follow the language -->
```

```css
p {
  text-align: justify;
  hyphens: auto;
  text-wrap-style: pretty;           /* break paragraphs as a whole */
  -shiplap-margin-protrusion: auto;  /* optical margin alignment */
  -shiplap-last-line-fit: auto;      /* last line spaced like the others */
}
```

| Feature | Like | Enabled |
| --- | --- | --- |
| Paragraphs broken as a whole (Knuth and Plass), avoiding loose lines, stacked hyphens, short last lines | TeX's line breaking | `text-wrap-style: pretty` |
| No widows, orphans or hyphens at page ends: paragraphs set a line shorter or longer instead of leaving a gap | `\looseness`, `\brokenpenalty` | `text-wrap-style: pretty` |
| Hyphens preferred at the joints of German compounds ("Mineral-wasser") | autotype's weighted hyphenation | `text-wrap-style: pretty`, `lang="de"` |
| Glyphs expanded or compressed by up to 2% in justified lines, for even word spacing | pdfTeX font expansion (microtype) | by default in justified text; off with `text-justify: inter-word` or `--no-font-expansion` |
| Italic correction before upright text: "(*leaf*)" | LaTeX's automatic `\/` | by default in justified text, with font expansion |
| No ligatures across morpheme boundaries: "Auflage", "Kaufleute", "shelfful" | selnolig, autotype | by default with `lang="de"` or `lang="en"` |
| Hyphens, punctuation and quotes protruding into the margins | pdfTeX character protrusion (microtype) | `-shiplap-margin-protrusion: auto` |
| Last line of justified paragraphs spaced like the line before | e-TeX's `\lastlinefit` | `-shiplap-last-line-fit: auto` |

The `-shiplap-*` properties are inherited and `none` by default, as they
change what CSS specifies; the other features apply where CSS leaves the
choice to the renderer, and are turned off as listed. How they work:
[docs/typesetting.md](docs/typesetting.md).

## Install

```sh
go install github.com/esoteric-programmer/shiplap/cmd/shiplap@latest
```

## Command line

```sh
shiplap input.html output.pdf
shiplap https://example.com/ page.pdf
shiplap -s extra.css -p report.html report.pdf
shiplap --page-size "A5 landscape" flyer.html flyer.pdf
cat doc.html | shiplap -u ./assets/ - - > doc.pdf
```

The options are WeasyPrint's (`-s` stylesheets, `-m` media type, `-u`
base URL, `-p` presentational hints, `--pdf-variant` for PDF/A, PDF/UA
and PDF/X, `--pdf-tags`, `--pdf-forms`, `-a` attachments…), plus a few of
Shiplap's own: `--page-size`, `--hyphenation` and the
`--hyphenation-*` options for user patterns, `--no-font-expansion`,
`--no-font-synthesis` and `--break-all-last-resort`. All of them:
[docs/cli.md](docs/cli.md) or `shiplap --help`.

## Library

```go
import "github.com/esoteric-programmer/shiplap"

doc, err := shiplap.HTMLFromFile("invoice.html")
if err != nil {
	log.Fatal(err)
}
err = doc.WritePDFFile("invoice.pdf", &shiplap.Options{
	Stylesheets: []*shiplap.CSS{
		shiplap.CSSFromString(`@page { size: Letter; margin: 2cm }`, ""),
	},
})
```

Like WeasyPrint's, the API renders a `Document` whose pages, links,
bookmarks and metadata can be inspected, combined and changed before the
PDF is written, with custom URL fetchers and a finisher for the PDF
objects. Rendering is safe from several goroutines. Details:
[docs/library.md](docs/library.md).

## Features

* **HTML and CSS**: tolerant HTML5 parsing, Selectors 4 (`:has()`,
  `:is()`, nesting), custom properties, `calc()`, `@media`, `@supports`,
  `@layer`, `@font-face`, `@counter-style`; block, inline, float, table,
  flexbox, grid and multi-column layout, positioning, transforms,
  `aspect-ratio`, filters and masks; modern colors (`oklch()`, `color()`,
  CMYK and ICC profiles) and gradients.
* **Paged media**: `@page` with page-margin boxes, named and `:nth()`
  pages, page breaks, `widows`/`orphans`, running headers
  (`string-set`, `element()`), `target-counter()`, leaders, footnotes,
  bleed and crop marks.
* **Text**: OpenType shaping ported from HarfBuzz (Arabic, Indic, Thai,
  Khmer, Hangul and about 70 other scripts), bidirectional text, variable
  fonts, color emoji, synthetic bold and oblique, hyphenation with
  LaTeX's patterns for about 70 languages, text decorations and effects.
* **Images**: PNG, JPEG, GIF, WebP, TIFF, BMP, SVG, JPEG 2000, EPS
  (through a built-in PostScript interpreter, as vector graphics) and
  most other formats Pillow reads.
* **PDF**: subset fonts with text extraction, links, bookmarks,
  attachments, metadata, tagged PDF, form fields, PDF/A, PDF/UA and
  PDF/X.

The complete list: [docs/features.md](docs/features.md).

## Compared with WeasyPrint

Shiplap passes 7307 of 11158 CSS reftests of web-platform-tests,
WeasyPrint 70 passes 6431 (details in
[docs/development.md](docs/development.md#web-platform-tests)), and it is
6 to 11 times faster. It does not reproduce WeasyPrint's bugs, supports
CSS that WeasyPrint ignores (media features, `@supports`, `filter`,
masks, `text-wrap-style`…), hyphenates with LaTeX's patterns instead of
Pyphen's (`--hyphenation pyphen` restores them) and sets justified text
with font expansion. It does not support hyphenation that changes letters
(Hungarian "asz-szony"), AVIF and WMF images. All differences:
[docs/weasyprint.md](docs/weasyprint.md).

## Development

```sh
go test ./...
go vet ./... && golangci-lint run ./...
SHIPLAP_DEBUG=1 shiplap doc.html out.pdf   # dump the laid-out box tree
```

Architecture, fuzzing, WeasyPrint's drawing tests and web-platform-tests:
[docs/development.md](docs/development.md).

## License

BSD 3-Clause, like WeasyPrint, whose user agent stylesheet Shiplap uses.
Hyphenation patterns, ICU dictionaries, HarfBuzz tables and other data
keep their own licenses: [docs/third-party.md](docs/third-party.md).
