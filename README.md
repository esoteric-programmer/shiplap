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
choice to the renderer, and are turned off as listed (see
[Differences from WeasyPrint and limitations](#differences-from-weasyprint-and-limitations)
for the details).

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

Options (the same as WeasyPrint's CLI, plus `--page-size`, `--no-font-synthesis`, `--break-all-last-resort`,
`--no-font-expansion` and `--hyphenation`):

| Option | Meaning |
| --- | --- |
| `-s`, `--stylesheet FILE` | Apply a user stylesheet (repeatable) |
| `-m`, `--media-type TYPE` | Media type for `@media` (default `print`) |
| `-u`, `--base-url URL` | Base for relative URLs |
| `-e`, `--encoding ENC` | Input character encoding |
| `-p`, `--presentational-hints` | Follow HTML presentational hints (`align`, `bgcolor`, `width`…) |
| `--break-all-last-resort` | With `word-break: break-all`, break words only when no space or hyphenation point fits in a line, like WeasyPrint (browsers and CSS Text 3 fill lines greedily); not in WeasyPrint |
| `--no-font-expansion` | Justify lines with their spaces only, without expanding or compressing glyphs, like browsers and WeasyPrint (as `text-justify: inter-word` does); not in WeasyPrint |
| `--no-font-synthesis` | Do not synthesize bold and oblique for fonts lacking them, whatever `font-synthesis` says, like WeasyPrint since version 53 (small caps are still emulated); not in WeasyPrint |
| `--page-size SIZE` | Page size of all pages, overriding the document's CSS: a CSS `size` value such as `A4`, `A5 landscape`, `letter`, `210mm 297mm` (not in WeasyPrint, where `-s` with `@page { size: … }` does the same) |
| `--hyphenation-patterns LANG=FILE` | Hyphenation patterns added to the built-in ones of a language (user patterns win for the same letters): a TeX file with `\patterns{…}` (and `\hyphenation{…}`), a Hunspell `.dic` file or a pattern list (may be repeated: later files win) |
| `--hyphenation-exceptions LANG=FILE` | Hyphenation exceptions (`as-so-ciate`; a word without hyphens is never hyphenated) added to the built-in ones of a language; for words in both, the user's points are used (may be repeated: for a word in several files, the last file wins) |
| `--hyphenation-replace LANG` | User patterns replace the built-in patterns and exceptions of the language instead of extending them (may be repeated) |
| `--hyphenation-min LANG=LEFT,RIGHT` | Minimum characters before and after a hyphen for a language (`\lefthyphenmin`, `\righthyphenmin`; may be repeated) |
| `--hyphenation PATTERNS` | Built-in hyphenation patterns: `tex` (default, LaTeX's patterns, see below) or `pyphen` (the Hunspell patterns WeasyPrint uses) |
| `-a`, `--attachment FILE` | Attach a file to the PDF (repeatable) |
| `--attachment-relationship REL` | Relationship of the attachment at the same position (`Source`, `Data`, `Alternative`, `Supplement`, `Unspecified`…), for PDF/A-3 |
| `--pdf-variant VARIANT` | `pdf/a-1b`, `pdf/a-2b`, `pdf/a-3b`, `pdf/a-2u`, `pdf/a-3u`, `pdf/a-4u`, `pdf/a-1a`, `pdf/a-2a`, `pdf/a-3a`, `pdf/a-4e`, `pdf/a-4f`, `pdf/ua-1`, `pdf/ua-2`, `pdf/x-1a`, `pdf/x-3`, `pdf/x-4`, `pdf/x-5g` |
| `--pdf-version VERSION` | PDF version (default 1.7, or the variant's) |
| `--pdf-identifier ID` | PDF file identifier |
| `--pdf-tags` | Tagged PDF, for accessibility |
| `--pdf-forms` | Interactive form fields for inputs, selects, textareas and buttons |
| `--xmp-metadata FILE` | XML added to the XMP metadata (repeatable) |
| `--custom-metadata` | Store other `<meta>` elements in the PDF metadata |
| `--output-intent INTENT` | `srgb`, `device-cmyk` or the name of an `@color-profile` rule |
| `--optimize-images` | Accepted: other images than JPEG are always compressed losslessly, and JPEG images are kept unchanged (WeasyPrint re-encodes them at quality 75) |
| `-j`, `--jpeg-quality Q` | Re-encode JPEG images with this quality (0–95) |
| `-D`, `--dpi DPI` | Maximum resolution of embedded images |
| `--compression-level N` | zlib level of compressed PDF streams, 1 (fastest) to 9 (smallest, WeasyPrint's level); 5 by default |
| `--full-fonts` | Embed whole fonts instead of subsets |
| `--hinting` | Keep hinting in embedded fonts |
| `-c`, `--cache-folder DIR` | Store downloaded resources for later renderings |
| `-t`, `--timeout SECONDS` | Timeout of HTTP requests (default 10) |
| `--allowed-protocols LIST` | Comma-separated URL schemes that may be fetched |
| `--no-http-redirects` | Don't follow HTTP redirects |
| `--fail-on-http-errors` | Abort on any HTTP error |
| `--uncompressed-pdf` | Don't compress PDF streams |
| `-v` / `-d` / `-q` | Verbose warnings / debug messages / quiet |
| `-i`, `--info` / `--version` | Print system information / the version |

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

Other entry points: `HTMLFromString(source, baseURL)`, `HTMLFromBytes`,
`HTMLFromReader`, `HTMLFromURL`, `CSSFromFile`, `CSSFromURL`.
`Options.DefaultPageSize` sets the size of pages whose size the document
doesn't set (A4 otherwise); `shiplap.PageSize("A5 landscape")` converts
a CSS page size for it. `Options.Hyphenation` selects the
built-in hyphenation patterns (`HyphenationTeX`, the default, or
`HyphenationPyphen`); `Options.HyphenationRules` adds user-defined
patterns and exceptions per language, from files or from memory, to the
built-in ones. The rules are layers applied in order, so that a program
can combine, for instance, its own built-in list, the user's global
configuration and a document's configuration: for each language (rules
for "de" also apply to "de-CH"), a later layer wins for the same
exception word, the same pattern letters and the limits, and keeps the
entries of the earlier layers it doesn't redefine; `Replace` drops the
built-in patterns and the earlier layers.
For debugging, `shiplap.HyphenateWord(word, lang, opts)` returns how
`hyphens: auto` hyphenates a word with these options: the positions
(character offsets), the hyphenated word ("Sil-ben-tren-nung"), the
patterns used, the limits of `hyphenate-limit-chars: auto` and whether
the word is an exception.
`HTML.Render(opts)` returns a `*Document`, which can then be written with
`Document.WritePDF(w)` (or `WritePDFWithOptions` with other PDF options).
Like WeasyPrint's `Document`, it gives access to the rendered pages and
the metadata before writing:

- `Document.Pages` are the pages that are written. Each `Page` has its
  size, its bleed, its anchors, its links (internal, external or
  attachment, with their areas) and its bookmarks. The slice can be cut,
  reordered or extended, and `Document.Copy(pages)` makes a document of
  selected pages, which may come from several rendered documents, with
  the metadata and options of the copied document:

  ```go
  all := docs[0].Copy(nil)
  for _, d := range docs[1:] {
  	all.Pages = append(all.Pages, d.Pages...)
  }
  all.Metadata.Title = "Collected reports"
  err = all.WritePDF(w)
  ```

- `Document.Metadata` (title, authors, keywords, dates, attachments…) can
  be changed before writing.
- `Document.BookmarkTree()` nests the bookmarks of the pages by level,
  and `Document.ResolveLinks()` returns the links of each page and the
  internal links whose anchor is missing.
- `PDFOptions.Finisher` is called with the document and the PDF file
  before it is written, to change its catalog, its document information
  or its other objects (`PDFDict`, `PDFName`, `PDFString`, `PDFStream`…),
  like WeasyPrint's `finisher` argument:

  ```go
  opts.Finisher = func(d *shiplap.Document, f *shiplap.PDFFile) {
  	f.Catalog()["PageLayout"] = shiplap.PDFName("TwoColumnRight")
  }
  ```

The PDF options of the command line are in `Options.PDFOptions`
(embedded, so `opts.Variant = "pdf/a-3b"`, `opts.Tags = true`,
`opts.Attachments = []shiplap.Attachment{{URL: "data.xml",
Relationship: "Data"}}`…), plus `Zoom`. A custom `URLFetcher` can be set
on `HTML` to control how stylesheets, images and fonts are loaded;
`shiplap.NewURLFetcher(shiplap.FetcherOptions{...})` returns the
default fetcher with a timeout, allowed protocols, redirects, HTTP error
handling and a cache folder. A `ResourceFetcher` (`HTML.ResourceFetcher`,
`HTMLFromURLWithFetcher`, `CSSFromURLWithFetcher`,
`NewResourceFetcher`) returns a `Resource` with the character encoding of
the data and its file name too, like the `encoding` and `filename` keys of
WeasyPrint's URL fetchers: the encoding decodes HTML and stylesheets, the
file name names attachments (the default fetcher takes it from the
`Content-Disposition` header).

## Paper size

The page size comes from CSS, as in WeasyPrint: `@page { size: A4 }`
(the default), `@page { size: letter landscape }`, `@page { size: 210mm
297mm }`, or different sizes for `:first`, `:left`/`:right` and named
pages. The named sizes are WeasyPrint's: A0–A10, B0–B10, C0–C10,
JIS-B0–JIS-B10, letter, legal and ledger, each optionally `portrait` or
`landscape`. Without touching the document, use `--page-size` (or a
stylesheet with `-s`), or `Options.DefaultPageSize` in the library.
Stylesheets given with `-s` (`Options.Stylesheets`) are user stylesheets,
like in WeasyPrint: the document's own rules win over them, except for
their `!important` declarations (`--page-size` is one).

## Performance

Measured on 39 test documents (1 to 79 pages, text, tables, columns,
flex, footnotes, SVG, many scripts and fonts) against WeasyPrint 70.0 on
the same machine:

| | WeasyPrint | Shiplap | Speed-up (median) |
| --- | --- | --- | --- |
| CLI, one process per document | 47.3 s | 4.5 s | 11× |
| Library, warm process | 12.4 s | 1.7 s | 6× |
| 79-page book (CLI) | 2.9 s | 0.44 s | 6.5× |
| Peak memory, 79-page book | 87 MB | 74 MB | |

The system font scan, the fontconfig configuration and parsed fonts are
cached per process (and refreshed when font directories change), so
rendering many documents from one program only pays for them once.
Rendering is safe from several goroutines.

Work that can run in parallel uses all CPUs (`GOMAXPROCS`): images
are decoded in parallel before layout, and images and PDF streams are
compressed in parallel when the PDF is written. Fetching stays serial,
so a `URLFetcher` is never called concurrently by one render, and the
output is the same bytes whatever the number of CPUs. Streams are
compressed at zlib level 5 rather than WeasyPrint's level 9: photos
compress to the same size about twice as fast, text streams are about
9% larger. Choose another level with `--compression-level` or
`PDFOptions.CompressionLevel`.

Paragraphs with `text-wrap-style: pretty` keep the widths of measured
lines and the ratings of break points while the paragraph is broken
into lines, and the width of the hyphenation character is measured once
per text item. On the benchmarks below (2 CPUs) this release went from:

| Benchmark | Before | After |
| --- | --- | --- |
| 24 photos, 800×600 PNG | 2.05 s | 1.10 s |
| 24 charts, 1600×1000 PNG | 2.89 s | 0.78 s |
| 60 justified German paragraphs, `hyphens: auto`, `pretty` | 4.04 s | 0.23 s |
| the same paragraphs, `auto` | 0.32 s | 0.15 s |

## Supported features

**HTML**: tolerant HTML5-style parsing (implied tags, tables, entities,
encodings), `<base>`, `<style>` and `<link rel=stylesheet>` with media
queries, `<img>`, `<object>`, `<embed>`, inline `<svg>`, metadata from
`<title>`/`<meta>` (title, author, description, keywords, generator,
dates, language), presentational hints (opt-in).

**CSS syntax and cascade**: full CSS Syntax 3 tokenizer, selectors level 4
(combinators, attribute selectors with `i`/`s`, structural pseudo-classes,
`:nth-child(An+B of S)`, `:not()`, `:is()`, `:where()`, `:has()`,
`:lang()`), `::before`, `::after`, `::marker`, `::first-letter` (inline or
floated), `::first-line`, `!important`, origins and
specificity, custom properties and `var()`, `calc()`/`min()`/`max()`/
`clamp()` (also mixing lengths and percentages), CSS nesting (`&`),
`@media`, `@import` (with `layer()`), `@supports`, `@layer` (ordered like
WeasyPrint), `@font-face`, `@counter-style`, `@page`. As in WeasyPrint,
`@container` and `@scope` rules are ignored.

**Values**: all absolute and font-relative units (`ex`, `ch`, `ic`, `lh`
and their root variants measured on the fonts like WeasyPrint), viewport
units (relative to the page area of the first page; `pvw`, `pvh`... to its
page box), colors
(named, hex, `rgb()`, `hsl()`, `hwb()`, `lab()`, `lch()`, `oklab()`,
`oklch()`, `color()` with predefined color spaces or `@color-profile`,
`device-cmyk()`, `light-dark()` with `color-scheme`, `currentColor`,
system colors; Lab, CMYK and ICC colors are written in their own PDF
color spaces),
linear/radial/repeating gradients (with color hints and transparency),
`attr()`, counters and
`counter()`/`counters()` with all predefined counter styles.

**Layout**
* Block layout with margin collapsing, `margin-break`, `box-sizing`,
  min/max sizes, `overflow` clipping, `clip`, `text-overflow: ellipsis`,
  `line-clamp` (`max-lines`, `continue: discard`, `block-ellipsis`),
  `box-shadow`, `border-image`, `mask-border`, `box-decoration-break`.
* `mask-image` and the other `mask-*` properties (images and gradients,
  alpha and luminance masks; layers are always added, `mask-composite`
  and references to SVG masks are not supported). Masks are PDF soft
  masks: gradients stay vector graphics.
* `filter` with all filter functions (not `url()`), without rasterizing
  text and vector graphics: the color functions (`brightness()`,
  `contrast()`, `grayscale()`, `hue-rotate()`, `invert()`, `saturate()`,
  `sepia()`) change the colors written to the PDF file and the pixels of
  images, and `drop-shadow()` draws the element a second time in the
  color of the shadow. `blur()` and blurred drop shadows only work on
  raster images (`<img>`) without background, border and box shadow;
  elsewhere they are ignored with a warning. Gradients are filtered at
  their color stops, and colors in other color spaces (such as CMYK)
  become RGB.
* Logical properties (`margin-block`, `padding-inline`, `inset-inline`,
  `inline-size`, `border-block-*`, logical radii…), resolved with
  `direction`.
* Inline layout: line breaking (UAX #14 style; the words of Thai, Lao,
  Khmer and Burmese text, written without spaces, are found with ICU's
  dictionaries and break engines, like in browsers), bidirectional text
  (UAX #9, `direction`, `dir`), cursive joining (Arabic, Syriac,
  Mongolian, N'Ko, Adlam…; lam-alef presentation forms for fonts without
  OpenType tables), `white-space`,
  `text-align` including `justify`, `text-indent`, `letter-spacing`,
  `word-spacing`, `text-transform` (full Unicode case mappings, "ß" →
  "SS", and WeasyPrint's Greek, Turkish, Azerbaijani, Lithuanian and
  Dutch tailorings; in German, "ß" → "ẞ" when the font has the capital
  sharp s, also for emulated small caps), soft hyphens, automatic
  hyphenation
  (`hyphens: auto` with the `lang` attribute, `hyphenate-character`,
  `hyphenate-limit-chars`, `hyphenate-limit-zone`; LaTeX's patterns for
  about 70 languages are built in, see below), `overflow-wrap`,
  `word-break`, `tab-size`, all `vertical-align` values, inline blocks.
* Text decoration and effects: `text-decoration` (`underline`,
  `overline`, `line-through`; `solid`, `double`, `dotted`, `dashed`,
  `wavy`; color, `text-decoration-thickness`, `text-underline-offset`),
  kept at the position of the decorating box across descendants;
  `text-underline-position` (`auto`, `from-font`, `under`),
  `text-decoration-skip-ink` (underlines and overlines leave gaps around
  the glyphs crossing them, by default like browsers), emphasis marks
  (`text-emphasis`, `-style` with the filled and open dots, circles,
  double circles, triangles, sesames or a string, `-color`, `-position`
  over or under; the marks do not enlarge lines), `text-shadow`, outlined
  text (`-webkit-text-stroke`, `-webkit-text-fill-color`), and
  `font-style: oblique <angle>` (the `slnt` axis of variable fonts, or a
  synthetic slant).
* OpenType shaping with GSUB, GPOS and GDEF, ported from HarfBuzz 8.3
  (the version WeasyPrint uses through Pango): the shapers for Arabic and
  the other joining scripts, the Indic scripts (Devanagari, Bengali,
  Gurmukhi, Gujarati, Oriya, Tamil, Telugu, Kannada, Malayalam), Khmer,
  Myanmar, Thai and Lao (including the PUA fallback for fonts without
  Thai tables), Hangul (Old Hangul jamo with `ljmo`, `vjmo`, `tjmo`)
  and the Universal Shaping Engine (Sinhala, Tibetan, Javanese, Balinese
  and about 70 other scripts), with their syllable analysis, reordering,
  dotted circles for broken clusters and per-syllable features; mirrored
  characters (or `rtlm`) in right-to-left text; the default features
  (`ccmp`, `locl`, `rlig`, `liga`, `clig`, `calt`, `rclt`, `kern`,
  `mark`, `mkmk`, `curs`, `dist`, automatic fractions…)
  for the script and language, `font-feature-settings`,
  `font-variant-ligatures`/`-position`/`-caps`/`-numeric`/`-alternates`/
  `-east-asian`, `font-kerning`, `font-language-override`, and the
  `font-variant` and `font-feature-settings` descriptors of `@font-face`.
  Superscripts and subscripts of `font-variant-position` are emulated
  like Firefox for fonts without `sups` or `subs` (0.82 times the size up
  to 20px, 2/3 from 45px, raised by 0.34 em or lowered by 0.2 em), unless
  `font-synthesis-position: none`.
  Code ligatures (Fira Code, JetBrains Mono…) work through `calt`. Small
  caps without `smcp` are emulated like Pango does.
* Variable fonts (TrueType and CFF2): `font-weight`, `font-stretch`,
  italic and the optical size (`font-optical-sizing`) set the `wght`,
  `wdth`, `ital`/`slnt` and `opsz` axes, then `font-variation-settings`;
  avar, gvar, CFF2 blends, HVAR, MVAR, feature variations and GDEF/GPOS
  variation deltas are applied, and a static instance is embedded
  (TrueType outlines identical to fontTools' instancer on the tested
  fonts; CFF2 fonts become CID-keyed CFF fonts without hints). Unlike
  WeasyPrint, weights between named instances (`font-weight: 650`) are
  drawn at that weight, and italic uses the `slnt` axis when there is no
  `ital` axis.
* Combining marks in decomposed text (accents stored as separate
  characters, as in macOS file names): characters are composed when the
  font has the precomposed glyph and decomposed when it hasn't, marks are
  attached with GPOS mark-to-base/mark-to-mark positioning or, for fonts
  without GPOS, placed around the base with its glyph extents. A base and
  its marks form one cluster for line breaking, hyphenation, spacing and
  text extraction.
* Floats and `clear`; relative, absolute and fixed positioning
  (fixed boxes repeat on every page); `z-index` stacking.
* Lists with inside and outside markers.
* Tables: automatic and fixed layout, `colspan`/`rowspan`, separated and
  collapsed borders, captions, `border-spacing`, repeated
  `thead`/`tfoot` on every page.
* Flexbox (direction, wrap, grow/shrink/basis, alignment, gaps, order).
  The margins of flex items never collapse. Items with an auto
  `min-width` (`min-height` in column containers) are not smaller than
  their automatic minimum size: the smaller of their specified size and
  the min-content size of their content (0 for scroll containers), so
  `width: 5cm; flex: 0 0 0` gives the width of the longest word, up to
  5cm. Items of a column container
  with an auto width are as wide as their content unless they are
  stretched. A column container taller than the page is paginated as a
  block when its height is auto; with a definite height, it keeps its
  flex layout (alignment, absolutely positioned children) and is cut
  into pages between items, an item that does not fit moving to the next
  page with the content after it.
* Grid (template rows/columns with `fr`, `minmax()`, `repeat()`,
  `auto-fill`, named areas, line placement and spans, auto-placement,
  gaps, alignment, `place-self`; `subgrid` is accepted and laid out as
  `none`, like WeasyPrint).
* Multi-column layout with balancing, column rules and
  `column-span: all`.
* `transform` (2D) and `opacity`.
* `aspect-ratio` (not supported by WeasyPrint): the auto width or height
  of blocks, floats, inline blocks, absolutely positioned boxes, flex and
  grid items and containers is given by the other size, transferring
  the min and max sizes; with `min-width`/`min-height: auto`, the size is
  not smaller than the content (unless the box clips it). It also
  overrides the natural ratio of images.

**Paged media**: `@page` with `size` (named sizes, orientation),
margins, `:first`/`:left`/`:right`/`:blank`/`:nth()` and named pages
(`page` property), the 16 page-margin boxes, `counter(page)` and
`counter(pages)`, `break-before/after/inside` (incl. `left`/`right`/
`recto`/`verso` with blank pages), `orphans`/`widows`, `string-set` and
`string()`, running elements (`position: running()` / `element()`),
`leader()`, `target-counter()`, `target-counters()`, `target-text()`,
footnotes (`float: footnote`, `::footnote-call`, `::footnote-marker`,
the `footnote` counter, the `@footnote` area, `footnote-display`,
`footnote-policy`), notes like WeasyPrint's (`position: note(name)`,
`::note-call`, `::note-marker`, `::note-callback` and the `note` counter,
shown by the `@note-area` of the page of their call with
`content: element(name, all-once)`, in the flow at the top of the page,
floated or absolutely positioned; calls and notes are linked both ways),
`bleed` (PDF `TrimBox` and `BleedBox`) and crop and
cross `marks`.

**PDF output**: embedded and subset fonts (TrueType and CFF, including
CID-keyed CJK fonts) with `ToUnicode` maps for text extraction, JPEG
pass-through, PNG/GIF with alpha, internal and external links,
named destinations, bookmarks (`bookmark-level`, `bookmark-label`,
`bookmark-state`), document information dictionary and XMP metadata,
PDF/A, PDF/UA and PDF/X variants (see below), tagged PDF, form fields, attachments
(`<link rel=attachment>`, `<a rel=attachment>`, `--attachment`), output
intents (`srgb` or `@color-profile`), compressed object streams.

PDF/X files are only valid with an output intent, the ICC profile of the
printing condition, given by a rule such as `@color-profile device-cmyk {
src: url(profile.icc) }`. RGB colors and images are not converted to
CMYK: use `device-cmyk()` colors and CMYK images. A missing output
intent, RGB content that doesn't match it, and transparency in PDF/X-1a
and PDF/X-3 files are reported as errors by the command line (and passed
to `Options.Warn`); the file is written anyway.

**Images**: PNG, JPEG, GIF, BMP (including RLE and bit fields), TIFF
(uncompressed, PackBits, LZW, Deflate, JPEG, CCITT Group 3/4 fax; strips
or tiles; 1 to 16 bits; palette, gray, RGB, CMYK, alpha), WebP (lossy,
lossless, alpha, first frame of animations; decoded exactly like
libwebp) and SVG (shapes, paths, text, gradients, patterns, markers,
masks, the `feOffset` and `feBlend` filters (the ones WeasyPrint
supports), `use`/`symbol`, nested `svg`, clip paths, transforms (with
`transform-origin` and CSS transform functions), `<style>` (including
`@font-face` rules), `<image>`, `tspan` with `x`/`y`/`dx`/`dy` lists and
per-chunk `text-anchor`, gradients with `spreadMethod`, `fr` and stop
opacities), with
`object-fit`/`object-position`, `image-resolution` and
`image-orientation` (EXIF orientation of JPEG, PNG and WebP images).
An SVG image with a `viewBox` but no `width` or `height` has an
intrinsic ratio but no intrinsic size: with an auto width and height it
is as wide as a block in normal flow (the containing block's width minus
its margins, borders and padding) and its height follows the ratio; an
absolutely positioned one fills the room between its offsets.
The rarer formats read by Pillow are decoded too: JPEG 2000 (JP2 and
codestreams), ICO, CUR, DIB, ICNS, TGA, PBM/PGM/PPM/PFM, PCX, DCX, SGI,
Sun raster, QOI, XBM, XPM, PSD (composite image), DDS (BC1–BC7,
uncompressed), BLP, FTEX, FLI/FLC (first frame), PhotoCD, MSP, IM, IMT,
FITS, SPIDER, GBR, McIdas, PIXAR, XV thumbnails and IPTC; gzip-compressed
images such as SVGZ files are decompressed. AVIF and WMF will not be
supported.

**EPS images** (and other PostScript files with a `%%BoundingBox`, also
with a DOS EPS header) are run by a built-in PostScript interpreter
(`internal/ps`, LanguageLevel 3) and embedded as vector graphics: paths,
clipping, all color spaces (Indexed, Separation and DeviceN through their
tint transforms, CIE and ICC spaces as device colors), images and stencil
masks (JPEG data is embedded as is), shadings of all types, tiling and
shading patterns, filters (ASCIIHex, ASCII85, RunLength, LZW, Flate, DCT,
CCITTFax, SubFile) and fonts: Type 1 (eexec, flex, hint replacement,
seac), Type 3, Type 42, composite fonts (FMapType 2, 4, 5, 9 with CMaps)
with CIDFontType 0 and 2 descendants. Fonts the program uses without
embedding them (`/Helvetica findfont`) are taken from the system: the
URW base 35 fonts for the standard names, then fontconfig families
(glyph names go through the Adobe Glyph List). Like Pillow, the
intrinsic size is the bounding box at one pixel per point (or the
`%ImageData` size of Photoshop files). The interpreter was tested on the
EPS files of TeX Live and on EPS files made by dvips, matplotlib, cairo
and pdftops (levels 2 and 3) from PDF files, compared with the PDF
files.

**Fonts**: system fonts are discovered in the usual directories of Linux,
macOS and Windows (plus `WEASYPRINT_FONT_PATH`) and matched with the CSS
font matching algorithm. Like Pango, family lists are expanded with the
system's fontconfig rules (aliases, generic families, metric-compatible
substitutes, `<dir>` font directories), and per-character fallback
follows the same order, by script and language; elsewhere a built-in
table is used. Color emoji fonts (CBDT/PNG, like Noto Color Emoji) are
drawn as images. Fonts without the requested bold or italic face are
emboldened and slanted when fontconfig's synthesis flags ask for it, as
Pango does for cairo: the system's `<match target="font">` rules setting
`embolden` and `matrix` (`90-synthetic.conf`: bold for requested weights
from 700 on fonts up to 500, a 0.2 slant for italic and oblique) decide,
or the same rules without fontconfig; like in browsers, weights from 600
already ask for bold; outlines grow by 1/24 em like
FreeType's emboldening, and advances are kept. `font-synthesis` (and its
`-weight`, `-style`, `-small-caps`, `-position` longhands) turns this off,
and the emulation of small caps and superscripts with it;
`--no-font-synthesis` (`Options.NoFontSynthesis`) turns off synthetic
bold and oblique for the whole document, as in WeasyPrint.
`@font-face` supports TTF, OTF, TTC, WOFF and WOFF2 (including
collections) sources and `local()`.

