# Typesetting in detail

How Shiplap's TeX-like typography works; the overview is in the
[README](../README.md#typesetting).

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
