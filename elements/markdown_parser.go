package elements

import (
	"bytes"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmtext "github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// What Markdown reads: goldmark's CommonMark parser and its tables, with
// limits. Without them a hostile text of a megabyte takes minutes, or
// gigabytes; no text written to be read comes near them. What is past one
// shows as typed.
const (
	// maxNesting is how deep quotes and lists go, and emphasis, whose words
	// alone show past it.
	maxNesting = 32
	// maxAddress is how long a link's address may be, in bytes. goldmark
	// reads to the line's end after each "](".
	maxAddress = 2048
	// maxMarks is how many marks of links ("[", "![", "]"), and how many of
	// emphasis, one paragraph, heading or cell may have. goldmark compares
	// them with each other.
	maxMarks = 1024
	// maxDefinitions is how many lines a run of link definitions may have.
	maxDefinitions = 2048
	// sparseCells is how many cells a table may have when most of them
	// aren't in the text: a short row is filled up to the head's columns.
	sparseCells = 1000
)

var markdownParser = parser.NewParser(
	parser.WithBlockParsers(
		util.Prioritized(parser.NewSetextHeadingParser(), 100),
		util.Prioritized(parser.NewThematicBreakParser(), 200),
		util.Prioritized(nestedParser{parser.NewListParser()}, 300),
		util.Prioritized(parser.NewListItemParser(), 400),
		util.Prioritized(parser.NewCodeBlockParser(), 500),
		util.Prioritized(parser.NewATXHeadingParser(), 600),
		util.Prioritized(parser.NewFencedCodeBlockParser(), 700),
		util.Prioritized(nestedParser{parser.NewBlockquoteParser()}, 800),
		util.Prioritized(parser.NewHTMLBlockParser(), 900),
		util.Prioritized(parser.NewParagraphParser(), 1000),
	),
	parser.WithInlineParsers(
		util.Prioritized(parser.NewCodeSpanParser(), 100),
		util.Prioritized(markParser{parser.NewLinkParser(), parser.NewContextKey()}, 200),
		util.Prioritized(parser.NewAutoLinkParser(), 300),
		util.Prioritized(parser.NewRawHTMLParser(), 400),
		util.Prioritized(markParser{parser.NewEmphasisParser(), parser.NewContextKey()}, 500),
	),
	parser.WithParagraphTransformers(
		util.Prioritized(definitionTransformer{parser.LinkReferenceParagraphTransformer}, 100),
		util.Prioritized(tableTransformer{extension.NewTableParagraphTransformer()}, 200),
	),
)

// nestedParser opens a list or a quote only down to maxNesting.
type nestedParser struct{ parser.BlockParser }

func (p nestedParser) Open(parent ast.Node, r gmtext.Reader, pc parser.Context) (ast.Node, parser.State) {
	depth := 0
	for n := parent; n != nil; n = n.Parent() {
		switch n.(type) {
		case *ast.List, *ast.Blockquote:
			depth++
		}
	}
	// A list's own parser sees the list's next items too, and opens
	// nothing for them.
	if _, item := parent.(*ast.List); depth >= maxNesting && !item {
		return nil, parser.NoChildren
	}
	return p.BlockParser.Open(parent, r, pc)
}

// markParser reads at most maxMarks marks in a block, and a link's address
// from the next maxAddress bytes. count holds how many it has read.
type markParser struct {
	parser.InlineParser
	count parser.ContextKey
}

func (p markParser) Parse(parent ast.Node, block gmtext.Reader, pc parser.Context) ast.Node {
	n, _ := pc.Get(p.count).(int)
	if n >= maxMarks {
		return nil
	}
	pc.Set(p.count, n+1)
	return p.InlineParser.Parse(parent, shortReader{block}, pc)
}

// CloseBlock is the inline parser's own, which embedding its interface
// hides.
func (p markParser) CloseBlock(parent ast.Node, block gmtext.Reader, pc parser.Context) {
	pc.Set(p.count, nil)
	if c, ok := p.InlineParser.(parser.CloseBlocker); ok {
		c.CloseBlock(parent, block, pc)
	}
}

type shortReader struct{ gmtext.Reader }

func (r shortReader) PeekLine() ([]byte, gmtext.Segment) {
	line, seg := r.Reader.PeekLine()
	return line[:min(len(line), maxAddress)], seg
}

// definitionTransformer reads the link definitions a paragraph starts with,
// when it has at most maxDefinitions lines.
type definitionTransformer struct{ parser.ParagraphTransformer }

func (t definitionTransformer) Transform(p *ast.Paragraph, r gmtext.Reader, pc parser.Context) {
	if p.Lines().Len() <= maxDefinitions {
		t.ParagraphTransformer.Transform(p, r, pc)
	}
}

// tableTransformer leaves alone a table that is nearly all missing cells.
type tableTransformer struct{ parser.ParagraphTransformer }

func (t tableTransformer) Transform(p *ast.Paragraph, r gmtext.Reader, pc parser.Context) {
	lines, size, columns := p.Lines(), 0, 0
	for i := range lines.Len() {
		s := lines.At(i)
		line := s.Value(r.Source())
		size += len(line)
		if len(bytes.Trim(line, "|-: \t\n")) == 0 { // the line under the head
			columns = max(columns, bytes.Count(line, []byte("|"))+1)
		}
	}
	if cells := columns * lines.Len(); cells > sparseCells && cells > size {
		return
	}
	t.ParagraphTransformer.Transform(p, r, pc)
}