## Differences from WeasyPrint and limitations

Supported by WeasyPrint (through Pango, HarfBuzz and Pillow) but not
here:

* Text: hyphenation that changes letters (Hungarian "asz-szony"; see
  "Hyphenation that changes letters" below).

Not planned (WeasyPrint supports them, but they will not be implemented):

* Images: AVIF (it needs an AV1 decoder) and WMF (Pillow only reads it
  with external programs).
* PDF: the `debug` variant of `--pdf-variant` (link annotations on every
  id).

EPS images differ on purpose: WeasyPrint gets them from Pillow, which
has Ghostscript render them at 72 dpi on an opaque white background (and
fails without Ghostscript); here they are vector graphics on a
transparent background. Limitations of the interpreter: `strokepath` keeps
the path instead of its outline, the masks of masked images (ImageType 3)
are ignored, `restore` restores the graphics state but not the changes
made to dictionaries and strings, the escape mappings of composite fonts
(FMapType 3, 7, 8) are approximated and SubsVector mappings (FMapType 6)
are not supported, and fonts that
are neither embedded nor found on the system are replaced by Helvetica,
Times or Courier (Ghostscript uses Courier).

`--optimize-images` behaves differently on purpose: WeasyPrint re-encodes
JPEG images with Pillow's default quality (75, or `--jpeg-quality`), which
makes them smaller but loses quality despite the option's description.
Here JPEG images are kept unchanged; other images are always compressed
losslessly, with or without the option.

