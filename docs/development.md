# Development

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


## Testing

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

