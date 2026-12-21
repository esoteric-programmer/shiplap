# Supported features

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
  about 70 languages are built in, see [weasyprint.md](weasyprint.md#hyphenation)), `overflow-wrap`,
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
macOS and Windows (plus `SHIPLAP_FONT_PATH`) and matched with the CSS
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