Supported here but ignored by WeasyPrint (documents using them render
differently): media features in `@media` (WeasyPrint only checks media
types), `@supports`, `display: contents`, `text-shadow`, gradients with
two positions per color stop, `fit-content`/`min-content`/`max-content`
widths, `overflow: clip`, `word-break: keep-all`,
`white-space: break-spaces`, line breaks between the
words of Lao, Khmer and Burmese text, cursive joining across inline
boxes (an Arabic, Syriac, N'Ko or Mongolian word with a differently
styled letter; it is broken by margins, borders, padding and bidi
isolates, as CSS Text requires), `place-items`/
`place-content`, grid templates with named areas, the `:required`,
`:optional`, `:read-only`, `:read-write`, `:placeholder-shown`,
`:default` and `:indeterminate` selectors, `filter`, `mask-image`, the
`--page-size`
option, gzip-compressed (SVGZ) images, WOFF2 font collections, the
functions of `font-variant-alternates` (`stylistic()`, `styleset()`,
`character-variant()`, `swash()`, `ornaments()`, `annotation()`) with
`@font-feature-values`, synthetic bold and oblique for fonts lacking them
(WeasyPrint writes the glyphs of the regular face: Pango's synthesis
flags are lost) and `font-synthesis`, `text-underline-position`,
`text-decoration-skip-ink` (WeasyPrint draws underlines through
descenders), `text-emphasis`, `-webkit-text-stroke`,
`-webkit-text-fill-color`, `font-style: oblique <angle>` and emulated
`font-variant-position` superscripts and subscripts. Justified text and
German and English text also look different on purpose: glyphs of
justified lines are expanded or compressed by up to 2%, and ligatures
are not formed across morpheme boundaries (see below).

