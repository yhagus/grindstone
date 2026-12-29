package biz

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// PageFormat is a kind of file that a page can be exported as.
type PageFormat string

const (
	MarkdownPage PageFormat = "markdown"
	PDFPage      PageFormat = "pdf"
)

// PageFile is an exported page.
type PageFile struct {
	// Name is safe as the name of a file on every common system.
	Name    string
	Content []byte
}

// FileReader reads the bytes of stored files.
type FileReader interface {
	// Read returns the object under key, or NotFound. It fails for one with more than limit bytes.
	Read(ctx context.Context, key string, limit int64) ([]byte, error)
}

// PageRenderer writes a page as a file of one format.
type PageRenderer interface {
	// Render writes page to w. It returns PageExportTooLarge once that takes more than
	// page.MaxBytes, and stops with the error of ctx.
	Render(ctx context.Context, page PageExport, w io.Writer) error
}

// PageExport is a page as one reader may know it now. A renderer learns nothing else, so it cannot tell
// what the reader may not know.
type PageExport struct {
	ID, Title string
	// WorkspaceSlug is part of the addresses of the application.
	WorkspaceSlug string
	// Language is for the words that the file adds.
	Language Language
	Content  PageNode
	// MaxBytes limits the file.
	MaxBytes int

	references map[PageReference]ResolvedPageReference
	images     *pageImages
}

// Reference returns what n refers to. It is not available for a node that refers to nothing.
func (e PageExport) Reference(n PageNode) ResolvedPageReference {
	ref, _ := n.reference()
	return e.references[ref]
}

var (
	// ErrPageImageTooLarge is returned for an image beyond what one export may read.
	ErrPageImageTooLarge = errors.New("page image too large")
	// ErrPageImageUnreadable is returned for an image that the storage does not deliver.
	ErrPageImageUnreadable = errors.New("page image unreadable")
)

// Image returns the bytes of an available attachment, ErrPageImageTooLarge or
// ErrPageImageUnreadable. The other images do not depend on it.
func (e PageExport) Image(ctx context.Context, ref ResolvedPageReference) ([]byte, error) {
	return e.images.read(ctx, ref)
}

// pageImages reads the images of one export.
type pageImages struct {
	files FileReader
	// left is what the export may still read.
	left int64
	// failed is set once the storage does not answer, so that the export does not wait for each image.
	failed bool
	logger *slog.Logger
}

func (i *pageImages) read(ctx context.Context, ref ResolvedPageReference) ([]byte, error) {
	switch {
	case i.files == nil || i.failed || !ref.Available || ref.File == nil:
		return nil, ErrPageImageUnreadable
	case ref.File.Size > i.left:
		return nil, ErrPageImageTooLarge
	}
	i.left -= ref.File.Size
	ctx, cancel := context.WithTimeout(ctx, storageAnswerTimeout)
	defer cancel()
	content, err := i.files.Read(ctx, ref.objectKey, ref.File.Size)
	if err == nil {
		return content, nil
	}
	message := "a complete file has no object"
	if !errors.Is(err, NotFound) {
		message, i.failed = "object storage failed", true
	}
	i.logger.ErrorContext(ctx, message, "attachment_id", ref.ID, "error", err)
	return nil, ErrPageImageUnreadable
}

// PageExportLimits keep exports from using up the server.
type PageExportLimits struct {
	// MaxBytes limits one file, and MaxImageBytes the images that are read for it.
	MaxBytes, MaxImageBytes int64
	// Concurrent is how many files the server writes at the same time.
	Concurrent int
}

// PageExportUsecase writes pages into files for those who may view them. It stores nothing.
type PageExportUsecase struct {
	repo      PageContentRepo
	contents  PageContents
	files     FileReader
	renderers map[PageFormat]PageRenderer
	limits    PageExportLimits
	logger    *slog.Logger
	// slots has an entry for each file that is being written.
	slots chan struct{}
}

// NewPageExportUsecase returns the use case. files is nil in an installation without object storage.
// logger receives the causes of failures of the storage.
func NewPageExportUsecase(repo PageContentRepo, contents PageContents, files FileReader, renderers map[PageFormat]PageRenderer, limits PageExportLimits, logger *slog.Logger) *PageExportUsecase {
	return &PageExportUsecase{repo: repo, contents: contents, files: files, renderers: renderers, limits: limits, logger: logger,
		slots: make(chan struct{}, limits.Concurrent)}
}

