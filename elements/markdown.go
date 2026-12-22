package elements

import (
	"bytes"
	"context"
	"html"
	"io"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
	gmtext "github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/internal/links"
)

// MarkdownSpec is a text somebody wrote in Markdown (amendment A21,
// markdown-interface.md).
type MarkdownSpec struct {
	text  string
	code  string
	attrs templ.Attributes
}

// Markdown renders a text kept as data and written in Markdown, such as an
// API's document: headings, paragraphs, lists, tables, bold, italic, code,
// quotes, rules and links.
//
//	@elements.Markdown(api.Document).Lang(api.Language)
//
// HTML in the text is shown as typed, never read as markup. The page has
// its own <h1>, so # is an <h2>, ## an <h3> and so on. A link to an address
// ui.Link refuses, or to a #section (headings have no ids), is its text
// alone. An image is a link to it. A line break in a paragraph is a space,
// as in all Markdown; two spaces or a backslash before it keep it.
//
// A text whose writer means no markup is a Prose, which keeps every line
// break. A text with nothing to show renders nothing.
func Markdown(text string) MarkdownSpec { return MarkdownSpec{text: text} }

// Lang is the language the text is written in, as the record keeps it
// ("ar"), which need not be the page's. It sets lang and dir as Prose's
// does. Code reads left to right in any language.
func (m MarkdownSpec) Lang(code string) MarkdownSpec { m.code = code; return m }

// Attrs adds attributes to the <div> around the text, merged as Merge does;
// it keeps lang and dir.
func (m MarkdownSpec) Attrs(a templ.Attributes) MarkdownSpec {
	m.attrs = Merge(m.attrs, nil, a)
	return m
}

func (m MarkdownSpec) Render(ctx context.Context, w io.Writer) error {
	src := []byte(cleanText.Replace(strings.ToValidUTF8(m.text, "\uFFFD")))
	body := markdownHTML(ctx, markdownParser.Parse(gmtext.NewReader(src)), src)
	if body == "" {
		return nil
	}
	return markdown(Merge(langAttrs(ctx, "ui-markdown", m.code), []string{"lang", "dir"}, m.attrs), templ.Raw(body)).Render(ctx, w)
}

// cleanText gives a text CommonMark's line ends, and its rule for the null
// character. To CommonMark the line ends that only Unicode has are part of
// their line, and a browser draws nothing for them, so that the words on
// both sides would run together. Each is a space, as a line break in a
// paragraph is.
var cleanText = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\x00", "\uFFFD",
	"\v", " ", "\u0085", " ", "\u2028", " ", "\u2029", " ")

// markdownWriter writes a parsed text's HTML. Every tag and attribute name
// in it is a constant of this file, and every other byte goes through show
// or attr, which escape.
type markdownWriter struct {
	ctx context.Context
	src []byte
	b   strings.Builder

	shown         int  // how many times show wrote something to read
	inLink        bool // an <a> is open, and HTML allows no other inside
	inCell        bool // a table's cell is open, where \| is a |
	emphasis      int  // how many <em> and <strong> are open
	reused        int  // how many more bytes reused link addresses may take
	codes, tables int
}

// opened is a node whose children are being written, and what its end needs.
type opened struct {
	node     ast.Node
	end      string
	emphasis bool
	link     bool
	addr     string // a link's, shown when its text has nothing to read
	shown    int    // markdownWriter.shown at its start
}

// markdownHTML walks doc with a stack of its own, so that nesting never
// grows the goroutine's.
func markdownHTML(ctx context.Context, doc ast.Node, src []byte) string {
	w := &markdownWriter{ctx: ctx, src: src, reused: max(len(src), 100<<10)}
	var open []opened
	for n := doc.FirstChild(); n != nil; {
		o, into := w.enter(n)
		o.node = n
		open = append(open, o)
		if c := n.FirstChild(); into && c != nil {
			n = c
			continue
		}
		for n = nil; n == nil && len(open) > 0; {
			o, open = open[len(open)-1], open[:len(open)-1]
			w.leave(o)
			n = o.node.NextSibling()
		}
	}
	return w.b.String()
}