`text-wrap-style: pretty` (and `text-wrap`, `text-wrap-mode`,
`hyphenate-limit-lines`), ignored by WeasyPrint, breaks paragraphs as a
whole like TeX (Knuth and Plass): the breaks of the rest of the
paragraph are chosen together, by a dynamic program over the break
positions whose work grows linearly with the length of the paragraph.
Each line is rated by the stretching or shrinking of its spaces
(justified lines may shrink them by up to a ninth of an em, ragged lines
have a 2em flexible margin like `\raggedright`), with demerits for
hyphens, consecutive hyphens, changes of tightness, a hyphenated
penultimate line (`\finalhyphendemerits`), a hyphen on the last line of a
page (when the page ends within 8 lines), very short last lines and a
last line holding only the end of a hyphenated word. As in TeX, a first
pass keeps the badness of lines within 200, a second one within 800, and
a last one takes any lines (like `\sloppy`): text never runs out of its
box. The plan assumes that the following lines have the width of the
current one; lines beside floats of another width plan the rest again
(paragraphs planned again more than four times rate a window of three
lines instead). German hyphenation points are weighted like LaTeX's
autotype package (`hyphenation=weighted`): breaks at the joints of
compounds and derived words ("Mineral-wasser-flasche") cost less than
breaks inside their parts (penalties 30, 60 and 90 instead of 50).
`text-wrap-style: balance` gives the lines of short blocks (up to 10
lines, e.g. headings) equal lengths.

