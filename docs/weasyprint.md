# Differences from WeasyPrint and limitations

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
are not formed across morpheme boundaries (see [typesetting.md](typesetting.md)).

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

## Hyphenation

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

## WeasyPrint bugs not reproduced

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
* Invalid colors in SVG (`fill="#0000000"`) are painted black, also for
  `stroke` (whose initial value is `none`) and over a valid presentation
  attribute; here, like other invalid CSS declarations and as in
  browsers, they are ignored, leaving the attribute, the inherited or the
  initial value (black fill, no stroke).
* Color attributes of HTML that are not CSS colors (`bgcolor="#0000000"`,
  `color="chucknorris"`) are ignored; here they are read with HTML's
  rules for legacy color values, as in browsers (black, dark red).

