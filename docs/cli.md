# Command line options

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
| `--hyphenation PATTERNS` | Built-in hyphenation patterns: `tex` (default, LaTeX's patterns, see [weasyprint.md](weasyprint.md#hyphenation)) or `pyphen` (the Hunspell patterns WeasyPrint uses) |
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