Justified lines with `text-justify: auto` (the default) use font
expansion, like pdfTeX with microtype's defaults: the glyphs of a line
are scaled horizontally by up to 2%, sharing the adjustment of the line
with the spaces, so that word spaces vary less. CSS Text 3 lets
justification use "glyph compression" with `text-justify: auto`;
`text-justify: inter-word` only changes the spaces, like browsers and
WeasyPrint, and `--no-font-expansion` (`Options.NoFontExpansion`) does so
for the whole document. Pretty line breaking counts the stretch and shrink of the
glyphs. (12 reftests of justification fail because of it, their
references being drawn with word spacing only.)

When a page ends inside such a paragraph, its lines from the top of the
page are broken again (an automatic `\looseness`): one line shorter so
that the paragraph ends on the page, or one line longer so that enough
lines go to the next page, rather than moving a line to the next page
for `widows` or `orphans` and leaving a gap; and, like TeX's
`\brokenpenalty`, so that the page does not end with a hyphen (with the
same number of lines, or one more or less). Only lines within the
tolerance (800) are taken.

In justified text with font expansion, italic text followed by upright
text gets an italic correction, like LaTeX's automatic `\/` after
`\textit`: the room its last glyph takes beyond its advance (measured on
the outline), so that "(*leaf*)" does not run into the parenthesis; not
before a period or a comma, and only where the line has room.

`-shiplap-last-line-fit: auto` (an extension, inherited, `none` by
default) sets the last line of justified paragraphs with half the
stretching of the line before it (at most the normal stretch of a
space), or justifies it when it is nearly full, like e-TeX's
`\lastlinefit=500`; CSS sets the last line with its normal word spacing.

Typographic ligatures do not span the morpheme boundaries of German and
English words (`lang` attribute), like LaTeX's selnolig and autotype
packages: "Auflage", "Schilfflöte", "Kaufleute", "shelfful", "selfish"
are set without their fl, ff or fi ligature, "offen" or "office" with
it. German boundaries come from autotype's ligature patterns, English
ones from a short list of compounds and suffixes.

Optical margin alignment is an extension:
`-shiplap-margin-protrusion: auto` (inherited, `none` by default)
makes the characters at the edges of each line protrude into the
margins, like pdfTeX's character protrusion as set up by microtype:
hyphens and punctuation most, quotes and dashes half their width, some
letters (A, T, V, W, Y...) a little. Justified lines stretch by the
protruding amounts; lines are broken without them (as with
`\pdfprotrudechars=1`), and right-to-left lines do not protrude.

