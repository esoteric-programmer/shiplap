package shiplap

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/esoteric-programmer/shiplap/internal/css"
	"github.com/esoteric-programmer/shiplap/internal/html"
)

// htmlLength converts an HTML dimension attribute to CSS.
func htmlLength(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	if strings.HasSuffix(v, "%") {
		if _, err := strconv.ParseFloat(v[:len(v)-1], 64); err == nil {
			return v
		}
		return ""
	}
	if _, err := strconv.ParseFloat(v, 64); err == nil {
		return v + "px"
	}
	// Leading digits.
	i := 0
	for i < len(v) && (v[i] >= '0' && v[i] <= '9' || v[i] == '.') {
		i++
	}
	if i > 0 {
		return v[:i] + "px"
	}
	return ""
}

// legacyColor parses a color attribute (bgcolor, color, text...) with
// HTML's rules for parsing a legacy color value, as browsers do: named
// colors and "#rgb" as in CSS, anything else read as hexadecimal digits
// ("#0000000" is black, "chucknorris" is red); "" when there is no
// color.
func legacyColor(v string) string {
	v = strings.Trim(v, " \t\n\f\r")
	if v == "" || strings.EqualFold(v, "transparent") {
		return ""
	}
	if _, cur, ok := css.ParseColor(v); ok && !cur && isNamedColor(v) {
		return strings.ToLower(v)
	}
	if len(v) == 4 && v[0] == '#' && isHex(v[1:]) {
		return v
	}
	var b []rune
	for _, r := range v {
		if r > 0xffff {
			b = append(b, '0', '0')
		} else {
			b = append(b, r)
		}
	}
	if len(b) > 128 {
		b = b[:128]
	}
	if len(b) > 0 && b[0] == '#' {
		b = b[1:]
	}
	for i, r := range b {
		if !isHexRune(r) {
			b[i] = '0'
		}
	}
	for len(b) == 0 || len(b)%3 != 0 {
		b = append(b, '0')
	}
	n := len(b) / 3
	comps := [3][]rune{b[:n], b[n : 2*n], b[2*n:]}
	if n > 8 {
		for i := range comps {
			comps[i] = comps[i][n-8:]
		}
		n = 8
	}
	for n > 2 && comps[0][0] == '0' && comps[1][0] == '0' && comps[2][0] == '0' {
		for i := range comps {
			comps[i] = comps[i][1:]
		}
		n--
	}
	if n > 2 {
		for i := range comps {
			comps[i] = comps[i][:2]
		}
	}
	out := "#"
	for _, c := range comps {
		x, _ := strconv.ParseUint(string(c), 16, 8)
		out += fmt.Sprintf("%02x", x)
	}
	return out
}

func isHexRune(r rune) bool {
	return r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F'
}

func isHex(s string) bool {
	for _, r := range s {
		if !isHexRune(r) {
			return false
		}
	}
	return s != ""
}

// isNamedColor reports whether v is a color keyword (not a function or
// a hex color).
func isNamedColor(v string) bool {
	for _, r := range v {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') {
			return false
		}
	}
	return true
}

var fontSizes = map[string]string{
	"1": "x-small", "2": "small", "3": "medium", "4": "large", "5": "x-large", "6": "xx-large", "7": "xxx-large",
}

