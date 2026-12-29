package biz

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// The schemes of the links by which a Markdown text refers to a user and to an attachment of
// its work item or page, as in [@Ada](mention:<user ID>).
const (
	mentionScheme    = "mention:"
	attachmentScheme = "attachment:"
)

// textReferences are what a Markdown text refers to: IDs in lower case, each once. Somebody
// wrote them, so they can be anything.
type textReferences struct{ mentions, attachments []string }

// indentedParagraphParser starts a paragraph also in a line that Markdown would take for code
// because of its indentation.
type indentedParagraphParser struct{ parser.BlockParser }

// CanAcceptIndentedLine implements parser.BlockParser.
func (indentedParagraphParser) CanAcceptIndentedLine() bool { return true }

// linkSpan is where the label of a link ends in the source, and where the whole link does.
type linkSpan struct{ labelEnd, end int }

// linkSpanAttribute is the attribute of a link or an image that holds its linkSpan.
const linkSpanAttribute = "span"

// spanningLinkParser is parser.NewLinkParser for links that know their linkSpan.
type spanningLinkParser struct{ parser.InlineParser }

// Parse implements parser.InlineParser.
func (p spanningLinkParser) Parse(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	_, bracket := block.PeekLine()
	n := p.InlineParser.Parse(parent, block, pc)
	switch n.(type) {
	case *ast.Link, *ast.Image:
		// The reader can be at the start of the next line already.
		_, next := block.Position()
		end := bytes.LastIndexByte(block.Source()[:next.Start], ')') + 1
		n.SetAttributeString(linkSpanAttribute, linkSpan{bracket.Start, end})
	}
	return n
}

// CloseBlock implements parser.CloseBlocker, which the link parser needs at the end of a block.
func (p spanningLinkParser) CloseBlock(parent ast.Node, block text.Reader, pc parser.Context) {
	if closer, closes := p.InlineParser.(parser.CloseBlocker); closes {
		closer.CloseBlock(parent, block, pc)
	}
}

// textParser reads the restricted Markdown of a work item. It has to find every reference that
// a client shows as one, so it lacks what is only text there: code by indentation, HTML and
// links whose address stands elsewhere in the text.
var textParser = parser.NewParser(
	parser.WithBlockParsers(
		util.Prioritized(parser.NewThematicBreakParser(), 100),
		util.Prioritized(parser.NewListParser(), 200),
		util.Prioritized(parser.NewListItemParser(), 300),
		util.Prioritized(parser.NewATXHeadingParser(), 400),
		util.Prioritized(parser.NewFencedCodeBlockParser(), 500),
		util.Prioritized(parser.NewBlockquoteParser(), 600),
		util.Prioritized(indentedParagraphParser{parser.NewParagraphParser()}, 700),
	),
	parser.WithInlineParsers(
		util.Prioritized(parser.NewCodeSpanParser(), 100),
		util.Prioritized(spanningLinkParser{parser.NewLinkParser()}, 200),
		util.Prioritized(parser.NewAutoLinkParser(), 300),
		util.Prioritized(parser.NewEmphasisParser(), 400),
		util.Prioritized(extension.NewStrikethroughParser(), 500),
	),
)

// referencesIn finds the references in a Markdown text. One in code is only text.
func referencesIn(markdown string) textReferences {
	var found textReferences
	if !strings.Contains(markdown, ":") {
		return found
	}
	add := func(ids []string, id string) []string {
		if slices.Contains(ids, id) {
			return ids
		}
		return append(ids, id)
	}
	source := []byte(markdown)
	document := textParser.Parse(text.NewReader(source))
	// The visitor returns no error.
	_ = ast.Walk(document, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch scheme, id := referenceIn(n, source); scheme {
		case mentionScheme:
			found.mentions = add(found.mentions, id)
		case attachmentScheme:
			found.attachments = add(found.attachments, id)
		}
		return ast.WalkContinue, nil
	})
	return found
}

// referenceIn returns the scheme and the ID of the reference that n is. The scheme is empty for
// anything else.
func referenceIn(n ast.Node, source []byte) (scheme, id string) {
	var target string
	switch n := n.(type) {
	case *ast.Link:
		target = string(n.Destination)
	case *ast.Image:
		target = string(n.Destination)
	case *ast.AutoLink:
		target = string(n.URL(source))
	}
	target = strings.ToLower(target)
	for _, scheme := range []string{mentionScheme, attachmentScheme} {
		if id, found := strings.CutPrefix(target, scheme); found {
			return scheme, id
		}
	}
	return "", ""
}

// span is a part of a text.
type span struct{ start, end int }

// linkMarks returns the parts of the source that make the reference n a link, which are around its
// label.
func linkMarks(n ast.Node, source []byte) [2]span {
	if auto, is := n.(*ast.AutoLink); is {
		closing := auto.Pos() + 1 + len(auto.Label(source))
		return [2]span{{auto.Pos(), auto.Pos() + 1}, {closing, closing + 1}}
	}
	opening := len("[")
	if _, is := n.(*ast.Image); is {
		opening = len("![")
	}
	value, _ := n.AttributeString(linkSpanAttribute)
	whole, _ := value.(linkSpan)
	return [2]span{{n.Pos(), n.Pos() + opening}, {whole.labelEnd, whole.end}}
}