`word-break: break-all` treats letters, numbers and the symbols of class
AL (`=`, `*`, `#`…) as ideographs, as CSS Text 3 says: breaks between
them, and between them and the other classes where UAX #14 allows breaks
after or before ideographs, are ordinary opportunities, filled greedily
like in browsers. UAX #14 still applies to the other classes: no break
before hyphens or `|` (LB21), after a prefix like `$` or `\` (LB24, LB25),
or before `/`, `.` and closing punctuation (LB13). WeasyPrint only breaks
words with break-all when no space or hyphenation point fits, which
browsers do not do; `--break-all-last-resort` (`Options.BreakAllLastResort`)
does the same here. With
`overflow-wrap: anywhere` (and `break-word`), a line is broken inside a
word only when no other break fits, as the specification requires; the
breaks of `anywhere` count for min-content widths, those of `break-word`
do not (so shrink-to-fit boxes, table cells and flex or grid items with
an automatic minimum width are as wide as the longest unbreakable
sequence, like in browsers). As in WeasyPrint, words are still hyphenated
with `hyphens: auto` and break-all.

A combining mark drawn with another font than its base is placed on the
base here, and a grapheme cluster (a letter and its marks, or a
precomposed letter the preferred font can draw decomposed) is drawn with
a single font when one can draw it whole: Pango chooses a font for each
character, so that WeasyPrint draws marks missing from the base's font
as spacing characters next to it.

German text uses the capital sharp s "ẞ" (U+1E9E, part of German
orthography since 2017) for "ß" in uppercase and emulated small caps when
the primary font has the glyph; WeasyPrint, like Unicode's case mapping
and browsers, always writes "SS". Fonts without "ẞ" and other languages
get "SS" here too.

Thai words are found with ICU's dictionary, like in browsers; Pango
(and so WeasyPrint) uses libthai's dictionary, so Thai lines sometimes
break at other places.

Hyphenation differs on purpose. WeasyPrint uses the Hunspell patterns of
Pyphen for every language; here languages use TeX's patterns from
hyph-utf8 by default, as LaTeX does, with their exception lists and
minimum fragment lengths (about 70 languages, listed in
`internal/hyphen/tex/README.md`; a few with GPL-only patterns keep
Pyphen's): for German
the experimental patterns of dehyph-exptl (2024-02-28), which babel loads
with `\babelprovide[hyphenrules=ngerman-x-latest]{ngerman}` (reformed
spelling for `de`, `de-DE`, `de-AT`, `de-CH`…; traditional spelling for
`de-1901`, and the Swiss variant for `de-CH-1901`), and for English
Knuth's and Kuiken's American patterns (`en`, `en-US`) or the British
ones (`en-GB`, `en-AU`, `en-NZ`…) with their exception lists. They avoid
wrong breaks such as "Urin-stinkt", "Staub-ecken" or "Druck-e-r-zeug-nis"
(ambiguous compound joints are not hyphenated at all, like in LaTeX). With
`hyphenate-limit-chars: auto` (the default), TeX's minimum fragment
lengths are used: 2 letters before and after the hyphen in German, 2
before and 3 after in English, with no other minimum word length (Pyphen
uses 5 letters per word, 2 before and 2 after). `--hyphenation pyphen`
(`Options.Hyphenation`) restores WeasyPrint's hyphenation for all
languages.

### Hyphenation that changes letters

Some orthographies change the letters of a word when it is hyphenated.
None of these changes are implemented yet: such words are only broken
where no letter changes (or, in Pyphen mode, not at the affected joint).

| Language | Change at the break | Example |
|---|---|---|
| Hungarian | long double digraphs (ssz, ggy, nny, tty, lly, ccs, zzs, ddz…) are written in full on both sides | asszony → asz-szony, meggyes → megy-gyes |
| Catalan | the middle dot of "l·l" is dropped | col·lecció → col-lecció |
| Dutch | the diaeresis is dropped; some diminutives change | ideeën → idee-en, cafeetje → café-tje |
| Norwegian (Bokmål, Nynorsk) | a consonant dropped in compounds comes back | busstasjon → buss-stasjon |
| Swedish | the same | glasskål → glass-skål |
| German, traditional spelling (before 1996) | "ck" → "k-k"; a dropped third consonant comes back | Zucker → Zuk-ker, Schiffahrt → Schiff-fahrt |

The reformed German spelling (`de`) has no such changes: "ck" is kept
together ("Zu-cker") and triple consonants are always written
("Schifffahrt"). Czech, Slovak, Polish, Portuguese and Croatian repeat a
hyphen at the start of the next line when a line is broken at a hyphen
("česko-" / "-slovenský"), which changes no letter and is not implemented
either.

The data available:

* Pyphen's Hunspell dictionaries (and so WeasyPrint) have nonstandard
  patterns (`pattern/replacement,start,cut`) only for Hungarian (about
  2,700) and Catalan (2: `l·l` and `ŀl`); not for Dutch, Norwegian,
  Swedish or German. Here, Pyphen mode skips these patterns.
* TeX's patterns cannot change letters at all: LaTeX uses babel
  shorthands typed in the text (`"ck`, `"ff` for traditional German) or
  engine extensions, and hyph-utf8's Hungarian, Catalan, Dutch, Norwegian
  and Swedish patterns only give positions. dehyph-exptl's traditional
  German patterns (`de-1901`) therefore never break "ck".

Implementing it would mean applying Pyphen's Hungarian and Catalan
replacements (correctly, unlike WeasyPrint, see below), writing rule
lists for Dutch, Norwegian and Swedish, and an opt-in "ck" → "k-k" for
traditional German. The replacement also has to change the text of the
line (and its PDF text) on both sides of the break.

The output was compared with WeasyPrint 70 page by page. The remaining
differences come from WeasyPrint bugs that are intentionally not
reproduced:

* Images, where Pillow decodes differently: 16-bit gray PNM, FITS and
  McIdas samples are clipped (most images turn white) instead of scaled;
  floating point images (PFM, FITS, SPIDER) cannot be embedded; Lab PSD
  files are not converted to RGB; the transparency masks of 24-bit
  cursors are ignored; XBM bitmaps are inverted (set bits are the black
  foreground); XPM files with transparent colors fail; icons with
  several images of the largest size use the one with fewest colors;
  16-bit TGA colors are not fully expanded and their attribute bit is
  inverted; negative BC6H values become white. JPEG 2000 images decoded
  with the 9/7 wavelet can differ from OpenJPEG by one level on a few
  pixels (rounding).
* With `word-break: break-all`, lines can start with closing
  punctuation ("foo (buzz)" / ", bar"), which CSS forbids; with
  `overflow-wrap: anywhere` or `break-word`, the emergency break avoids
  such positions here when the word can break elsewhere.
* Glyph widths are written rounded and the correction is truncated, so
  glyphs drift from their laid-out positions (up to 0.5/1000 em each).
* Tab stops are 2.4% too wide (`tab-size: 100px` gives 102.4px).
* `groove`/`ridge`/`inset`/`outset` colors are nearly black (RGB values
  between 0 and 1 are written as percentages).
* Footnotes that fit are often moved to the next page (a floating-point
  comparison without tolerance in the footnote area).
* Leaving a named page for the unnamed one does not break the page (the
  empty page name is taken as "no change").
* Margins of multi-column containers do not collapse with their
  siblings, unlike other block formatting contexts.
* Column balancing overshoots the minimal height, and columns on later
  pages keep top margins at column breaks.
* Overlapping text with many floats, row-spanning cells keeping padding
  from rows moved to the next page, short flex items moved to the last
  page of a fragmented flex line, footnotes called from absolutely
  positioned boxes being lost.
* The max-content width of a flex row ignores `column-gap`, so a
  shrink-to-fit container (a navigation bar in a header, say) is too
  narrow: its items are shrunk or overflow its padding.
* The automatic minimum size of flex items ignores `overflow` (items with
  `overflow: hidden` keep their content's width), and in column
  containers it is the height of one line whatever the content.
* A `column-reverse` flex container with a definite height taller than
  the page and three items never finishes rendering; with
  `flex-direction: column`, absolutely positioned children of such a
  container are lost.
* Outside list markers are placed at the top of the item instead of on
  the baseline of its first line, and flex items are painted in reverse
  order in some cases.
* Files without a charset are decoded as Windows-1252 even when they are
  valid UTF-8, and inline SVG text does not inherit fonts from the
  document.
* With `word-break: break-all`, lines are broken as if a hyphen was
  added at the end (Pango reserves its width) although none is drawn.
* Gradients with three or more stops are not interpolated linearly: a
  default color hint at 50% of the whole gradient line is used for every
  segment instead of the middle of each segment.
* Repeating gradients whose stops are all at the same position are
  painted with the average color of the stops; here, like in browsers
  (and web-platform-tests), with the last color.
* `text-transform: capitalize` uppercases digraphs such as "ǆ" instead of
  using their titlecase form ("ǅ"; "ß" gives "Ss", not "SS").
* The `cap` unit is the advance width of "O" instead of the cap height.
* Hungarian hyphenation drops a letter where a long double consonant is
  split: "asszony" is broken as "asz-" / "zony" instead of "asz-" /
  "szony".
* Glyph offsets (combining marks attached by GPOS, superscript
  positioning) are converted from Pango units with a factor of 1/1000
  instead of 1/1024, so marks are moved 2.4% too far from their pen
  position (about 0.1pt for an accent at 18pt).
* With emulated small caps, a glyph keeps the text of its first use in
  the PDF without ActualText, so the extracted text can have the wrong
  case ("CapS" for "Caps"); here, the glyphs stand for their capital and
  the original text is given as ActualText.
* `::first-line` styles are applied again to the first line of every
  page a paragraph continues on, override the styles of the elements on
  the line (and of `::first-letter`), and a floated first letter is
  overlapped by the first line.
* `max-lines` is applied without `continue: discard` (it only applies to
  boxes that discard their overflow).
* Logical properties win over physical ones regardless of the declaration
  order; `clip: rect()` with `auto` values swaps the sides, and
  `place-self` is ignored.
* `image-orientation` angles rotate counterclockwise, and the image cache
  ignores the orientation (an image keeps the first orientation used).
* `color()` values in `display-p3`, `a98-rgb`, `prophoto-rgb`, `rec2020`
  and `srgb-linear` are used as sRGB values without conversion;
  `@color-profile` colors are written so that some viewers show them
  black, and a profile without `components` makes WeasyPrint crash.
* `border-image` with a gradient is painted black; `repeat` tiles are not
  centered; regions are not scaled down when opposite widths overlap.
* `mask-border` also masks the content drawn after the element (the mask
  is never removed); SVG masks are not applied to groups, and elements
  with a `maskContentUnits="objectBoundingBox"` mask disappear.
* An absolutely positioned SVG image with only a `viewBox` and a `left`
  offset gets an arbitrary tiny size.
* SVG patterns ignore `x`/`y` and are aligned on the bounding box even in
  `userSpaceOnUse`; strokes painted with patterns are drawn as thin dashed
  lines; marker angles are averaged without wrapping (wrong for turns
  near 180°).
* Page-margin boxes with an auto width are never wider than their
  max-content width: the free space of a page side is not shared between
  them, so a header in `@top-left` with a border or background is only
  as wide as its text instead of filling the width of the page.
* With asymmetric `bleed`, the PDF `MediaBox` uses the top bleed at the
  bottom (and the reverse), cropping the page.
* Floats and absolutely positioned boxes split across pages lose their
  remaining parts when the in-flow content ends on an earlier page (no
  page is added for them).
* `::marker` rules setting `content` (such as `li::marker { content: "→ " }`)
  make WeasyPrint crash.

## Architecture

| Package | Role | WeasyPrint equivalent |
| --- | --- | --- |
| `shiplap` (root) | Public API, stylesheet collection, presentational hints | `__init__.py`, `html.py` |
| `cmd/shiplap` | Command line tool | `__main__.py` |
| `internal/html` | HTML tokenizer and tree builder | html5lib |
| `internal/css` | Tokenizer, parser, selectors, cascade, computed values, counter styles, UA stylesheet | `css/`, tinycss2, cssselect2 |
| `internal/fonts` | OpenType parsing, system font library and matching, TrueType/CFF subsetting | fontconfig, fontTools |
| `internal/text` | Font selection and fallback, runs, spacing, small caps emulation, line break opportunities | Pango |
| `internal/otl` | OpenType shaping: normalization, GSUB, GPOS, GDEF, kern table, fallback mark positioning | HarfBuzz |
| `internal/unorm` | Unicode canonical (de)composition and combining classes | GLib, HarfBuzz |
| `internal/hyphen` | Hyphenation patterns (Liang's algorithm, TeX and Hunspell patterns) | Pyphen |
| `internal/bidi` | Unicode bidirectional algorithm and Arabic joining data | FriBidi |
| `internal/layout` | Box generation and anonymous boxes, block/inline/float/table/flex/grid/column/absolute/page layout | `formatting_structure/`, `layout/` |
| `internal/draw` | Painting order, backgrounds, borders, text, images, SVG, links and bookmarks | `draw/`, `svg/`, `pdf/` |
| `internal/pdf` | Low-level PDF objects and content streams | pydyf |
| `internal/images` | Image decoding (BMP, TIFF, WebP decoders; VP8/VP8L from golang.org/x/image) and SVG parsing | `images.py`, Pillow |
| `internal/fetch` | URL resolution and fetching (`file:`, `data:`, `http(s):`) | `urls.py` |

## Development

```sh
go test ./...
go vet ./... && golangci-lint run ./...    # both pass with their default checks
go test -run '^$' -bench . -benchtime 3x   # speed of images and line breaking
go test -race -run 'Prefetch|Deterministic|Concurrent' . ./internal/images ./internal/otl
SHIPLAP_DEBUG=1 shiplap doc.html out.pdf   # dump the laid-out box tree
SHIPLAP_CPUPROFILE=cpu.prof shiplap doc.html out.pdf
```

### Fuzzing

Go fuzz tests check that invalid input never crashes or hangs the engine:
stylesheets (`internal/css`), HTML (`internal/html`), fonts with their
WOFF/WOFF2 wrappers (`internal/fonts`), Brotli streams
(`internal/brotli`), images and SVG (`internal/images`), EPS programs
(`internal/ps`), and whole documents rendered to PDF with arbitrary
markup, images, SVG images or fonts (`FuzzRenderHTML`, `FuzzRenderImage`,
`FuzzRenderSVG`, `FuzzRenderFont`). Their seeds and the inputs that
crashed earlier versions (in `testdata/fuzz`) run with `go test`; to
fuzz one target:

```sh
go test -run '^$' -fuzz '^FuzzRenderHTML$' -fuzztime 10m .
go test -run '^$' -fuzz '^FuzzDecode$' -fuzztime 10m ./internal/images
```

Decompression bombs are refused: images with more than 178,956,970
pixels (Pillow's limit, which WeasyPrint inherits) and Brotli data
expanding beyond the size announced by its WOFF2 font (256 MiB at most).
Panics of image decoders on corrupt data become errors (the image is
skipped with a warning), and `Render` and `WritePDF` return internal
errors instead of panicking.

### WeasyPrint's drawing tests

`tools/wpdrawtests` runs the 667 drawing tests of WeasyPrint's own test
suite (`tests/draw` of the WeasyPrint 70 source distribution) with this
engine, rasterizing with Poppler instead of Ghostscript. With
`SHIPLAP_COMPARE=1`, each page is compared with WeasyPrint's own rendering
(both rasterized the same way) instead of the expected pixels, and both
images are written to `tests/draw/results`:

```sh
go build -o /tmp/wpdraw ./tools/wpdrawtests
cd weasyprint-70.0
SHIPLAP_COMPARE=1 SHIPLAP_BIN=/tmp/wpdraw PYTHONPATH=/path/to/shiplap/tools/wpdrawtests \
  pytest -p plugin tests/draw -q -p no:cacheprovider
