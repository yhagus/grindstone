package data

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

// publishedFormShape is what the public sees of the intake form "form" and where its requests go. A form that says anything else than
// at its publication is not what somebody with the right to publish let out. A question about a custom field also says what it takes from
// there: whether the list has the field, as biz.intakeDestination.asks decides, and then its type and configuration.
const publishedFormShape = `jsonb_build_object('name', form.name, 'description', form.description, 'list', form.list_id, 'attachments', form.attachments, 'questions',
	(SELECT jsonb_agg(jsonb_build_object('id', question.id, 'field', question.field_id, 'type', question.type, 'config', question.config, 'label', question.label, 'help', question.help,
			'required', question.is_required, 'default', question.default_value) || CASE
				WHEN question.field_id IS NULL THEN '{}'
				WHEN COALESCE(of_list.is_enabled, of_project.is_enabled, false) THEN jsonb_build_object('asked', true, 'type', field.type, 'config', field.config)
				ELSE jsonb_build_object('asked', false) END ORDER BY question.position)
		FROM intake_questions AS question
		LEFT JOIN custom_fields AS field ON field.id = question.field_id
		LEFT JOIN field_activations AS of_project ON of_project.project_id = form.project_id AND of_project.list_id IS NULL AND of_project.field_id = question.field_id
		LEFT JOIN field_activations AS of_list ON of_list.project_id = form.project_id AND of_list.list_id = form.list_id AND of_list.field_id = question.field_id
		WHERE question.form_id = form.id))`

// publicFieldTypes are those of biz.PublicFieldTypes as a list of SQL strings.
var publicFieldTypes = func() string {
	types := make([]string, len(biz.PublicFieldTypes))
	for i, t := range biz.PublicFieldTypes {
		types[i] = "'" + string(t) + "'"
	}
	return strings.Join(types, ", ")
}()

// publishedViewFields are the IDs of the custom fields that the public sees through the saved view "view", NULL for none. The view names them
// by keys, and after the end of a field another one can have its key.
var publishedViewFields = `(SELECT jsonb_agg(field.id ORDER BY field.id) FROM custom_fields AS field
	WHERE field.workspace_id = view.workspace_id AND field.type IN (` + publicFieldTypes + `)
		AND (jsonb_exists(view.definition->'properties', field.key) OR field.key = view.definition->>'groupBy'))`

// openSince returns the condition under which no private project or restricted folder decides who may reach the scope, except
// the one that did when somebody published: the choice to keep a place to some people counts more than an earlier one to open
// what is in it. scope and audience are SQL, and audience is NULL where the roles above decided.
func openSince(scope, audience string) string {
	return `NOT EXISTS (WITH RECURSIVE above AS (
			SELECT nearest.id, nearest.parent_id, nearest.restricted FROM access_scopes AS nearest WHERE nearest.id = ` + scope + `
			UNION ALL
			SELECT outer_scope.id, outer_scope.parent_id, outer_scope.restricted FROM access_scopes AS outer_scope
			JOIN above ON outer_scope.id = above.parent_id WHERE NOT above.restricted
		) SELECT FROM above WHERE above.restricted AND above.id IS DISTINCT FROM ` + audience + `)`
}

