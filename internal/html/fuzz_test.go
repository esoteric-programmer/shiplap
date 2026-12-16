package html

import "testing"

func FuzzParse(f *testing.F) {
	for _, s := range []string{
		`<!DOCTYPE html><html><head><title>t</title><style>p{}</style><script>if(a<b)</script></head><body><p>a<b>b<i>c</b>d</i><table><tr><td>x</table><svg><foreignObject><p>y</svg><template><p>z</template>&amp;&#x41;&notin;&notit;`,
		`<?xml version="1.0"?><html xmlns="http://www.w3.org/1999/xhtml"><body><![CDATA[x]]><!-- c --></body></html>`,
		`<select><option>a<optgroup><option>b</select><textarea><b></textarea><plaintext><x>`,
		"<p \x00 a=\"\xff\" b='c' d=e>\r\n",
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1<<15 {
			return
		}
		doc := Parse(DecodeBytes(data, ""))
		var walk func(n *Node, depth int)
		walk = func(n *Node, depth int) {
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Parent != n {
					t.Fatal("broken parent link")
				}
				walk(c, depth+1)
			}
		}
		walk(doc, 0)
		DecodeEntities(string(data), true)
	})
}
