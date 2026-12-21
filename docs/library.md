# Library API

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

