package elements

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"
	"github.com/epistemer/i18n/i18ntest"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmtext "github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	nethtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/internal/links"
)

// inMarkdown is what Markdown writes for a text, without the <div> around
// it.
func inMarkdown(t testing.TB, s string) string {
	t.Helper()
	var b strings.Builder
	if err := Markdown(s).Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	got := strings.TrimPrefix(b.String(), `<div class="ui-markdown" dir="auto">`)
	return strings.TrimSuffix(got, "</div>")
}

const (
	inP    = `<p class="ui-paragraph">`
	inA    = `<a class="ui-link" href="`
	inUL   = `<ul class="ui-markdown-list">`
	inOL   = `<ol class="ui-markdown-list"`
	inCode = `<code class="ui-markdown-inline-code" dir="ltr" translate="no">`
	inRaw  = `<p class="ui-paragraph ui-markdown-source" dir="auto">`
)

func TestMarkdown(t *testing.T) {
	for _, tc := range []struct{ name, text, want string }{
		{"paragraphs", "one\n\ntwo", inP + `one</p>` + inP + `two</p>`},
		{"a line break is a space", "one\ntwo", inP + `one two</p>`},
		{"as a browser posts it", "one\r\ntwo\r\n\r\nthree", inP + `one two</p>` + inP + `three</p>`},
		{"two spaces keep it", "one  \ntwo", inP + `one<br>two</p>`},
		{"a backslash keeps it", "one\\\ntwo", inP + `one<br>two</p>`},
		{"bold and italic", "**a** *b* ***c***", inP + `<strong>a</strong> <em>b</em> <em><strong>c</strong></em></p>`},
		{"headings", "# a\n## b\n###### c", `<h2 class="ui-heading">a</h2><h3 class="ui-heading" data-size="s">b</h3><h6 class="ui-heading" data-size="s">c</h6>`},
		{"underlined headings", "a\n=\n\nb\n-", `<h2 class="ui-heading">a</h2><h3 class="ui-heading" data-size="s">b</h3>`},
		{"heading attributes are text", "# a {#id onclick=x}", `<h2 class="ui-heading">a {#id onclick=x}</h2>`},
		{"empty heading", "#", ``},
		{"lists", "- a\n  1. b\n- c", inUL + `<li>a` + inOL + `><li>b</li></ol></li><li>c</li></ul>`},
		{"a list from 3, with room", "3. a\n\n4. b", inOL + ` start="3"><li>` + inP + `a</p></li><li>` + inP + `b</p></li></ol>`},
		{"quote", "> a\n> - b", `<blockquote class="ui-markdown-quote">` + inP + `a</p>` + inUL + `<li>b</li></ul></blockquote>`},
		{"rule", "a\n\n***", inP + `a</p><hr class="ui-separator">`},
		{"inline code", "`a <b> *c* \\& &amp;`", inP + inCode + `a &lt;b&gt; *c* \&amp; &amp;amp;</code></p>`},
		{"code blocks", "```json\n{\"a\":\n\t<b>}\n```\n\n    x", `<pre class="ui-markdown-code" dir="ltr" role="group" tabindex="0" aria-label="Code 1"><code translate="no">{&#34;a&#34;:` + "\n\t" + `&lt;b&gt;}</code></pre><pre class="ui-markdown-code" dir="ltr" role="group" tabindex="0" aria-label="Code 2"><code translate="no">x</code></pre>`},
		{"empty code block", "```\n\n```", ``},
		{"table", "| | b | c |\n|:-|:-:|-:|\n| x | `1\\|2` |", `<div class="ui-markdown-table" role="group" tabindex="0" aria-label="Table 1"><table><thead><tr><td></td><th scope="col" data-align="center">b</th><th scope="col" data-align="end">c</th></tr></thead><tbody><tr><td>x</td><td data-align="center">` + inCode + `1|2</code></td><td></td></tr></tbody></table></div>`},
		{"pipes in a cell", "|a|\n|-|\n|x\\|y `\\|\\|` <b c='\\|'>|", `<div class="ui-markdown-table" role="group" tabindex="0" aria-label="Table 1"><table><thead><tr><th scope="col">a</th></tr></thead><tbody><tr><td>x|y ` + inCode + `||</code> &lt;b c=&#39;|&#39;&gt;</td></tr></tbody></table></div>`},
		{"table without rows", "|a|\n|-|", `<div class="ui-markdown-table" role="group" tabindex="0" aria-label="Table 1"><table><thead><tr><th scope="col">a</th></tr></thead></table></div>`},
		{"escapes and entities", `\*a\* &copy; &#65;&#x42; &#0; \&amp; &amp;lt; &nope; \x`, inP + `*a* © AB ` + "\uFFFD" + ` &amp;amp; &amp;lt; &amp;nope; \x</p>`},
		{"null and broken UTF-8", "a\x00b\xffc", inP + "a\uFFFDb\uFFFDc</p>"},
		{"line ends CommonMark hasn't", "a\u2028b\u2029c\vd\u0085e\n\n|f\u2028g|\n|-|", inP + `a b c d e</p><div class="ui-markdown-table" role="group" tabindex="0" aria-label="Table 1"><table><thead><tr><th scope="col">f g</th></tr></thead></table></div>`},
		{"what is off", "~~a~~ www.example.com https://example.com\n\n- [ ] b[^1]", inP + `~~a~~ www.example.com https://example.com</p>` + inUL + `<li>[ ] b[^1]</li></ul>`},
		{"nothing to show", "[a]: /b", ``},

		// HTML is text.
		{"inline HTML", "a <b onclick=\"x\">c</b> <!-- d --> <br>", inP + `a &lt;b onclick=&#34;x&#34;&gt;c&lt;/b&gt; &lt;!-- d --&gt; &lt;br&gt;</p>`},
		{"HTML block", "<div>\n  *a*\n</div>\n\nb", inRaw + "&lt;div&gt;\n  *a*\n&lt;/div&gt;</p>" + inP + `b</p>`},
		{"script, to its closing line", "<script>\n\na()\n</script>", inRaw + "&lt;script&gt;\n\na()\n&lt;/script&gt;</p>"},
		{"comment", "<!-- a\n\nb -->", inRaw + "&lt;!-- a\n\nb --&gt;</p>"},

		// Links.
		{"link", `[a *b*](/c?d=1&e=2 "f \"g\"")`, inP + inA + `/c?d=1&amp;e=2" title="f &#34;g&#34;">a <em>b</em></a></p>`},
		{"link defined below", "[a]\n\n[a]: https://shop.example/\u00fc", inP + inA + `https://shop.example/%C3%BC">a</a></p>`},
		{"address in brackets", "<https://shop.example/\u00fc> <me@shop.example>", inP + inA + `https://shop.example/%C3%BC">` + "https://shop.example/\u00fc</a> " + inA + `mailto:me@shop.example">me@shop.example</a></p>`},
		{"brackets around no address", "<soap:Envelope> <javascript:a>", inP + `&lt;soap:Envelope&gt; &lt;javascript:a&gt;</p>`},
		{"link without words", "[](/a) [ ](/b)", inP + inA + `/a">/a</a> ` + inA + `/b"> /b</a></p>`},
		{"link to a section", "[a](#b) [c](/d#e)", inP + `a ` + inA + `/d#e">c</a></p>`},
		{"link to nowhere", "[a]() [b](<>)", inP + `a b</p>`},

		// Images.
		{"image", "![a *b*](/c.png \"d\")", inP + inA + `/c.png" title="d">a <em>b</em></a></p>`},
		{"image without words", "![](/c.png)", inP + inA + `/c.png">/c.png</a></p>`},
		{"image refused", "![a](data:image/png;base64,AA)", inP + `a</p>`},
		{"image in a link", "[![a](/b.png)](/c)", inP + inA + `/c">a</a></p>`},
		{"image in a refused link", "[![a](/b.png)](vbscript:c)", inP + inA + `/b.png">a</a></p>`},
		{"link in an image", "![a [b](/c)](/d)", inP + inA + `/d">a b</a></p>`},
	} {
		if got := inMarkdown(t, tc.text); got != tc.want {
			t.Errorf("%s: %q\n got  %s\n want %s", tc.name, tc.text, got, tc.want)
		}
	}
}