// enter writes what comes before n's children, and says whether they are
// to be written.
func (w *markdownWriter) enter(n ast.Node) (o opened, into bool) {
	switch n := n.(type) {
	case *ast.Heading:
		if n.FirstChild() == nil {
			return o, false
		}
		tag := "h" + strconv.Itoa(min(n.Level+1, 6))
		w.b.WriteString("<" + tag + ` class="ui-heading"`)
		if n.Level > 1 {
			w.b.WriteString(` data-size="` + string(Small) + `"`)
		}
		w.b.WriteString(">")
		o.end = "</" + tag + ">"
	case *ast.Paragraph:
		w.b.WriteString(`<p class="ui-paragraph">`)
		o.end = "</p>"
	case *ast.TextBlock: // a tight list's text, without a paragraph
	case *ast.ThematicBreak:
		w.b.WriteString(`<hr class="ui-separator">`)
	case *ast.Blockquote:
		w.b.WriteString(`<blockquote class="ui-markdown-quote">`)
		o.end = "</blockquote>"
	case *ast.List:
		if !n.IsOrdered() {
			w.b.WriteString(`<ul class="ui-markdown-list">`)
			o.end = "</ul>"
			break
		}
		w.b.WriteString(`<ol class="ui-markdown-list"`)
		if n.Start != 1 {
			w.b.WriteString(` start="` + strconv.Itoa(n.Start) + `"`)
		}
		w.b.WriteString(">")
		o.end = "</ol>"
	case *ast.ListItem:
		w.b.WriteString("<li>")
		o.end = "</li>"
	case *ast.FencedCodeBlock:
		w.codeBlock(n.Lines())
		return o, false
	case *ast.CodeBlock:
		w.codeBlock(n.Lines())
		return o, false
	case *ast.HTMLBlock:
		s := n.Lines().Value(w.src)
		if n.HasClosure() {
			s = append(s, n.ClosureLine.Value(w.src)...)
		}
		w.sourceBlock(string(s))
		return o, false
	case *ast.LinkReferenceDefinition: // [a]: /b shows where it is used
		return o, false

	case *extast.Table:
		w.tables++
		w.b.WriteString(`<div class="ui-markdown-table" role="group" tabindex="0"`)
		w.attr("aria-label", markdownTable.T(w.ctx, w.tables))
		w.b.WriteString("><table>")
		o.end = "</table></div>"
	case *extast.TableHeader:
		w.b.WriteString("<thead><tr>")
		o.end = "</tr></thead>"
		if n.NextSibling() != nil {
			o.end += "<tbody>"
		}
	case *extast.TableRow:
		w.b.WriteString("<tr>")
		o.end = "</tr>"
		if n.NextSibling() == nil {
			o.end += "</tbody>"
		}
	case *extast.TableCell:
		w.inCell = true
		// A column without a name, often the first, has no header cell.
		tag, scope := "td", ""
		if _, head := n.Parent().(*extast.TableHeader); head && n.FirstChild() != nil {
			tag, scope = "th", ` scope="col"`
		}
		w.b.WriteString("<" + tag + scope)
		switch n.Alignment {
		case extast.AlignCenter:
			w.b.WriteString(` data-align="center"`)
		case extast.AlignRight:
			w.b.WriteString(` data-align="end"`)
		}
		w.b.WriteString(">")
		o.end = "</" + tag + ">"

	case *ast.Text:
		s := n.Segment.Value(w.src)
		if n.IsRaw() {
			w.show(string(s))
		} else {
			w.show(unescape(s))
		}
		if n.HardLineBreak() {
			w.b.WriteString("<br>")
		} else if n.SoftLineBreak() {
			w.b.WriteString(" ")
		}
	case *ast.CodeSpan:
		w.b.WriteString(`<code class="ui-markdown-inline-code" dir="ltr" translate="no">`)
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			if t, ok := c.(*ast.Text); ok {
				w.show(strings.ReplaceAll(w.raw(t.Segment.Value(w.src)), "\n", " "))
			}
		}
		w.b.WriteString("</code>")
		return o, false
	case *ast.Emphasis:
		if w.emphasis >= maxNesting {
			return o, true
		}
		tag := "em"
		if n.Level == 2 {
			tag = "strong"
		}
		w.emphasis++
		o.emphasis = true
		w.b.WriteString("<" + tag + ">")
		o.end = "</" + tag + ">"
	case *ast.Link:
		w.link(&o, n.Destination, n.Title, n.Reference != nil)
	case *ast.Image:
		w.link(&o, n.Destination, n.Title, n.Reference != nil)
	case *ast.AutoLink:
		label := string(n.Label(w.src))
		addr := string(n.URL(w.src))
		if n.AutoLinkType == ast.AutoLinkEmail {
			addr = "mailto:" + addr
		}
		if len(addr) > maxAddress || !w.openLink(&o, string(util.URLEscape([]byte(addr), false)), "") {
			label = "<" + label + ">" // <soap:Envelope> is no address
		}
		w.show(label)
	case *ast.String:
		w.show(string(n.Value))
	case *ast.RawHTML:
		w.show(w.raw(n.Segments.Value(w.src)))

	default:
		s := nodeSource(n, w.src)
		if n.Type() == ast.TypeInline {
			w.show(s)
		} else {
			w.sourceBlock(s)
		}
		return o, false
	}
	return o, true
}

// leave writes what comes after a node's children.
func (w *markdownWriter) leave(o opened) {
	if o.addr != "" && w.shown == o.shown {
		w.show(o.addr)
	}
	w.b.WriteString(o.end)
	if o.link {
		w.inLink = false
	}
	if o.emphasis {
		w.emphasis--
	}
	if o.node.Kind() == extast.KindTableCell {
		w.inCell = false
	}
}

// raw is s, where only a table's own escape means something: a code span or
// HTML in a cell writes | as \|.
func (w *markdownWriter) raw(s []byte) string {
	if w.inCell {
		return strings.ReplaceAll(string(s), `\|`, "|")
	}
	return string(s)
}

