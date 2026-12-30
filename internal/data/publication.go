package data

import (
	"context"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// publishedKinds has, for each kind of resource, its column in publications and the condition under which a
// link still leads to it. The condition is about a row of publications that is not withdrawn. Every
// reader of the state of a publication uses it, so that members and readers cannot learn different things.
//
// A page has to be out of the Trash. Where a private or restricted page decides who may open it, that has to be the
// same one as at the publication: the choice to keep a page to some people counts more than an earlier one
// to open it. Its owner has to be a member still, because nobody else might be able to end the link.
var publishedKinds = map[biz.PublicationKind]struct{ column, holds string }{
	biz.PagePublication: {"page_id", `EXISTS (SELECT FROM pages LEFT JOIN pages AS audience ON audience.id = pages.audience_id
		WHERE pages.id = publications.page_id AND pages.deletion_id IS NULL AND (audience.id IS NULL OR audience.id = publications.audience_id
			AND EXISTS (SELECT FROM workspace_memberships WHERE workspace_id = audience.workspace_id AND user_id = audience.owner_id)))`},
}

// publication is a row of publications without its resource, whose column depends on the kind.
type publication struct {
	ID, WorkspaceID, ResourceID string
	AudienceID, Token           *string
	PublishedBy, PublisherName  *string
	PublishedAt                 time.Time
	WithdrawnBy, WithdrawerName *string
	WithdrawnAt                 *time.Time
	Holds                       bool
}

func (row publication) entity(kind biz.PublicationKind) biz.Publication {
	return biz.Publication{ID: row.ID, WorkspaceID: row.WorkspaceID, Of: biz.PublishedResource{Kind: kind, ID: row.ResourceID}, Token: valueOf(row.Token), AudienceID: valueOf(row.AudienceID),
		PublishedBy: biz.NamedReference{ID: valueOf(row.PublishedBy), Name: valueOf(row.PublisherName)}, PublishedAt: row.PublishedAt,
		WithdrawnBy: biz.NamedReference{ID: valueOf(row.WithdrawnBy), Name: valueOf(row.WithdrawerName)}, WithdrawnAt: row.WithdrawnAt, Holds: row.Holds}
}

// findPublications returns the publications of the kind for which the condition on "publications" holds, the
// latest first.
func findPublications(db *gorm.DB, kind biz.PublicationKind, condition string, args ...any) ([]biz.Publication, error) {
	of := publishedKinds[kind]
	var rows []publication
	err := db.Table("publications").
		Select("publications.*, publications."+of.column+" AS resource_id, publisher.name AS publisher_name, withdrawer.name AS withdrawer_name, publications.withdrawn_at IS NULL AND "+of.holds+" AS holds").
		Joins("LEFT JOIN users AS publisher ON publisher.id = publications.published_by").
		Joins("LEFT JOIN users AS withdrawer ON withdrawer.id = publications.withdrawn_by").
		Where("publications."+of.column+" IS NOT NULL").Where(condition, args...).
		Order("publications.published_at DESC, publications.id DESC").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	found := make([]biz.Publication, len(rows))
	for i, row := range rows {
		found[i] = row.entity(kind)
	}
	return found, nil
}

// PublicSharing implements biz.SettingsRepo and what reads the switch elsewhere.
func (s *Store) PublicSharing(ctx context.Context) (bool, error) {
	var enabled bool
	err := s.db.WithContext(ctx).Table("installation_settings").Select("public_sharing_enabled").Take(&enabled).Error
	return enabled, err
}

// SavePublicSharing implements biz.SettingsRepo.
func (s *Store) SavePublicSharing(ctx context.Context, enabled bool) error {
	return s.db.WithContext(ctx).Exec("UPDATE installation_settings SET public_sharing_enabled = ?", enabled).Error
}

// CountPublications implements biz.SettingsRepo.
func (s *Store) CountPublications(ctx context.Context) (int, error) {
	total := 0
	for _, of := range publishedKinds {
		var count int64
		if err := s.db.WithContext(ctx).Table("publications").Where("withdrawn_at IS NULL AND " + of.column + " IS NOT NULL AND " + of.holds).Count(&count).Error; err != nil {
			return 0, err
		}
		total += int(count)
	}
	return total, nil
}

// Publications implements the reading of publications in biz.PageSnapshot.
func (s *Store) Publications(ctx context.Context, workspaceID string, kind biz.PublicationKind, ids []string) (map[string]biz.Publication, error) {
	found, err := findPublications(s.db.WithContext(ctx), kind, "publications.workspace_id = ? AND publications.withdrawn_at IS NULL AND publications."+publishedKinds[kind].column+" = ANY(?::uuid[])",
		workspaceID, anyOf(ids))
	published := make(map[string]biz.Publication, len(found))
	for _, p := range found {
		published[p.Of.ID] = p
	}
	return published, err
}

// PublicationsOf implements biz.PageSnapshot.
func (s *Store) PublicationsOf(ctx context.Context, workspaceID string, of biz.PublishedResource) ([]biz.Publication, error) {
	return findPublications(s.db.WithContext(ctx), of.Kind, "publications.workspace_id = ? AND publications."+publishedKinds[of.Kind].column+" = ?", workspaceID, of.ID)
}

// PublicationWithToken implements the check of links in biz.PublicPageSnapshot.
func (s *Store) PublicationWithToken(ctx context.Context, kind biz.PublicationKind, token string) (biz.Publication, error) {
	found, err := findPublications(s.db.WithContext(ctx), kind, "publications.token = ?", token)
	if err != nil {
		return biz.Publication{}, err
	}
	if len(found) == 0 || !found[0].Holds {
		return biz.Publication{}, biz.NotFound
	}
	return found[0], nil
}

// WithPublicPageSnapshot implements biz.PublicPageRepo.
func (s *Store) WithPublicPageSnapshot(ctx context.Context, fn func(biz.PublicPageSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

func (w workspaceWriter) PublicSharing(ctx context.Context) (bool, error) {
	return (&Store{db: w.tx}).PublicSharing(ctx)
}

func (w workspaceWriter) Publications(ctx context.Context, workspaceID string, kind biz.PublicationKind, ids []string) (map[string]biz.Publication, error) {
	return (&Store{db: w.tx}).Publications(ctx, workspaceID, kind, ids)
}

// InsertPublication implements biz.PageWriter.
func (w workspaceWriter) InsertPublication(ctx context.Context, p biz.Publication) error {
	w.notePublication(p.Of)
	return w.tx.WithContext(ctx).Table("publications").Create(map[string]any{"id": p.ID, "workspace_id": p.WorkspaceID, publishedKinds[p.Of.Kind].column: p.Of.ID,
		"audience_id": nullable(p.AudienceID), "token": p.Token, "published_by": p.PublishedBy.ID, "published_at": p.PublishedAt}).Error
}

// WithdrawPublication implements biz.PageWriter.
func (w workspaceWriter) WithdrawPublication(ctx context.Context, p biz.Publication) error {
	w.notePublication(p.Of)
	return w.tx.WithContext(ctx).Table("publications").Where("id = ?", p.ID).
		UpdateColumns(map[string]any{"token": nil, "withdrawn_by": p.WithdrawnBy.ID, "withdrawn_at": p.WithdrawnAt}).Error
}

// notePublication names what the transaction publishes or withdraws, because its viewers see that.
func (w workspaceWriter) notePublication(of biz.PublishedResource) {
	if of.Kind == biz.PagePublication {
		recordOf(w.tx).notePages(of.ID)
	}
}
