package constellation

import (
	"slices"
	"sort"
	"strings"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/text"
	"github.com/yuin/goldmark/v2/util"
)

type sourceSpan struct {
	start, end int
}

type headingPosition struct {
	start int
	level int
	title sourceSpan
	line  Heading
}

type markdownStructure struct {
	code     []sourceSpan
	headings []headingPosition
	items    []sourceSpan
}

func parseMarkdown(source string) markdownStructure {
	fences := &fenceEndRecorder{BlockParser: parser.NewFencedCodeBlockParser(), ends: map[ast.Node]int{}}
	items := &listEndRecorder{BlockParser: parser.NewListItemParser(), source: source, ends: map[ast.Node]int{}}
	p := parser.New(parser.WithBlockParsers(
		// run the recorders just ahead of the corresponding goldmark parsers.
		util.Prioritized[parser.BlockParser](items, 399),
		util.Prioritized[parser.BlockParser](fences, 699),
	))
	root := p.ParseStringSource(source)
	lineStarts := []int{0}
	for i := range len(source) {
		if source[i] == '\n' {
			lineStarts = append(lineStarts, i+1)
		}
	}

	var structure markdownStructure
	_ = ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := node.(type) {
		case *ast.Heading:
			line := sort.SearchInts(lineStarts, n.Pos()+1) - 1
			start := lineStarts[line]
			end := len(source)
			if line+1 < len(lineStarts) {
				end = lineStarts[line+1]
			}
			var title sourceSpan
			if segments := n.Source(); len(segments) > 0 {
				title = sourceSpan{segments[0].Start, segments[len(segments)-1].Stop}
			}
			structure.headings = append(structure.headings, headingPosition{
				start: start, level: n.Level, title: title,
				line: Heading{Text: withoutLineEnding(source[start:end]), Line: line + 1},
			})
		case *ast.CodeSpan:
			if parts := n.Value.Indices(); len(parts) > 0 {
				structure.code = append(structure.code, sourceSpan{parts[0].Start, parts[len(parts)-1].Stop})
			}
		case *ast.CodeBlock:
			end, closed := fences.ends[n]
			if !closed {
				end = len(source)
				if next := strings.IndexByte(source[n.Pos():], '\n'); next >= 0 {
					end = n.Pos() + next + 1
				}
				if segments := n.Value.Segments(); len(segments) > 0 {
					end = max(end, segments[len(segments)-1].Stop)
				}
			}
			structure.code = append(structure.code, sourceSpan{n.Pos(), end})
		case *ast.ListItem:
			structure.items = append(structure.items, sourceSpan{n.Pos(), items.ends[n]})
		}
		return ast.WalkContinue, nil
	})
	slices.SortFunc(structure.code, func(a, b sourceSpan) int { return a.start - b.start })
	return structure
}

func (h headingPosition) text(source string) string {
	return source[h.title.start:h.title.end]
}

func withoutLineEnding(line string) string {
	return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
}

// fenceEndRecorder captures the closing fence's position, which the code block
// node omits from its content segments.
type fenceEndRecorder struct {
	parser.BlockParser
	ends map[ast.Node]int
}

func (p *fenceEndRecorder) Continue(node ast.Node, reader text.Reader, ctx parser.Context) parser.State {
	_, line := reader.Position()
	state := p.BlockParser.Continue(node, reader, ctx)
	if state&parser.Close != 0 {
		p.ends[node] = line.Stop
	}
	return state
}

// listEndRecorder records where goldmark leaves a list item, including any
// continuation text and nested blocks it consumed.
type listEndRecorder struct {
	parser.BlockParser
	source string
	ends   map[ast.Node]int
}

func (p *listEndRecorder) Close(node ast.Node, reader text.Reader, ctx parser.Context) {
	p.BlockParser.Close(node, reader, ctx)
	_, position := reader.Position()
	end := position.Start
	if end < len(p.source) || reader.LineOffset() != 0 {
		// the reader may already be partway through the following block.
		end = strings.LastIndexByte(p.source[:end], '\n') + 1
	}
	p.ends[node] = max(listTextEnd(p.source[:end]), trailingCodeEnd(node))
}

func trailingCodeEnd(item ast.Node) int {
	// use the parser's source extent for a final code block, including
	// line endings or blank lines that belong to the code.
	for tail := item.LastChild(); tail != nil; tail = tail.LastChild() {
		if block, ok := tail.(*ast.CodeBlock); ok {
			if segments := block.Value.Segments(); len(segments) > 0 {
				return segments[len(segments)-1].Stop
			}
		}
	}
	return 0
}

func listTextEnd(source string) int {
	// drop the separating blank lines and the final line ending, keeping the
	// last content line's own whitespace.
	for len(source) > 0 {
		source = withoutLineEnding(source)
		start := strings.LastIndexByte(source, '\n') + 1
		if !util.IsBlank([]byte(source[start:])) {
			break
		}
		source = source[:start]
	}
	return len(source)
}
