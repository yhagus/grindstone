package biz

import (
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

const (
	// excerptLength is how many characters an excerpt has at most.
	excerptLength = 200
	// omitted stands for the rest of a text, and for a name that the reader may not know.
	omitted = "…"
)

// excerptOf returns the start of a Markdown text in one line without its formatting. known are the
// references with a name. Of any other one it only tells that there is one, because its label
// is what somebody typed.
func excerptOf(markdown string, known resolvedReferences) string {
	names := map[string]string{}
	for _, p := range known.mentions {
		names[mentionScheme+p.ID] = "@" + p.Name
	}
	for _, f := range known.attachments {
		names[attachmentScheme+f.ID] = f.Name
	}
	source := []byte(markdown)
	var plain strings.Builder
	// The visitor returns no error.
	_ = ast.Walk(textParser.Parse(text.NewReader(source)), func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if n.Type() == ast.TypeBlock {
			plain.WriteByte(' ')
			if code, isCode := n.(*ast.FencedCodeBlock); isCode && entering {
				plain.Write(code.Lines().Value(source))
			}
			return ast.WalkContinue, nil
		}
		if !entering {
			return ast.WalkContinue, nil
		}
		if scheme, id := referenceIn(n, source); scheme != "" {
			name, isKnown := names[scheme+id]
			switch {
			case isKnown:
				plain.WriteString(name)
			case scheme == mentionScheme:
				plain.WriteString("@" + omitted)
			default:
				plain.WriteString(omitted)
			}
			return ast.WalkSkipChildren, nil
		}
		switch n := n.(type) {
		case *ast.Text:
			value := n.Value(source)
			if _, inCode := n.Parent().(*ast.CodeSpan); !inCode {
				value = util.UnescapePunctuations(util.ResolveNumericReferences(util.ResolveEntityNames(value)))
			}
			plain.Write(value)
			if n.SoftLineBreak() || n.HardLineBreak() {
				plain.WriteByte(' ')
			}
		case *ast.String:
			plain.Write(n.Value)
		case *ast.AutoLink:
			plain.Write(n.Label(source))
		}
		return ast.WalkContinue, nil
	})
	return shortened(plain.String())
}

// shortened returns the start of a text without formatting, in one line.
func shortened(plain string) string {
	line := strings.Join(strings.Fields(plain), " ")
	if utf8.RuneCountInString(line) <= excerptLength {
		return line
	}
	return strings.TrimRight(string([]rune(line)[:excerptLength-1]), " ") + omitted
}