// withoutReferences returns the text with the label in place of each reference that lost names by
// its scheme and ID.
func withoutReferences(markdown string, lost func(scheme, id string) bool) string {
	source := []byte(markdown)
	var marks []span
	// The visitor returns no error.
	_ = ast.Walk(textParser.Parse(text.NewReader(source)), func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if scheme, id := referenceIn(n, source); entering && scheme != "" && lost(scheme, id) {
			around := linkMarks(n, source)
			marks = append(marks, around[:]...)
		}
		return ast.WalkContinue, nil
	})
	slices.SortFunc(marks, func(a, b span) int { return a.start - b.start })
	var kept strings.Builder
	from := 0
	for _, m := range marks {
		kept.WriteString(markdown[from:m.start])
		from = m.end
	}
	kept.WriteString(markdown[from:])
	return kept.String()
}

// withoutLostReferences returns the description of i with the label in place of each reference that
// does not lead anywhere from i. The label of one can become part of another reference, so it takes
// several rounds. A text that is nested deeper on purpose keeps some, which require refuses.
func withoutLostReferences(ctx context.Context, r textReferenceReader, i WorkItem) (string, error) {
	description := i.Description
	for range 5 {
		refs := referencesIn(description)
		found, err := refs.resolve(ctx, r, i)
		if err != nil {
			return "", err
		}
		if len(found.mentions) == len(refs.mentions) && len(found.attachments) == len(refs.attachments) {
			break
		}
		description = withoutReferences(description, func(scheme, id string) bool {
			known := found.mentions
			if scheme == attachmentScheme {
				known = found.attachments
			}
			return !slices.ContainsFunc(known, func(k NamedReference) bool { return k.ID == id })
		})
	}
	return description, nil
}

// addedReferences returns the references of after that before does not have.
func addedReferences(before, after string) textReferences {
	was, is := referencesIn(before), referencesIn(after)
	return textReferences{without(is.mentions, was.mentions), without(is.attachments, was.attachments)}
}

// textReferenceReader reads what decides which references of a text lead somewhere.
type textReferenceReader interface {
	workspaceAccessReader
	// StaffNames returns those of the users with ids who are members of the workspace with an
	// enabled Staff identity, by name.
	StaffNames(ctx context.Context, workspaceID string, ids []string) ([]NamedReference, error)
	// Attachments is that of attachmentReader.
	Attachments(ctx context.Context, workspaceID string, owner AttachmentOwner) ([]Attachment, error)
}

// mentionable returns those of the users with ids, by name, who can view in.
func mentionable(ctx context.Context, r textReferenceReader, in placeOfTexts, ids []string) ([]NamedReference, error) {
	ids = slices.DeleteFunc(slices.Clone(ids), func(id string) bool { _, valid := canonicalID(id); return !valid })
	if len(ids) == 0 {
		return nil, nil
	}
	people, err := r.StaffNames(ctx, in.within(), ids)
	if err != nil || len(people) == 0 {
		return nil, err
	}
	state, err := r.WorkspaceAccess(ctx, in.within())
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(people, func(p NamedReference) bool { return !in.viewableBy(state, p.ID) }), nil
}

// attachedAmong returns the complete files of in with ids. A work item that is not stored yet has
// none.
func attachedAmong(ctx context.Context, r textReferenceReader, in placeOfTexts, ids []string) ([]NamedReference, error) {
	owner := in.attachmentOwner()
	if len(ids) == 0 || owner.ID == "" {
		return nil, nil
	}
	files, err := r.Attachments(ctx, in.within(), owner)
	if err != nil {
		return nil, err
	}
	var found []NamedReference
	for _, f := range files {
		if slices.Contains(ids, f.ID) {
			found = append(found, NamedReference{f.ID, f.Name})
		}
	}
	return found, nil
}

// resolvedReferences are the references that lead somewhere now, with present names.
type resolvedReferences struct{ mentions, attachments []NamedReference }

// resolve returns what of refs leads to somebody who can view in and to a complete file of it.
func (refs textReferences) resolve(ctx context.Context, r textReferenceReader, in placeOfTexts) (resolvedReferences, error) {
	mentions, err := mentionable(ctx, r, in, refs.mentions)
	if err != nil {
		return resolvedReferences{}, err
	}
	attachments, err := attachedAmong(ctx, r, in, refs.attachments)
	return resolvedReferences{mentions, attachments}, err
}

// among returns those of resolved that refs has.
func (resolved resolvedReferences) among(refs textReferences) resolvedReferences {
	keep := func(references []NamedReference, ids []string) []NamedReference {
		return slices.DeleteFunc(slices.Clone(references), func(r NamedReference) bool { return !slices.Contains(ids, r.ID) })
	}
	return resolvedReferences{keep(resolved.mentions, refs.mentions), keep(resolved.attachments, refs.attachments)}
}

// RefusedReferences is UnavailableReference for the text in one field of a request. It does not
// tell whether what the text names exists elsewhere.
type RefusedReferences struct {
	Field string
	// Mentions and Attachments tell which of the two are wrong, at least one.
	Mentions, Attachments bool
}

func (e RefusedReferences) Error() string { return e.Field + ": " + UnavailableReference.Error() }
func (e RefusedReferences) Unwrap() error { return UnavailableReference }

// require returns RefusedReferences about field unless all of refs lead somewhere, as resolve
// tells.
func (refs textReferences) require(ctx context.Context, r textReferenceReader, in placeOfTexts, field string) error {
	found, err := refs.resolve(ctx, r, in)
	if err != nil {
		return err
	}
	refused := RefusedReferences{field, len(found.mentions) < len(refs.mentions), len(found.attachments) < len(refs.attachments)}
	if refused.Mentions || refused.Attachments {
		return refused
	}
	return nil
}

// refusesReferences reports whether err is about what a text refers to.
func refusesReferences(err error) bool { return errors.Is(err, UnavailableReference) }