func TestMarkdownContainer(t *testing.T) {
	tr := i18ntest.New(t, i18n.Locale{Code: "en", NativeName: "English"})
	if err := tr.CreateLocale(i18n.Locale{Code: "ar-EG", NativeName: "Arabic", RTL: true}); err != nil {
		t.Fatal(err)
	}
	ctx := i18ntest.Context(t, tr, "en")
	for _, blank := range []string{"", " \n\t", "[a]: /b"} {
		if got := text(t, ctx, Markdown(blank).Lang("ar")); got != "" {
			t.Errorf("%q wrote %s", blank, got)
		}
	}
	got := text(t, ctx, Markdown("x `y`").Lang(" ar ").Attrs(templ.Attributes{"dir": "ltr", "lang": "en", "id": "doc", "class": "wide"}))
	for _, want := range []string{`lang="ar"`, `dir="rtl"`, `id="doc"`, `class="ui-markdown wide"`, `dir="ltr" translate="no">y<`} {
		if !strings.Contains(got, want) {
			t.Errorf("%s isn't in %s", want, got)
		}
	}
}

// TestMarkdownLang: a code that is no language's isn't written, as Prose's.
func TestMarkdownLang(t *testing.T) {
	ctx := context.Background()
	if got := text(t, ctx, Markdown("x").Lang("ar_EG")); !strings.Contains(got, `lang="ar-EG"`) {
		t.Errorf("got %s", got)
	}
	for _, s := range []MarkdownSpec{Markdown("x").Lang("not a tag"), Markdown("x").Attrs(templ.Attributes{"lang": "en", "dir": "rtl"})} {
		if got := text(t, ctx, s); strings.Contains(got, "lang=") || !strings.Contains(got, `dir="auto"`) {
			t.Errorf("got %s, want no lang", got)
		}
	}
}