// link opens a link or an image, whose text or alternative text are its
// children.
func (w *markdownWriter) link(o *opened, dest, title []byte, reused bool) {
	if len(dest) > maxAddress { // a definition's, which markParser doesn't see
		return
	}
	if reused {
		// A long address defined once and used by many short links could
		// make a page of any size.
		if w.reused -= len(dest) + len(title); w.reused < 0 {
			return
		}
	}
	addr := unescape(dest)
	if w.openLink(o, string(util.URLEscape([]byte(addr), false)), unescape(title)) {
		o.addr = addr
	}
}

// openLink opens an <a> to addr, unless one is open, or addr is refused or
// leads nowhere.
func (w *markdownWriter) openLink(o *opened, addr, title string) bool {
	href := links.Href(ui.URL(addr))
	if w.inLink || href == "" || strings.HasPrefix(string(href), "#") {
		return false
	}
	w.b.WriteString(`<a class="ui-link"`)
	w.attr("href", string(href))
	if title != "" {
		w.attr("title", title)
	}
	w.b.WriteString(">")
	w.inLink, o.link, o.end, o.shown = true, true, "</a>", w.shown
	return true
}

func (w *markdownWriter) codeBlock(lines *gmtext.Segments) {
	s := strings.TrimSuffix(string(lines.Value(w.src)), "\n")
	if strings.TrimSpace(s) == "" {
		return
	}
	w.codes++
	w.b.WriteString(`<pre class="ui-markdown-code" dir="ltr" role="group" tabindex="0"`)
	w.attr("aria-label", markdownCode.T(w.ctx, w.codes))
	w.b.WriteString(`><code translate="no">`)
	w.show(s)
	w.b.WriteString("</code></pre>")
}

// sourceBlock shows lines as they were typed.
func (w *markdownWriter) sourceBlock(s string) {
	if strings.TrimSpace(s) == "" {
		return
	}
	w.b.WriteString(`<p class="ui-paragraph ui-markdown-source" dir="auto">`)
	w.show(strings.TrimRight(s, "\n"))
	w.b.WriteString("</p>")
}

func (w *markdownWriter) show(s string) {
	if strings.TrimSpace(s) != "" {
		w.shown++
	}
	w.b.WriteString(html.EscapeString(s))
}

func (w *markdownWriter) attr(name, value string) {
	w.b.WriteString(" " + name + `="` + html.EscapeString(value) + `"`)
}

// unescape reads s as Markdown's text: a backslash before a punctuation
// mark goes, and an entity (&copy;, &#169;) is its character. It reads each
// byte once, so \&amp; stays &amp;.
func unescape(s []byte) string {
	var b strings.Builder
	from := 0
	for i := 0; i < len(s); {
		switch s[i] {
		case '\\':
			if i+1 < len(s) && util.IsPunct(s[i+1]) {
				b.Write(s[from:i])
				from = i + 1
				i++
			}
			i++
		case '&':
			chars, size := entity(s[i:])
			if size > 0 {
				b.Write(s[from:i])
				b.WriteString(chars)
				from = i + size
			}
			i += max(size, 1)
		default:
			i++
		}
	}
	if from == 0 {
		return string(s)
	}
	b.Write(s[from:])
	return b.String()
}

// entity is the characters of the entity s starts with, and its length in
// s, or 0 when s starts with none.
func entity(s []byte) (string, int) {
	const longest = 40 // &CounterClockwiseContourIntegral; is 33
	end := bytes.IndexByte(s[:min(len(s), longest)], ';')
	if end < 2 {
		return "", 0
	}
	name := string(s[1:end])
	if name[0] != '#' {
		if e, ok := util.LookUpHTML5EntityByName(name); ok {
			return string(e.Characters), end + 1
		}
		return "", 0
	}
	digits, base, most := name[1:], 10, 7
	if digits != "" && (digits[0] == 'x' || digits[0] == 'X') {
		digits, base, most = digits[1:], 16, 6
	}
	if len(digits) > most {
		return "", 0
	}
	v, err := strconv.ParseUint(digits, base, 32)
	if err != nil {
		return "", 0
	}
	return string(util.ToValidRune(rune(v))), end + 1
}

// nodeSource is what was typed for a node this package doesn't know: its
// lines, or else the text from its start to what follows it.
func nodeSource(n ast.Node, src []byte) string {
	block := n.Type() != ast.TypeInline
	if block && n.Lines().Len() > 0 {
		return string(n.Lines().Value(src))
	}
	start := n.Pos()
	if start < 0 || start > len(src) {
		return ""
	}
	end := len(src)
	for p := n; p != nil; p = p.Parent() {
		if !block && p.Type() != ast.TypeInline {
			if l := p.Lines(); l.Len() > 0 {
				last := l.At(l.Len() - 1)
				end = last.Stop
			}
			break
		}
		if next := p.NextSibling(); next != nil && next.Pos() >= start {
			end = next.Pos()
			break
		}
	}
	return string(src[start:max(start, end)])
}
