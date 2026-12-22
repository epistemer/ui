# Text in Markdown (amendment A21)

Amendment A21, approved by epistemer on 2026-12-22, additive.
[ADR 0022](adr/0022-markdown.md) has the reasons for the parser.

```go
func Markdown(text string) MarkdownSpec

func (m MarkdownSpec) Lang(code string) MarkdownSpec
func (m MarkdownSpec) Attrs(a templ.Attributes) MarkdownSpec
```

```templ
@elements.Markdown(api.Document).Lang(api.Language)
```

## 1. When

For a text kept as data whose writer means the markup, such as an API's
document. A text whose writer means none (terms, a message, a note) is a
`Prose`: there a star is a star, and every line break stays. The page's own
words are a `Paragraph`.

`Lang` and `Attrs` are `Prose`'s: `lang`, and `dir` from the app's locale of
that language, or `dir="auto"`, and no `lang` for a code that
isn't a language tag. `Attrs` can't change either. A text with
nothing to show writes nothing.

## 2. What is shown, and how

| In the text | On the page |
|---|---|
| `#` to `######`, or a line underlined with `=` or `-` | a heading one level down, `<h2>` to `<h6>`, since the page has its own `<h1>`. No id: two texts on one page would clash. |
| A paragraph | `<p class="ui-paragraph">` |
| A line break in a paragraph | a space, as CommonMark says. Two spaces or a backslash before it make a `<br>`. The line ends that only Unicode has (`U+2028`) are a space too, anywhere, a table's cell included. |
| `*a*`, `**a**` | `<em>`, `<strong>` |
| `- a`, `1. a`, nested | `<ul>`, `<ol>` (with its first number), `<li>` |
| `> a` | `<blockquote>` |
| `***` | `<hr class="ui-separator">` |
| `` `a` `` | `<code>`, `dir="ltr"` and `translate="no"` |
| A code block, fenced or indented | `<pre>` around such a `<code>`, scrolling sideways inside itself. The word after the fence (`json`) does nothing. |
| A table | a `<table>` that scrolls sideways inside itself. Heads have `scope="col"`; a head with no words is a plain cell. `:-:` and `-:` are `data-align="center"` and `"end"`; left is the start, which needs no attribute. |
| `[a](/b "c")`, `[a]` with `[a]: /b`, `<https://…>`, `<me@…>` | `<a class="ui-link">`, in the same tab. The words of a link that has none are its address. |
| `![a](/b.png)` | a link to the picture, with its alternative text as the words. A picture would make the reader's browser call another site. In a link, the words alone. |
| `&copy;`, `\*` | the character |
| HTML, comments and `<soap:Envelope>` too | the text as typed. A block of it keeps its lines. |

A link is its words alone when its address is one `ui.Link` refuses
(`javascript:`, `data:`, `vbscript:` and any scheme but http, https, mailto,
tel and ftp), when it has none, and when it is a `#section` of the text,
which no heading answers to. A relative address is relative to the page that
shows the text, so a document says `/shop/orders`, not `orders`.

Not read as markup: task lists, footnotes, strikethrough, and an address
without brackets around it. They show as typed. A definition (`[a]: /b`)
shows only where it is used.

A kind of Markdown a later parser may bring, and `Markdown` doesn't know,
shows as typed too.

## 3. Reached by keyboard

A code block and a table each take the focus, so that a reader with no mouse
can scroll them. Each is a named `group`, not a `region` as a `tables.Table`'s
is: a document with thirty samples would give a screen reader thirty
landmarks. Their names are numbered through the text, in the page's language:

| Key | English |
|---|---|
| `ui.elements.markdown.code` | Code %d |
| `ui.elements.markdown.table` | Table %d |

## 4. Limits

A text may come from anyone, so what it costs grows with its length and no
faster. Past these, it shows as typed:

| | At most |
|---|---|
| Quotes and lists in each other | 32. Emphasis too; deeper words show without theirs. |
| A link's address | 2048 bytes. A longer one in a definition (`[a]: /b`) leaves the link's words. |
| Marks of links (`[`, `![`, `]`) in one paragraph, heading or cell; and marks of emphasis | 1024 of each |
| Lines of definitions in a row | 2048 |
| Cells of a table with more cells than bytes | 1000 |

Addresses defined once and used by many links may add up to the text's own
length, or 100 KiB if that is more; links after that are their words. There
is no limit on the text's length: the form that takes it sets one, with
`rule.MaxLen`.

## 5. Tests

`catalogtest` renders the story `elements/markdown`: a text with everything
above, and one written right to left. `FuzzMarkdown` holds the output to the
elements and attributes of §2, and to the tree a browser reads from it.