```

### web-platform-tests

`tools/wptrun` runs the CSS reftests of
[web-platform-tests](https://github.com/web-platform-tests/wpt), the test
suite shared by browser vendors: a test passes when it renders to the same
pixels as its reference page (within the tolerance of its
`<meta name=fuzzy>`). The pages are served by a local HTTP server,
rendered with the command line, rasterized with `pdftoppm` (Poppler) at 96
dpi without anti-aliasing at 4× the resolution and averaged down, and
compared, ignoring differences smaller than a quarter-pixel shift
(browsers snap boxes to whole pixels). Ordinary reftests are compared in
an 800×600 viewport (the first page of an 800×600px page without margins,
screen media); print reftests (`*-print.html`) on 5in×3in pages with
0.5in margins, all pages. Tests needing JavaScript, server substitutions
or manual checks are skipped, and XHTML tests are converted to HTML (both
engines parse them as HTML, which breaks their CDATA sections). Install
the Ahem font of WPT (`fonts/Ahem.ttf`) as a system font first.

```sh
git clone --depth 1 --filter=blob:none --sparse https://github.com/web-platform-tests/wpt.git ../wpt
git -C ../wpt sparse-checkout set css/css-page css/css-break css/CSS2 css/css-flexbox \
    css/css-text css/css-sizing css/css-images css/css-multicol css/support css/reference fonts images