// publishedKinds has, for each kind of resource, its column in publications and the condition under which a
// link still leads to it. The condition is about a row of publications that is not withdrawn. All ask openSince about the
// place. Every
// reader of the state of a publication uses it, so that members and readers cannot learn different things.
//
// A page has to be out of the Trash. Where a private or restricted page decides who may open it, that has to be the
// same one as at the publication: the choice to keep a page to some people counts more than an earlier one
// to open it. Its owner has to be a member still, because nobody else might be able to end the link. A publication from before
// place_audience_id is closed in a place that is private or restricted now, because nothing tells since when that is.
//
// A saved view has to be shared, out of the Trash with its place, and still find and show what was published, whoever
// changed it, with the same custom fields. Its options only say how to draw that.
//
// An intake form has to take requests, as biz.ReachedIntakeForm says with Open, and to be what was published. Its place is
// the project, whatever the folder of the list is.
var publishedKinds = map[biz.PublicationKind]struct{ column, holds string }{
	biz.PagePublication: {"page_id", `EXISTS (SELECT FROM pages LEFT JOIN pages AS audience ON audience.id = pages.audience_id
		WHERE pages.id = publications.page_id AND pages.deletion_id IS NULL AND (audience.id IS NULL OR audience.id = publications.audience_id
			AND EXISTS (SELECT FROM workspace_memberships WHERE workspace_id = audience.workspace_id AND user_id = audience.owner_id))
			AND ` + openSince("pages.scope_id", "publications.place_audience_id") + `)`},
	biz.ViewPublication: {"view_id", `EXISTS (SELECT FROM saved_views AS view LEFT JOIN project_nodes AS node ON node.id = view.node_id
		JOIN access_scopes AS place ON place.id = COALESCE(CASE node.kind WHEN 'folder' THEN node.id ELSE COALESCE(node.parent_id, node.project_id) END, view.project_id)
		WHERE view.id = publications.view_id AND view.personal_to IS NULL AND node.deletion_id IS NULL AND NOT place.trashed
			AND view.layout = publications.view_layout AND view.definition - 'options' = publications.view_definition
			AND ` + publishedViewFields + ` IS NOT DISTINCT FROM publications.view_fields
			AND ` + openSince("place.id", "publications.audience_id") + `)`},
	biz.FormPublication: {"form_id", `EXISTS (SELECT FROM intake_forms AS form JOIN projects AS project ON project.id = form.project_id
		JOIN project_nodes AS list ON list.id = form.list_id JOIN access_scopes AS place ON place.id = COALESCE(list.parent_id, list.project_id)
		WHERE form.id = publications.form_id AND form.archived_at IS NULL AND project.archived_at IS NULL AND project.deletion_id IS NULL
			AND list.deletion_id IS NULL AND NOT place.trashed AND ` + openSince("project.id", "publications.audience_id") + `
			AND ` + publishedFormShape + ` = publications.form_shape)`},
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

// PublicationsOf implements biz.PageSnapshot and biz.SavedViewSnapshot.
func (s *Store) PublicationsOf(ctx context.Context, workspaceID string, of biz.PublishedResource, limit int) ([]biz.Publication, error) {
	return findPublications(s.db.WithContext(ctx).Limit(limit), of.Kind, "publications.workspace_id = ? AND publications."+publishedKinds[of.Kind].column+" = ?", workspaceID, of.ID)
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

// WithPublicViewSnapshot implements biz.PublicViewRepo.
func (s *Store) WithPublicViewSnapshot(ctx context.Context, fn func(biz.PublicViewSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// namedChoices has the table of each standard field for PublicChoices, called "choice", with the columns that say what
// a value is called.
var namedChoices = map[string]struct{ table, columns string }{
	biz.StatusItemField: {"workflow_statuses AS choice JOIN status_categories AS category ON category.id = choice.category_id",
		"choice.name, choice.color, " + categoryEffect + " AS effect"},
	biz.TypeItemField:     {"work_item_types AS choice", "choice.name, choice.color"},
	biz.PriorityItemField: {"work_item_priorities AS choice", "choice.name, choice.color"},
	biz.EstimateField:     {"estimation_values AS choice", "choice.label AS name"},
	biz.LabelsField:       {"project_labels AS choice", "choice.name, choice.color"},
	biz.ListField:         {"project_nodes AS choice", "choice.name"},
}

// PublicChoices implements biz.PublicViewSnapshot.
func (s *Store) PublicChoices(ctx context.Context, workspaceID, field string, ids []string) (map[string]biz.PublicChoice, error) {
	from := namedChoices[field]
	var rows []struct {
		ID     string
		Choice biz.PublicChoice `gorm:"embedded"`
	}
	err := s.db.WithContext(ctx).Table(from.table).Select("choice.id, "+from.columns).
		Where("choice.workspace_id = ? AND choice.id = ANY(?::uuid[])", workspaceID, anyOf(ids)).Scan(&rows).Error
	choices := make(map[string]biz.PublicChoice, len(rows))
	for _, row := range rows {
		choices[row.ID] = row.Choice
	}
	return choices, err
}

func (w workspaceWriter) PublicSharing(ctx context.Context) (bool, error) {
	return (&Store{db: w.tx}).PublicSharing(ctx)
}

func (w workspaceWriter) Publications(ctx context.Context, workspaceID string, kind biz.PublicationKind, ids []string) (map[string]biz.Publication, error) {
	return (&Store{db: w.tx}).Publications(ctx, workspaceID, kind, ids)
}

// InsertPublication implements biz.PageWriter and biz.SavedViewWriter.
func (w workspaceWriter) InsertPublication(ctx context.Context, p biz.Publication) error {
	row := map[string]any{"id": p.ID, "workspace_id": p.WorkspaceID, publishedKinds[p.Of.Kind].column: p.Of.ID,
		"audience_id": nullable(p.AudienceID), "place_audience_id": nullable(p.PlaceAudienceID), "token": p.Token, "published_by": p.PublishedBy.ID, "published_at": p.PublishedAt}
	if p.View != nil {
		definition, err := json.Marshal(p.View.Definition)
		if err != nil {
			return err
		}
		row["view_layout"], row["view_definition"] = p.View.Layout, string(definition)
		row["view_fields"] = fieldsOfView(p)
	}
	if p.Of.Kind == biz.FormPublication {
		row["form_shape"] = shapeOfForm(p)
	}
	if err := w.tx.WithContext(ctx).Table("publications").Create(row).Error; err != nil {
		return err
	}
	return w.notePublication(ctx, p.Of)
}

// fieldsOfView reads the publishedViewFields of the view that p publishes.
func fieldsOfView(p biz.Publication) clause.Expr {
	return gorm.Expr("(SELECT "+publishedViewFields+" FROM saved_views AS view WHERE view.id = ?)", p.Of.ID)
}

// shapeOfForm reads the publishedFormShape of the form that p publishes.
func shapeOfForm(p biz.Publication) clause.Expr {
	return gorm.Expr("(SELECT "+publishedFormShape+" FROM intake_forms AS form WHERE form.id = ?)", p.Of.ID)
}

// AcceptPublishedForm implements biz.IntakeFormWriter. The change of the form announces itself.
func (w workspaceWriter) AcceptPublishedForm(ctx context.Context, p biz.Publication) error {
	return w.tx.WithContext(ctx).Table("publications").Where("id = ?", p.ID).UpdateColumn("form_shape", shapeOfForm(p)).Error
}

// AcceptPublishedShape implements biz.SavedViewWriter. The change of the view announces itself.
func (w workspaceWriter) AcceptPublishedShape(ctx context.Context, p biz.Publication) error {
	definition, err := json.Marshal(p.View.Definition)
	if err != nil {
		return err
	}
	return w.tx.WithContext(ctx).Table("publications").Where("id = ?", p.ID).
		UpdateColumns(map[string]any{"view_layout": p.View.Layout, "view_definition": string(definition), "view_fields": fieldsOfView(p)}).Error
}

// WithdrawPublication implements biz.PageWriter and biz.SavedViewWriter.
func (w workspaceWriter) WithdrawPublication(ctx context.Context, p biz.Publication) error {
	err := w.tx.WithContext(ctx).Table("publications").Where("id = ?", p.ID).
		UpdateColumns(map[string]any{"token": nil, "view_layout": nil, "view_definition": nil, "view_fields": nil, "form_shape": nil, "withdrawn_by": p.WithdrawnBy.ID, "withdrawn_at": p.WithdrawnAt}).Error
	if err != nil {
		return err
	}
	return w.notePublication(ctx, p.Of)
}

// notePublication names what the transaction publishes or withdraws, because its viewers see that.
func (w workspaceWriter) notePublication(ctx context.Context, of biz.PublishedResource) error {
	switch of.Kind {
	case biz.ViewPublication:
		return noteSharedView(w.tx.WithContext(ctx), of.ID)
	case biz.FormPublication:
		// Like any other change of a form, in the workspace that the transaction locked.
		recordOf(w.tx).wide = true
	case biz.PagePublication:
		recordOf(w.tx).notePages(of.ID)
	}
	return nil
}

// PublicationWithToken implements biz.publicLocker for a transaction, where it sees what the locks waited for.
func (w workspaceWriter) PublicationWithToken(ctx context.Context, kind biz.PublicationKind, token string) (biz.Publication, error) {
	return (&Store{db: w.tx}).PublicationWithToken(ctx, kind, token)
}

// LockPublicSharing locks the settings, which come before anything else in the order of lockSettings.
func (w workspaceWriter) LockPublicSharing(ctx context.Context) error {
	return lockSettings(w.tx.WithContext(ctx), "SHARE")
}

func (w workspaceWriter) LockPublicWorkspace(ctx context.Context, id string) error {
	found, err := lockWorkspace(w.tx.WithContext(ctx), id)
	if err == nil && !found {
		return biz.NotFound
	}
	return err
}