// TestMarkdownRefusedAddresses: an address that may run script is no link,
// however it is written.
func TestMarkdownRefusedAddresses(t *testing.T) {
	for _, addr := range []string{
		"javascript:alert(1)", "JaVaScRiPt:alert(1)", "vbscript:x", "data:text/html,x", "data:image/png;base64,AA", "file:///etc/passwd", "blob:x", "about:blank",
		"javascript&#58;alert(1)", "javascript&#x3A;alert(1)", "javascript&colon;alert(1)", "&#106;avascript:alert(1)", "&#x6A&#x61;vascript:alert(1)",
		`javascript\:alert(1)`, `\javascript:alert(1)`, "java&Tab;script:alert(1)", "java&NewLine;script:alert(1)", "java&#10;script:alert(1)", "java&#0;script:alert(1)",
		"&#1;javascript:alert(1)", "\x01javascript:alert(1)", "\x1bjavascript:alert(1)", "&#32;javascript:alert(1)", "&nbsp;javascript:alert(1)", "\u200bjavascript:alert(1)", "\ufeffjavascript:alert(1)",
		"< javascript:alert(1)>", "<java\tscript:alert(1)>", "<\tjavascript:alert(1)>", "<javascript :alert(1)>", "javascript%3Aalert(1):x", "\uff4aavascript:alert(1)",
	} {
		for _, s := range []string{"[a](" + addr + ")", "![a](" + addr + ")", "[a]\n\n[a]: " + addr} {
			got := inMarkdown(t, s)
			if strings.Contains(got, "<a") {
				t.Errorf("%q is a link: %s", s, got)
			}
			if !strings.Contains(got, "a") {
				t.Errorf("%q lost its text: %s", s, got)
			}
		}
	}
	// A quote in an address stays inside the attribute.
	if got, want := inMarkdown(t, `[a](/b"onclick="c)`), inP+inA+`/b%22onclick=%22c">a</a></p>`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// TestMarkdownUnknownNodes: a kind of node Markdown doesn't know, as a
// later goldmark may bring, shows as it was typed.
func TestMarkdownUnknownNodes(t *testing.T) {
	p := parser.NewParser(
		parser.WithBlockParsers(append(parser.DefaultBlockParsers(),
			util.Prioritized(extension.NewDefinitionListParser(), 101),
			util.Prioritized(extension.NewDefinitionDescriptionParser(), 102))...),
		parser.WithInlineParsers(append(parser.DefaultInlineParsers(),
			util.Prioritized(extension.NewTaskCheckBoxParser(), 0),
			util.Prioritized(extension.NewStrikethroughParser(), 500))...),
	)
	for _, tc := range []struct{ text, want string }{
		{"a ~~b <i>~~ c", `~~b &lt;i&gt;~~ c</p>`},
		{"a ~~b~~", `~~b~~</p>`},
		{"- [x] a", `[x] a</li>`},
		{"term\n: what <i> it is\n\nnext", `: what &lt;i&gt; it is`},
	} {
		src := []byte(tc.text)
		got := markdownHTML(context.Background(), p.Parse(gmtext.NewReader(src)), src)
		if !strings.Contains(got, tc.want) {
			t.Errorf("%q: %s, want %s in it", tc.text, got, tc.want)
		}
	}
	if got := markdownHTML(context.Background(), func() ast.Node {
		d, p := ast.NewDocument(), ast.NewParagraph()
		p.AppendChild(p, ast.NewString([]byte("<x>")))
		d.AppendChild(d, p)
		return d
	}(), nil); got != inP+"&lt;x&gt;</p>" {
		t.Errorf("a string node: %s", got)
	}
}

// markdownTags are the elements Markdown writes, with the attributes each
// may have.
var markdownTags = map[string][]string{
	"div": {"class", "dir", "role", "tabindex", "aria-label"},
	"h2":  {"class", "data-size"}, "h3": {"class", "data-size"}, "h4": {"class", "data-size"}, "h5": {"class", "data-size"}, "h6": {"class", "data-size"},
	"p": {"class", "dir"}, "br": nil, "hr": {"class"}, "em": nil, "strong": nil,
	"ul": {"class"}, "ol": {"class", "start"}, "li": nil, "blockquote": {"class"},
	"pre": {"class", "dir", "role", "tabindex", "aria-label"}, "code": {"class", "dir", "translate"},
	"table": nil, "thead": nil, "tbody": nil, "tr": nil, "th": {"scope", "data-align"}, "td": {"data-align"},
	"a": {"class", "href", "title"},
}

// checkMarkdown fails when a browser would read got as anything but the
// elements Markdown writes, nested as it writes them.
func checkMarkdown(t testing.TB, s, got string) {
	t.Helper()
	brief := func(s string) string { return fmt.Sprintf("%.300q", s) }
	if strings.Contains(strings.ToLower(got), "<script") {
		t.Fatalf("%s: a script in %s", brief(s), brief(got))
	}
	// The tags as written close in order...
	var open []string
	starts := 0
	z := nethtml.NewTokenizer(strings.NewReader(got))
	for tt := z.Next(); tt != nethtml.ErrorToken; tt = z.Next() {
		tok := z.Token()
		switch tt {
		case nethtml.StartTagToken:
			starts++
			allowed, ok := markdownTags[tok.Data]
			if !ok {
				t.Fatalf("%s: a <%s> in %s", brief(s), tok.Data, brief(got))
			}
			for _, a := range tok.Attr {
				if !slices.Contains(allowed, a.Key) {
					t.Fatalf("%s: %s on <%s> in %s", brief(s), a.Key, tok.Data, brief(got))
				}
				if a.Key == "href" && links.Href(ui.URL(a.Val)) == "" {
					t.Fatalf("%s: a link to %q", brief(s), a.Val)
				}
			}
			if tok.Data == "a" && slices.Contains(open, "a") {
				t.Fatalf("%s: a link in a link: %s", brief(s), brief(got))
			}
			if tok.Data != "br" && tok.Data != "hr" {
				open = append(open, tok.Data)
			}
		case nethtml.EndTagToken:
			if len(open) == 0 || open[len(open)-1] != tok.Data {
				t.Fatalf("%s: </%s> closes %v in %s", brief(s), tok.Data, open, brief(got))
			}
			open = open[:len(open)-1]
		case nethtml.TextToken:
		default:
			t.Fatalf("%s: %v in %s", brief(s), tok, brief(got))
		}
	}
	if len(open) > 0 {
		t.Fatalf("%s: %v left open in %s", brief(s), open, brief(got))
	}
	// ...and a browser moves, adds and drops none of them.
	nodes, err := nethtml.ParseFragment(strings.NewReader(got), &nethtml.Node{Type: nethtml.ElementNode, Data: "body", DataAtom: atom.Body})
	if err != nil {
		t.Fatalf("%s: %v", brief(s), err)
	}
	parsed := 0
	for _, n := range nodes {
		if n.Type == nethtml.ElementNode {
			parsed++
		}
		for d := range n.Descendants() {
			if d.Type == nethtml.ElementNode {
				parsed++
			}
		}
	}
	if parsed != starts {
		t.Fatalf("%s: %d elements written, %d read: %s", brief(s), starts, parsed, brief(got))
	}
}

func FuzzMarkdown(f *testing.F) {
	for _, s := range []string{
		"# a\n\nb *c* **d** `e`\n\n- f\n  1. g\n\n> h\n\n---\n", "|a|b|\n|:-|-:|\n|`\\|`|<b>|\n",
		"[a](javascript:b) ![c](data:d) [![e](f)](g) <h:i> <j@k.l>", "[a]: /b 'c'\n\n[a][] ![a]",
		"<script>\nalert(1)\n</script>", "<div onclick=a>\n\n</div>\n<!-- b", "```\n<a>\n", "\ta\n\n> \tb\n> ```\n",
		"&lt;script&gt; &#60;script> \\<script>", "***a** b* _c __d_ e__", "[a [b](c)](d) ![e [f](g)](h)",
		"1. a\n\n   ```\n   b\n   ```\n2) c", "a\n===\nb  \nc\\\nd", "\x00\xff\r\n\r",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		checkMarkdown(t, s, inMarkdown(t, s))
	})
}

