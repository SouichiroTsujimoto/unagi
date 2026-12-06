package article

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

const (
	mathAttrName    = "data-math"
	mathKindInline  = "inline"
	mathKindDisplay = "display"
)

// HasMath reports whether rendered article HTML contains math elements.
func HasMath(renderedHTML string) bool {
	return strings.Contains(renderedHTML, mathAttrName+`="`)
}

var (
	kindMathBlock  = ast.NewNodeKind("MathBlock")
	kindMathInline = ast.NewNodeKind("MathInline")
)

type mathBlock struct {
	ast.BaseBlock
	closed bool
}

func (n *mathBlock) Kind() ast.NodeKind { return kindMathBlock }
func (n *mathBlock) IsRaw() bool        { return true }
func (n *mathBlock) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

type mathInline struct {
	ast.BaseInline
	display  bool
	segments *text.Segments
}

func (n *mathInline) Kind() ast.NodeKind { return kindMathInline }
func (n *mathInline) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

type mathBlockParser struct{}

func (b *mathBlockParser) Trigger() []byte {
	return []byte{'$'}
}

func (b *mathBlockParser) Open(_ ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	line, segment := reader.PeekLine()
	pos := pc.BlockOffset()
	if pos < 0 || pos+1 >= len(line) || line[pos] != '$' || line[pos+1] != '$' {
		return nil, parser.NoChildren
	}
	if pos+2 < len(line) && line[pos+2] == '$' {
		return nil, parser.NoChildren
	}

	afterOpen := pos + 2
	rest := line[afterOpen:]
	restNoEOL := trimTrailingEOL(rest)

	// Single-line display math: $$ ... $$
	if idx := findUnescapedDoubleDollar(restNoEOL); idx >= 0 {
		if !util.IsBlank(restNoEOL[idx+2:]) {
			// Trailing prose on the same line (e.g. "$$x$$ and text"): let inline parser handle it.
			return nil, parser.NoChildren
		}
		if util.IsBlank(restNoEOL[:idx]) {
			return nil, parser.NoChildren
		}
		start := segment.Start - segment.Padding + afterOpen
		stop := start + idx
		node := &mathBlock{closed: true}
		node.Lines().Append(text.NewSegment(start, stop))
		reader.AdvanceToEOL()
		return node, parser.NoChildren
	}

	// Multi-line display math requires a closing $$ later in the document.
	if segment.Stop >= len(reader.Source()) || !bytes.Contains(reader.Source()[segment.Stop:], []byte("$$")) {
		return nil, parser.NoChildren
	}

	node := &mathBlock{closed: false}
	if !util.IsBlank(restNoEOL) {
		start := segment.Start - segment.Padding + afterOpen
		seg := text.NewSegment(start, segment.Stop)
		seg.ForceNewline = true
		node.Lines().Append(seg)
	}
	reader.AdvanceToEOL()
	return node, parser.NoChildren
}

func (b *mathBlockParser) Continue(node ast.Node, reader text.Reader, _ parser.Context) parser.State {
	mb := node.(*mathBlock)
	if mb.closed {
		return parser.Close
	}

	line, segment := reader.PeekLine()
	lineNoEOL := trimTrailingEOL(line)
	rtrimmed := trimRightHorizontalSpace(lineNoEOL)

	if len(rtrimmed) >= 2 && rtrimmed[len(rtrimmed)-1] == '$' && rtrimmed[len(rtrimmed)-2] == '$' && !isEscaped(rtrimmed, len(rtrimmed)-2) {
		beforeClose := rtrimmed[:len(rtrimmed)-2]
		if !util.IsBlank(beforeClose) {
			stopOffset := len(beforeClose) - segment.Padding
			if stopOffset > 0 {
				node.Lines().Append(text.NewSegment(segment.Start, segment.Start+stopOffset))
			}
		}
		reader.AdvanceToEOL()
		return parser.Close
	}

	seg := segment
	seg.ForceNewline = true
	node.Lines().Append(seg)
	reader.AdvanceToEOL()
	return parser.Continue | parser.NoChildren
}

func (b *mathBlockParser) Close(_ ast.Node, _ text.Reader, _ parser.Context) {}

func (b *mathBlockParser) CanInterruptParagraph() bool { return true }

func (b *mathBlockParser) CanAcceptIndentedLine() bool { return false }

type mathInlineParser struct{}

func (p *mathInlineParser) Trigger() []byte {
	return []byte{'$'}
}

func (p *mathInlineParser) Parse(_ ast.Node, block text.Reader, _ parser.Context) ast.Node {
	line, startSeg := block.PeekLine()
	opener := 0
	for opener < len(line) && line[opener] == '$' {
		opener++
	}
	if opener == 0 {
		return nil
	}
	if opener > 2 {
		block.Advance(opener)
		return ast.NewTextSegment(startSeg.WithStop(startSeg.Start + opener))
	}

	origLine, origPos := block.Position()
	block.Advance(opener)

	if opener == 2 {
		return parseInlineDisplayMath(block, origLine, origPos, startSeg)
	}
	return parseInlineMath(block, origLine, origPos)
}