// presentationalHints returns declarations for HTML presentational
// attributes that cannot be expressed in the hints stylesheet.
func presentationalHints(e *html.Node) []css.Decl {
	var b strings.Builder
	add := func(prop, val string) {
		if val != "" {
			b.WriteString(prop + ":" + val + ";")
		}
	}
	switch e.Tag {
	case "img", "embed", "object", "iframe", "video", "canvas":
		add("width", htmlLength(e.Get("width")))
		add("height", htmlLength(e.Get("height")))
		if v := htmlLength(e.Get("hspace")); v != "" {
			add("margin-left", v)
			add("margin-right", v)
		}
		if v := htmlLength(e.Get("vspace")); v != "" {
			add("margin-top", v)
			add("margin-bottom", v)
		}
		if bd := htmlLength(e.Get("border")); bd != "" && e.Tag == "img" {
			add("border", bd+" solid")
		}
	case "table":
		add("width", htmlLength(e.Get("width")))
		add("height", htmlLength(e.Get("height")))
		add("background-color", legacyColor(e.Get("bgcolor")))
		if v := htmlLength(e.Get("cellspacing")); v != "" {
			add("border-spacing", v)
		}
		if v, ok := e.Attr("border"); ok {
			w := htmlLength(v)
			if v == "" {
				w = "1px"
			}
			if w != "" && w != "0px" {
				add("border-width", w)
			}
		}
		if v := e.Get("background"); v != "" {
			add("background-image", "url(\""+strings.ReplaceAll(v, "\"", "")+"\")")
		}
	case "td", "th":
		add("width", htmlLength(e.Get("width")))
		add("height", htmlLength(e.Get("height")))
		add("background-color", legacyColor(e.Get("bgcolor")))
		if t := tableOf(e); t != nil {
			if v := htmlLength(t.Get("cellpadding")); v != "" {
				add("padding", v)
			}
		}
		switch strings.ToLower(e.Get("align")) {
		case "left", "right", "center", "justify":
			add("text-align", strings.ToLower(e.Get("align")))
		}
	case "tr", "thead", "tbody", "tfoot":
		add("background-color", legacyColor(e.Get("bgcolor")))
		add("height", htmlLength(e.Get("height")))
		switch strings.ToLower(e.Get("align")) {
		case "left", "right", "center", "justify":
			add("text-align", strings.ToLower(e.Get("align")))
		}
	case "col", "colgroup":
		add("width", htmlLength(e.Get("width")))
	case "body":
		add("background-color", legacyColor(e.Get("bgcolor")))
		add("color", legacyColor(e.Get("text")))
		if v := e.Get("background"); v != "" {
			add("background-image", "url(\""+strings.ReplaceAll(v, "\"", "")+"\")")
		}
	case "font":
		add("color", legacyColor(e.Get("color")))
		if f := e.Get("face"); f != "" {
			add("font-family", f)
		}
		if s := strings.TrimSpace(e.Get("size")); s != "" {
			if strings.HasPrefix(s, "+") || strings.HasPrefix(s, "-") {
				n, err := strconv.Atoi(s)
				if err == nil {
					n += 3
					if n < 1 {
						n = 1
					}
					if n > 7 {
						n = 7
					}
					s = strconv.Itoa(n)
				}
			}
			add("font-size", fontSizes[s])
		}
	case "div", "p", "h1", "h2", "h3", "h4", "h5", "h6", "caption":
		switch strings.ToLower(e.Get("align")) {
		case "left", "right", "center", "justify":
			add("text-align", strings.ToLower(e.Get("align")))
		}
	case "hr":
		add("width", htmlLength(e.Get("width")))
		if s := htmlLength(e.Get("size")); s != "" {
			add("height", s)
		}
		if c := legacyColor(e.Get("color")); c != "" {
			add("border-color", c)
			add("background-color", c)
		}
	case "ul", "ol", "li":
	}
	if b.Len() == 0 {
		return nil
	}
	return css.DeclsFromString(b.String(), "")
}

func tableOf(e *html.Node) *html.Node {
	for p := e.Parent; p != nil; p = p.Parent {
		if p.Tag == "table" {
			return p
		}
	}
	return nil
}

// svgSizeLength matches the CSS lengths and percentages that the width and
// height attributes of an svg element can give.
var svgSizeLength = regexp.MustCompile(`(?i)^\s*[+-]?(\d+\.?\d*|\.\d+)(e[+-]?\d+)?(px|em|ex|ch|rem|in|cm|mm|q|pt|pc|vw|vh|vmin|vmax|%)\s*$|^\s*[+-]?0+\s*$`)

// svgSizeHints maps the width and height attributes of svg elements to CSS
// (SVG 2 presentation attributes, like WeasyPrint): the svg is then sized
// by CSS. Unitless numbers are not CSS lengths and keep giving the
// intrinsic size.
func svgSizeHints(e *html.Node) []css.Decl {
	if e.Tag != "svg" {
		return nil
	}
	var b strings.Builder
	for _, name := range []string{"width", "height"} {
		if v, ok := e.Attr(name); ok && svgSizeLength.MatchString(v) {
			b.WriteString(name + ":" + strings.TrimSpace(v) + ";")
		}
	}
	if b.Len() == 0 {
		return nil
	}
	return css.DeclsFromString(b.String(), "")
}