// TestMarkdownHostile: a text made to cost much costs little, and what it
// writes stays within reach of what was sent.
func TestMarkdownHostile(t *testing.T) {
	const n = 10_000 // a hundred thousand bytes and more of most
	r := strings.Repeat
	for name, s := range map[string]string{
		"quotes":                     r(">", n) + "a",
		"quotes, then lines":         r("> ", n) + "a\n" + r("a\n", n),
		"lists":                      r("- ", n) + "a",
		"lists, then blank lines":    r("- ", n) + "a" + r("\n", n) + "b",
		"numbered lists":             r("1. ", n) + "a",
		"quotes and lists":           r("> - ", n) + "a",
		"open brackets":              r("[", n),
		"brackets":                   r("[", n) + "a" + r("]", n),
		"brackets and an address":    r("[", n) + "a" + r("](b)", n),
		"images in images":           r("![", n) + "a" + r("](b)", n),
		"links never closed":         r("[a](", n),
		"addresses never closed":     r("[a](<b", n),
		"titles never closed":        r("[a](b (\n", n) + r("a\n", n),
		"titles closed by the next":  r(`[a](b "`, n),
		"links over many lines":      r("[a](\n", n),
		"titles closed a line later": r("[a](b\n\"", n),
		"definitions":                r("[a]: /b\n", n),
		"cells with pipes":           "|a|\n|-|\n" + r("|`\\|`|\n", n),
		"emphasis in emphasis":       r("*a **b ", n) + r("c** d* ", n),
		"emphasis closed by another": r("_a*", n),
		"stars":                      r("*", n) + "a" + r("*", n),
		"stars never closed":         r("*a _b ", n),
		"backticks":                  r("a`b``", n),
		"backticks never closed":     runs("`", 400),
		"a tag never closed":         "<a b='" + r("a\n", n),
		"tags in each other's value": r("<a b='", n),
		"comments over many lines":   r("a <!--\n", n),
		"instructions never closed":  r("a <?\n", n),
		"CDATA never closed":         r("a <![CDATA[\n", n),
		"declarations never closed":  r("a <!A \n", n),
		"comments never closed":      "a " + r("<!--", n),
		"entities":                   r("&", n) + r("&a", n),
		"backslashes":                r("\\", n),
		"a wide table of short rows": r("a|", n) + "b\n" + r("-|", n) + "-\n" + r("a\n", n),
		"a long table":               "a|b\n-|-\n" + r("a|b\n", n),
		"a long address, reused":     "[a]: /" + r("b", 2000) + "\n\n" + r("[a]\n\n", n),
		"a very long address":        "[a]: /" + r("b", 50*n) + "\n\n" + r("[a]", n),
		"headings":                   r("# a\n", n),
		"paragraphs":                 r("a\n\n", n),
		"lines":                      r("a\n", n),
	} {
		t.Run(name, func(t *testing.T) {
			start := time.Now()
			got := inMarkdown(t, s)
			// Far above what it takes (milliseconds), far below what the
			// square of n takes.
			if d := time.Since(start); d > 5*time.Second {
				t.Errorf("%d bytes took %s", len(s), d)
			}
			if most := 60*len(s) + 10_000; len(got) > most {
				t.Errorf("%d bytes wrote %d", len(s), len(got))
			}
			checkMarkdown(t, s, got)
		})
	}
	// What is past the limits is still there to read.
	if got := inMarkdown(t, r("> ", 40)+"a"); !strings.Contains(got, inP+r("&gt; ", 8)+"a</p>") {
		t.Errorf("quotes past the limit: %s", got)
	}
	if got := inMarkdown(t, r("a|", 100)+"\n"+r("-|", 100)+"\n"+r("last\n", 100)); strings.Contains(got, "<table") || strings.Count(got, "last") != 100 {
		t.Errorf("a table of missing cells: %s", got)
	}
	wide := r("a|", 100) + "\n" + r("-|", 100) + "\n" + r(r("b|", 100)+"\n", 100)
	if got := inMarkdown(t, wide); strings.Count(got, "<td>") != 100*100 {
		t.Errorf("a full table of 100 by 100 has %d cells", strings.Count(got, "<td>"))
	}
	if got := inMarkdown(t, r("[a](/b) ", 1000)); strings.Count(got, "<a") != 512 || strings.Count(got, "[a](/b)") != 1000-512 {
		t.Errorf("1000 links in a paragraph: %d", strings.Count(got, "<a"))
	}
	// An address of 2048 bytes is a link's, and a longer one isn't, however
	// it is written.
	for name, link := range map[string]func(addr string) string{
		"inline":   func(a string) string { return "[WORDS](" + a + ")" },
		"titled":   func(a string) string { return "[WORDS](" + a + ` "b")` },
		"image":    func(a string) string { return "![WORDS](" + a + ")" },
		"defined":  func(a string) string { return "[WORDS]\n\n[words]: " + a },
		"brackets": func(a string) string { return "<" + a + ">" },
	} {
		addr := "https://shop.example/"
		addr += r("b", 2048-len(addr))
		if got := inMarkdown(t, link(addr)); !strings.Contains(got, `href="`+addr+`"`) {
			t.Errorf("%s: an address of 2048 bytes is no link", name)
		}
		if got := inMarkdown(t, link(addr+"b")); strings.Contains(got, "<a") || !strings.Contains(got, "WORDS") && !strings.Contains(got, "&lt;"+addr+"b&gt;") {
			t.Errorf("%s: an address of 2049 bytes is a link, or its words are gone", name)
		}
	}
}

// runs are runs of 1 to n of s, each of its own length, so none closes
// another.
func runs(s string, n int) string {
	var b strings.Builder
	for i := range n {
		b.WriteString("a " + strings.Repeat(s, i+1) + " ")
	}
	return b.String()
}

func BenchmarkMarkdown(b *testing.B) {
	s := strings.Repeat("## Orders\n\nEvery `request` is **one** [link](/a).\n\n- a\n- b\n\n|a|b|\n|-|-|\n|1|2|\n\n", 100)
	b.SetBytes(int64(len(s)))
	for b.Loop() {
		inMarkdown(b, s)
	}
}
