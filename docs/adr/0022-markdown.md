# ADR 0022: Markdown is read by goldmark and written by ui

| | |
|---|---|
| Status | Accepted |
| Date | 2026-12-22 |
| Roadmap item | Amendment A21 |
| Deciders | epistemer approved `elements.Markdown`; the parser, its limits and the markup by Claude |

## Context

An app keeps a document as data, written in Markdown by the people who
maintain it: headings, tables, code. Under A17 a page holds no HTML, so the
app can't render it itself, and `elements.Prose` shows its stars and pipes as
typed.

The text is data. It may come from anyone who can fill in a form, so no part
of it may become markup of its own choosing, and it may not be able to stall
the page.

## Options

### Who reads it

1. **A parser of our own**, for a small part of Markdown. No dependency. But
   writers expect Markdown, not a part of it: emphasis, nested lists and
   links have rules that take a specification of 652 examples to pin down,
   and goldmark's parser for them is over 4,000 lines. A smaller one would
   differ from every preview its writers use, and each difference would be a
   bug report.
2. **`github.com/yuin/goldmark`** (chosen). CommonMark compliant, MIT, no
   dependencies of its own, maintained, and the parser of Hugo and many
   others. The parser and the renderer are apart, so ui can take one without
   the other.
3. **goldmark in a nested module** (`ui/markdown`), as `ui/palette` is, so
   that an app that shows no Markdown doesn't get it in its go.mod. The cost
   is a second module to tag and to keep in step, and the element would be
   the only one outside `elements`, away from the helpers and the stylesheet
   it shares. `palette` and `themeschema` are modules because they need
   handlers and cfgx, which bring dependencies and choices of their own.
   goldmark brings neither.

### Who writes it

1. **goldmark's renderer**, with options. It leaves raw HTML out
   (`<!-- raw HTML omitted -->`) or passes it through, where we want it
   shown. It checks addresses against a list of bad schemes, where ui keeps a
   list of good ones. It writes `<img>` and inline styles, and gives an
   element attributes the text names if that option is ever turned on.
2. **goldmark's renderer, then a sanitizer.** A second dependency, which
   parses again what we just wrote.
3. **A walk of our own over the parsed tree** (chosen), about 300 lines.
   Every tag and attribute is a constant in one file, every other byte is
   escaped, and addresses pass the check that `ui.Link` addresses do.

## Decision

goldmark in ui's root module, for the parsing alone, and ui's own walk for
the HTML, as [markdown-interface.md](../markdown-interface.md) says.

**What an app pays.** Measured with a program that renders one element,
linux/amd64, Go 1.27.5, `-trimpath -ldflags="-s -w"`:

| The program | Size | More |
|---|---|---|
| renders `Prose`, before this change | 6,127,879 bytes | |
| renders `Prose`, goldmark linked in | 6,226,183 bytes | 96 KiB |
| renders `Markdown` | 7,434,503 bytes | 1.25 MiB |

The linker leaves out most of goldmark when an app never calls `Markdown`.
What stays is its packages' own variables, which run at start: making ui's
parser on first use changed nothing. Every app gets one more line in its
go.mod and go.sum.

**Hostile texts.** goldmark reads ordinary text in linear time, but not every
text. Before the limits, 32 KB of `- - - ` and blank lines took 8 seconds,
64 KB of `_a*_a*` took 6, a megabyte of links over many lines took 40, and
10 KB of a wide table with short rows allocated 430 MB, since each row is
filled up to the head's columns; twice the text takes four times as much. ui
wraps goldmark's own
block, link, emphasis and table parsers, through their public interfaces,
with the limits of markdown-interface.md §4. With them, a megabyte of each
shape we tried takes under a second. The walk itself keeps its own stack, so
nesting doesn't grow the goroutine's.

## Consequences

- ui's root module gains one dependency, which adds none of its own.
- A new goldmark is a change to review: run its CommonMark examples through
  `Markdown`, look for new node kinds (they show as typed until the walk
  knows them), and run `FuzzMarkdown` and `TestMarkdownHostile`.
- The limits depend on goldmark's parser interfaces. If one is fixed there,
  its limit can go.
- No syntax colours in code. They would need a highlighter, which is a far
  larger dependency.
- A text is parsed each time it is rendered: about 1.7 ms for 8 KB. A page
  with a very long one can cache what it renders.