// Export writes the current content of the page with id as the actor may know it now. language is that of
// the actor's device, for those who chose none. Export fails as RequirePage does, with PageExportBusy
// while the server writes as many files as it may, and with PageExportTooLarge.
func (uc *PageExportUsecase) Export(ctx context.Context, actor Actor, workspaceID, id string, format PageFormat, language Language) (PageFile, error) {
	export, err := uc.read(ctx, actor, workspaceID, id, language)
	if err != nil {
		return PageFile{}, err
	}
	select {
	case uc.slots <- struct{}{}:
		defer func() { <-uc.slots }()
	default:
		return PageFile{}, PageExportBusy
	}
	file := &boundedBuffer{left: export.MaxBytes}
	err = uc.renderers[format].Render(ctx, export, file)
	if errors.Is(err, context.DeadlineExceeded) {
		return PageFile{}, PageExportTooLarge
	}
	return PageFile{Name: fileName(export.Title), Content: file.content}, err
}

// read returns the page with everything that decides what the actor may know about it, from one moment.
func (uc *PageExportUsecase) read(ctx context.Context, actor Actor, workspaceID, id string, language Language) (export PageExport, err error) {
	err = uc.repo.WithPageContentSnapshot(ctx, func(r PageContentSnapshot) error {
		page, _, err := RequirePage(ctx, r, actor, workspaceID, id)
		if err != nil {
			return err
		}
		workspace, err := r.MemberWorkspace(ctx, page.WorkspaceID, actor.UserID)
		if err != nil {
			return err
		}
		chosen, err := r.Preferences(ctx, actor.UserID)
		if err != nil {
			return err
		}
		if chosen.Language != "" {
			language = chosen.Language
		}
		current, err := uc.contents.Read(ctx, r, page.ID)
		if err != nil {
			return err
		}
		references, err := resolvePageReferences(ctx, r, actor, page.WorkspaceID, page.attachmentOwner(), &page, current.Content.References())
		if err != nil {
			return err
		}
		export = PageExport{ID: page.ID, Title: page.Title, WorkspaceSlug: workspace.Slug, Language: language.OrDefault(), Content: current.Content,
			MaxBytes: int(uc.limits.MaxBytes), references: map[PageReference]ResolvedPageReference{},
			images: &pageImages{files: uc.files, left: uc.limits.MaxImageBytes, logger: uc.logger}}
		for _, ref := range references {
			export.references[ref.PageReference] = ref
		}
		return nil
	})
	return export, err
}

// boundedBuffer refuses what no longer fits with PageExportTooLarge.
type boundedBuffer struct {
	content []byte
	left    int
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	if len(p) > b.left {
		return 0, PageExportTooLarge
	}
	b.left -= len(p)
	b.content = append(b.content, p...)
	return len(p), nil
}

// maxFileNameBytes leaves room for an extension and a number below the usual limit of 255.
const maxFileNameBytes = 200

// reservedFileNames are devices on Windows, whatever extension follows.
var reservedFileNames = []string{"con", "prn", "aux", "nul", "com1", "com2", "com3", "com4", "com5", "com6", "com7", "com8", "com9",
	"lpt1", "lpt2", "lpt3", "lpt4", "lpt5", "lpt6", "lpt7", "lpt8", "lpt9"}

// fileName returns the title without what a file system reads differently or a reader does not see, such
// as a character that turns the direction of the text. It has no extension.
func fileName(title string) string {
	name := strings.Map(func(r rune) rune {
		switch {
		case strings.ContainsRune(`/\:*?"<>|`, r):
			return '-'
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsControl(r), unicode.Is(unicode.Cf, r), r == utf8.RuneError:
			return -1
		}
		return r
	}, title)
	name = strings.Join(strings.Fields(name), " ")
	for len(name) > maxFileNameBytes {
		_, size := utf8.DecodeLastRuneInString(name)
		name = name[:len(name)-size]
	}
	name = strings.Trim(name, ". ")
	device, _, _ := strings.Cut(strings.ToLower(name), ".")
	if name == "" || slices.Contains(reservedFileNames, strings.TrimSpace(device)) {
		return strings.TrimSpace("page " + name)
	}
	return name
}