go run ./tools/wptrun -wpt ../wpt -results results.txt \
    -expect tools/wptrun/expectations/shiplap.txt   # report fixed and regressed tests
go run ./tools/wptrun -wpt ../wpt -dirs css/css-flexbox -save-failures /tmp/failures
go run ./tools/wptrun -wpt ../wpt -engine weasyprint -results weasyprint.txt
```

`tools/wptrun/expectations` holds the results of both engines (the WPT
revision is in their first line); after fixing a bug, refresh
`shiplap.txt` with `-expect ... -update` (which only changes the
tests run).

Results with WPT 53fe64f3 (December 2026), WeasyPrint 70.0, tests
needing JavaScript excluded (757):

| Directory | Tests | Shiplap | WeasyPrint | Only Go passes | Only WeasyPrint passes |
| --- | ---: | ---: | ---: | ---: | ---: |
| `css/CSS2` | 5933 | 4656 (78%) | 4472 (75%) | 213 | 29 |
| `css/css-break` | 1191 | 246 (21%) | 171 (14%) | 95 | 20 |
| `css/css-flexbox` | 958 | 668 (70%) | 588 (61%) | 97 | 17 |
| `css/css-images` | 425 | 254 (60%) | 107 (25%) | 152 | 5 |
| `css/css-multicol` | 404 | 131 (32%) | 119 (29%) | 21 | 9 |
| `css/css-page` | 223 | 132 (59%) | 119 (53%) | 14 | 1 |
| `css/css-sizing` | 572 | 268 (47%) | 138 (24%) | 137 | 7 |
| `css/css-text` | 1452 | 952 (66%) | 717 (49%) | 261 | 26 |
| total | 11158 | 7307 (65%) | 6431 (58%) | 990 | 114 |

Browsers pass most of these tests; many failures of both engines are
features they do not support (vertical writing modes, `contain`,
`text-wrap: balance` in browsers' way...), and print reftests expect pages created by overflowing
absolutely positioned boxes, which neither engine does. WeasyPrint does
not finish 54 tests in 20 seconds (fragmented grid and flex containers,
floats and `box-decoration-break: clone` among them).

## License

BSD 3-Clause, like WeasyPrint. The user agent and presentational hints
stylesheets in `internal/css/ua` come from WeasyPrint (see
`internal/css/ua/LICENSE.weasyprint`), and the layout algorithms follow
WeasyPrint's implementation. The hyphenation dictionaries in
`internal/hyphen/dictionaries` come from Pyphen (LibreOffice/Hunspell
patterns) and keep their own licenses, given in the README files next to
them (mostly LGPL/MPL/GPL tri-licenses); the TeX patterns in
`internal/hyphen/tex` come from hyph-utf8 and dehyph-exptl (MIT, LPPL,
LGPL, BSD and other permissive licenses, per language; see
`internal/hyphen/tex/README.md` and the header files there). The VP8 and VP8L decoders in
`internal/images/vp8` and `internal/images/vp8l` come from
golang.org/x/image (BSD 3-Clause, The Go Authors), and the sRGB profile
in `internal/draw` is the International Color Consortium's
`sRGB2014.icc`, freely redistributable. The Brotli static dictionary and
tables in `internal/brotli` come from the Brotli reference implementation
(MIT, see `internal/brotli/LICENSE`); the shapers and the language tag,
syllable machine, character category, vowel constraint and joining
tables of `internal/otl` (generated by `gen_hb.py`) come from HarfBuzz
(Old MIT, see `internal/otl/LICENSE.harfbuzz`); the BC6H/BC7 partition and bit
layout tables in `internal/images/bc_tables.go` come from Pillow
(MIT-CMU license); the glyph name table of `internal/ps` is generated from
the Adobe Glyph List (BSD 3-Clause, see `internal/ps/LICENSE.agl`); the
Thai, Lao, Khmer and Burmese word lists in `internal/text/dictionaries`
and the break engine ported from them in `internal/text/dictbreak.go`
come from ICU (Unicode License V3, with BSD-style notices for the Lao and
Burmese lists, see `internal/text/dictionaries/LICENSE`).