func parseInlineDisplayMath(block text.Reader, origLine int, origPos text.Segment, startSeg text.Segment) ast.Node {
	segments := text.NewSegments()
	for {
		line, seg := block.PeekLine()
		if line == nil {
			block.SetPosition(origLine, origPos)
			block.Advance(2)
			return ast.NewTextSegment(startSeg.WithStop(startSeg.Start + 2))
		}
		backslashes := 0
		for i := 0; i < len(line); i++ {
			c := line[i]
			if c == '\\' {
				backslashes++
				continue
			}
			if c == '$' && backslashes%2 == 0 && i+1 < len(line) && line[i+1] == '$' {
				if i > 0 {
					segments.Append(seg.WithStop(seg.Start + i))
				}
				if segmentsIsBlank(segments, block.Source()) {
					block.SetPosition(origLine, origPos)
					block.Advance(2)
					return ast.NewTextSegment(startSeg.WithStop(startSeg.Start + 2))
				}
				block.Advance(i + 2)
				return &mathInline{display: true, segments: segments}
			}
			backslashes = 0
		}
		segments.Append(seg)
		block.AdvanceLine()
	}
}

func parseInlineMath(block text.Reader, origLine int, origPos text.Segment) ast.Node {
	firstLine, _ := block.PeekLine()
	if len(firstLine) == 0 || isMathSpace(firstLine[0]) {
		block.SetPosition(origLine, origPos)
		return nil
	}

	segments := text.NewSegments()
	for {
		line, seg := block.PeekLine()
		if line == nil {
			block.SetPosition(origLine, origPos)
			return nil
		}
		backslashes := 0
		for i := 0; i < len(line); i++ {
			c := line[i]
			if c == '\\' {
				backslashes++
				continue
			}
			// Do not let an unmatched '$' swallow a subsequent inline code span.
			if c == '`' && backslashes%2 == 0 {
				block.SetPosition(origLine, origPos)
				return nil
			}
			if c == '$' && backslashes%2 == 0 {
				if i > 0 && !isMathSpace(line[i-1]) && !isASCIIDigitAt(line, i+1) {
					segments.Append(seg.WithStop(seg.Start + i))
					if segmentsIsBlank(segments, block.Source()) {
						block.SetPosition(origLine, origPos)
						return nil
					}
					block.Advance(i + 1)
					return &mathInline{display: false, segments: segments}
				}
			}
			backslashes = 0
		}
		segments.Append(seg)
		block.AdvanceLine()
	}
}

type mathHTMLRenderer struct{}

func (r *mathHTMLRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(kindMathBlock, r.renderMathBlock)
	reg.Register(kindMathInline, r.renderMathInline)
}

func (r *mathHTMLRenderer) renderMathBlock(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	mb := node.(*mathBlock)
	_, _ = w.WriteString(`<div class="article-math article-math-display" ` + mathAttrName + `="` + mathKindDisplay + `">`)
	lines := mb.Lines()
	var buf bytes.Buffer
	for i := 0; i < lines.Len(); i++ {
		seg := lines.At(i)
		val := trimTrailingEOL(seg.Value(source))
		if len(bytes.TrimSpace(val)) == 0 {
			continue
		}
		if buf.Len() > 0 {
			buf.WriteByte('\n')
		}
		buf.Write(val)
	}
	_, _ = w.Write(util.EscapeHTML(bytes.TrimSpace(buf.Bytes())))
	_, _ = w.WriteString("</div>\n")
	return ast.WalkSkipChildren, nil
}

func (r *mathHTMLRenderer) renderMathInline(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	mi := node.(*mathInline)
	if mi.display {
		_, _ = w.WriteString(`<span class="article-math article-math-display" ` + mathAttrName + `="` + mathKindDisplay + `">`)
	} else {
		_, _ = w.WriteString(`<span class="article-math article-math-inline" ` + mathAttrName + `="` + mathKindInline + `">`)
	}
	var buf bytes.Buffer
	for i := 0; i < mi.segments.Len(); i++ {
		seg := mi.segments.At(i)
		buf.Write(seg.Value(source))
	}
	content := buf.Bytes()
	if mi.display {
		content = bytes.TrimSpace(content)
	}
	_, _ = w.Write(util.EscapeHTML(content))
	_, _ = w.WriteString("</span>")
	return ast.WalkSkipChildren, nil
}

type mathExtension struct{}

func (e *mathExtension) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(
		parser.WithBlockParsers(
			util.Prioritized(&mathBlockParser{}, 750),
		),
		parser.WithInlineParsers(
			util.Prioritized(&mathInlineParser{}, 150),
		),
	)
	m.Renderer().AddOptions(
		renderer.WithNodeRenderers(
			util.Prioritized(&mathHTMLRenderer{}, 500),
		),
	)
}

func trimTrailingEOL(b []byte) []byte {
	for len(b) > 0 && (b[len(b)-1] == '\n' || b[len(b)-1] == '\r') {
		b = b[:len(b)-1]
	}
	return b
}

func trimRightHorizontalSpace(b []byte) []byte {
	for len(b) > 0 && (b[len(b)-1] == ' ' || b[len(b)-1] == '\t') {
		b = b[:len(b)-1]
	}
	return b
}

func isMathSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

func isASCIIDigitAt(b []byte, idx int) bool {
	return idx >= 0 && idx < len(b) && b[idx] >= '0' && b[idx] <= '9'
}

func isEscaped(b []byte, idx int) bool {
	backslashes := 0
	for i := idx - 1; i >= 0 && b[i] == '\\'; i-- {
		backslashes++
	}
	return backslashes%2 == 1
}

func findUnescapedDoubleDollar(b []byte) int {
	for i := 0; i+1 < len(b); i++ {
		if b[i] == '$' && b[i+1] == '$' && !isEscaped(b, i) {
			return i
		}
	}
	return -1
}

func segmentsIsBlank(segs *text.Segments, source []byte) bool {
	for i := 0; i < segs.Len(); i++ {
		seg := segs.At(i)
		if !util.IsBlank(seg.Value(source)) {
			return false
		}
	}
	return true
}
