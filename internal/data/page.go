package data

import (
	"context"
	"errors"
	"maps"
	"slices"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type page struct {
	ID, WorkspaceID, ProjectID, ScopeID string
	ParentID                            *string
	Position                            int
	Title, Icon                         string
	Visibility                          biz.PageVisibility
	AudienceID, OwnerID                 *string
	DeletionID                          *string `gorm:"<-:false"`
	CreatedAt, UpdatedAt                time.Time
}

// foundPage is a page with what its row only refers to.
type foundPage struct {
	Page                       page `gorm:"embedded"`
	OwnerName, AudienceOwnerID *string
}

// pagePerson is one permission of somebody selected for a page.
type pagePerson struct{ PageID, WorkspaceID, UserID, Permission string }

func (pagePerson) TableName() string { return "page_people" }

// storedPages selects the pages of the workspace as findPages reads them, those in the Trash
// included.
func storedPages(db *gorm.DB, workspaceID string) *gorm.DB {
	return db.Table("pages").Select("pages.*, owner.name AS owner_name, audience.owner_id AS audience_owner_id").
		Joins("LEFT JOIN users AS owner ON owner.id = pages.owner_id").
		Joins("LEFT JOIN pages AS audience ON audience.id = pages.audience_id").
		Where("pages.workspace_id = ?", workspaceID)
}

// currentPages is storedPages without those in the Trash. Everything that shows pages starts here.
func currentPages(db *gorm.DB, workspaceID string) *gorm.DB {
	return storedPages(db, workspaceID).Where("pages.deletion_id IS NULL")
}

// inOrder sorts pages with the same parent as the tree shows them.
const inOrder = "pages.position, pages.id"

// byPermission sorts the permissions of one person in the order of the catalog.
const byPermission = "array_position(ARRAY['page.view', 'page.comment', 'page.edit', 'page.share', 'page.delete'], page_people.permission)"

// findPages returns the pages that query selects from storedPages, each with its audience.
func findPages(db, query *gorm.DB) ([]biz.Page, error) {
	var rows []foundPage
	if err := query.Scan(&rows).Error; err != nil {
		return nil, err
	}
	audiences := map[string]*biz.PageAudience{}
	var ids []string
	for _, row := range rows {
		id := valueOf(row.Page.AudienceID)
		if _, known := audiences[id]; id != "" && !known {
			audiences[id] = &biz.PageAudience{PageID: id, OwnerID: valueOf(row.AudienceOwnerID), People: map[string][]string{}}
			ids = append(ids, id)
		}
	}
	if len(ids) > 0 {
		var people []pagePerson
		if err := db.Where("page_id = ANY(?::uuid[])", anyOf(ids)).Order("page_id, user_id, " + byPermission).Find(&people).Error; err != nil {
			return nil, err
		}
		for _, person := range people {
			selected := audiences[person.PageID].People
			selected[person.UserID] = append(selected[person.UserID], person.Permission)
		}
	}
	pages := make([]biz.Page, len(rows))
	for i, row := range rows {
		p := row.Page
		pages[i] = biz.Page{ID: p.ID, WorkspaceID: p.WorkspaceID, ProjectID: p.ProjectID, ParentID: valueOf(p.ParentID), Title: p.Title, Icon: p.Icon,
			Visibility: p.Visibility, OwnerName: valueOf(row.OwnerName), CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
			PageAccess: biz.PageAccess{ScopeID: p.ScopeID, OwnerID: valueOf(p.OwnerID), Audience: audiences[valueOf(p.AudienceID)]}}
	}
	return pages, nil
}

// VisiblePages selects the IDs of the pages of the workspace that the actor may view, without those
// in the Trash. Every list, count and search that can name a page starts here, as in
// currentPages(db, workspaceID).Where("pages.id IN (?)", VisiblePages(db, actor, workspaceID)). What it does not
// select must not influence the answer. Read what belongs to one answer in one
// Store.WithAccessSnapshot.
//
// It decides as biz.AccessState.DecideOnPage does, whose rules it repeats in SQL. Change both
// together. The identity of an automation rule views none.
func VisiblePages(db *gorm.DB, actor biz.Actor, workspaceID string) *gorm.DB {
	const scopes = "SELECT id, parent_id, restricted FROM access_scopes WHERE workspace_id = @workspace AND NOT trashed"
	return db.Raw(`WITH RECURSIVE `+scopedRights(staffHoldings, scopes, "bool_or(permission = @view AND condition = 'ALL') AS view")+`
		SELECT page.id FROM pages AS page
		LEFT JOIN rights ON rights.scope_id = page.scope_id
		LEFT JOIN pages AS audience ON audience.id = page.audience_id
		WHERE page.workspace_id = @workspace AND page.deletion_id IS NULL AND `+staffHoldings.eligible+`
		AND CASE WHEN audience.id IS NULL THEN rights.view ELSE audience.owner_id = @user
			OR EXISTS (SELECT FROM page_people WHERE page_id = audience.id AND page_people.user_id = @user AND permission = @view) END`,
		map[string]any{"user": actor.UserID, "identity": actor.Identity, "workspace": workspaceID, "view": biz.ViewPage})
}

// ViewsPage implements biz.PageContentSnapshot.
func (s *Store) ViewsPage(ctx context.Context, actor biz.Actor, workspaceID, pageID string) (bool, error) {
	db := s.db.WithContext(ctx)
	var views bool
	err := db.Raw("SELECT EXISTS (SELECT FROM (?) AS visible WHERE id = ?)", VisiblePages(db, actor, workspaceID), pageID).Scan(&views).Error
	return views, err
}

// WithPageSnapshot implements biz.PageRepo.
func (s *Store) WithPageSnapshot(ctx context.Context, fn func(biz.PageSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithPageTransaction runs fn in a transaction covering the pages of a workspace and the access
// to them.
func (s *Store) WithPageTransaction(ctx context.Context, fn func(biz.PageWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// Page implements biz.PageAccessReader.
func (s *Store) Page(ctx context.Context, workspaceID, id string) (biz.Page, error) {
	db := s.db.WithContext(ctx)
	found, err := findPages(db, currentPages(db, workspaceID).Where("pages.id = ?", id))
	if err != nil {
		return biz.Page{}, err
	}
	if len(found) == 0 {
		return biz.Page{}, biz.NotFound
	}
	return found[0], nil
}

// Pages implements biz.TreeSnapshot.
func (s *Store) Pages(ctx context.Context, workspaceID string) ([]biz.Page, error) {
	db := s.db.WithContext(ctx)
	return findPages(db, currentPages(db, workspaceID).Order(inOrder))
}

// PagesByID implements the reading of favorites in biz.NavigationSnapshot.
func (s *Store) PagesByID(ctx context.Context, workspaceID string, ids []string) ([]biz.Page, error) {
	db := s.db.WithContext(ctx)
	return findPages(db, currentPages(db, workspaceID).Where("pages.id = ANY(?::uuid[])", anyOf(wellFormed(ids))))
}

// PagesAbove implements the reading of breadcrumbs in biz.PageSnapshot.
func (s *Store) PagesAbove(ctx context.Context, workspaceID string, ids []string) (map[string]biz.Page, error) {
	db := s.db.WithContext(ctx)
	found, err := findPages(db, currentPages(db, workspaceID).Where(`pages.id IN (WITH RECURSIVE above AS (
			SELECT parent_id FROM pages WHERE workspace_id = ? AND id = ANY(?::uuid[])
			UNION SELECT pages.parent_id FROM pages JOIN above ON pages.id = above.parent_id
		) SELECT parent_id FROM above WHERE parent_id IS NOT NULL)`, workspaceID, anyOf(ids)))
	above := make(map[string]biz.Page, len(found))
	for _, p := range found {
		above[p.ID] = p
	}
	return above, err
}

// FindPages implements biz.PageSnapshot.
func (s *Store) FindPages(ctx context.Context, actor biz.Actor, workspaceID, query string, offset, limit int) ([]biz.Page, int, error) {
	db := s.db.WithContext(ctx)
	matching := func() *gorm.DB {
		return currentPages(db, workspaceID).Where("pages.id IN (?)", VisiblePages(db, actor, workspaceID)).
			Where("pages.title ILIKE @part OR pages.id IN (SELECT page_id FROM page_texts WHERE workspace_id = @workspace AND text ILIKE @part)",
				map[string]any{"part": likePattern(query), "workspace": workspaceID})
	}
	var count int64
	if err := matching().Count(&count).Error; err != nil {
		return nil, 0, err
	}
	found, err := findPages(db, matching().Order("lower(pages.title), pages.id").Offset(offset).Limit(limit))
	return found, int(count), err
}

// VisitedPages implements biz.PageSnapshot.
func (s *Store) VisitedPages(ctx context.Context, actor biz.Actor, workspaceID string, limit int) ([]biz.VisitedPage, error) {
	db := s.db.WithContext(ctx)
	var visits []struct {
		PageID   string
		OpenedAt time.Time
	}
	err := db.Table("page_visits").Where("workspace_id = ? AND user_id = ? AND page_id IN (?)", workspaceID, actor.UserID, VisiblePages(db, actor, workspaceID)).
		Order("opened_at DESC, page_id").Limit(limit).Scan(&visits).Error
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(visits))
	for i, v := range visits {
		ids[i] = v.PageID
	}
	found, err := s.PagesByID(ctx, workspaceID, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]biz.Page, len(found))
	for _, p := range found {
		byID[p.ID] = p
	}
	visited := make([]biz.VisitedPage, len(visits))
	for i, v := range visits {
		visited[i] = biz.VisitedPage{Page: byID[v.PageID], OpenedAt: v.OpenedAt}
	}
	return visited, nil
}

// SaveVisit implements biz.PageRepo.
func (s *Store) SaveVisit(ctx context.Context, workspaceID, userID, pageID string, at time.Time) error {
	err := s.db.WithContext(ctx).Exec(`INSERT INTO page_visits (user_id, page_id, workspace_id, opened_at) VALUES (?, ?, ?, ?)
		ON CONFLICT (user_id, page_id) DO UPDATE SET opened_at = GREATEST(page_visits.opened_at, excluded.opened_at)`, userID, pageID, workspaceID, at).Error
	if errors.Is(err, gorm.ErrForeignKeyViolated) {
		return biz.NotFound
	}
	return err
}

// PagePeople implements biz.PageSnapshot.
func (s *Store) PagePeople(ctx context.Context, pageID string) ([]biz.PagePerson, error) {
	var rows []struct{ UserID, Name, Email, Permission string }
	err := s.db.WithContext(ctx).Table("page_people").Select("users.id AS user_id, users.name, users.email, page_people.permission").
		Joins("JOIN users ON users.id = page_people.user_id").Where("page_id = ?", pageID).
		Order("users.name, users.id, " + byPermission).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	var people []biz.PagePerson
	for _, row := range rows {
		if len(people) == 0 || people[len(people)-1].UserID != row.UserID {
			people = append(people, biz.PagePerson{UserID: row.UserID, Name: row.Name, Email: row.Email})
		}
		person := &people[len(people)-1]
		person.Rights = append(person.Rights, row.Permission)
	}
	return people, nil
}

func (w workspaceWriter) MemberWorkspace(ctx context.Context, id, userID string) (biz.Workspace, error) {
	return (&Store{db: w.tx}).MemberWorkspace(ctx, id, userID)
}

func (w workspaceWriter) AllProjects(ctx context.Context, workspaceID string) ([]biz.Project, error) {
	return (&Store{db: w.tx}).AllProjects(ctx, workspaceID)
}

func (w workspaceWriter) Page(ctx context.Context, workspaceID, id string) (biz.Page, error) {
	return (&Store{db: w.tx}).Page(ctx, workspaceID, id)
}

func (w workspaceWriter) PagesByID(ctx context.Context, workspaceID string, ids []string) ([]biz.Page, error) {
	return (&Store{db: w.tx}).PagesByID(ctx, workspaceID, ids)
}

func (w workspaceWriter) PagesAbove(ctx context.Context, workspaceID string, ids []string) (map[string]biz.Page, error) {
	return (&Store{db: w.tx}).PagesAbove(ctx, workspaceID, ids)
}

func (w workspaceWriter) PagePeople(ctx context.Context, pageID string) ([]biz.PagePerson, error) {
	return (&Store{db: w.tx}).PagePeople(ctx, pageID)
}

// inPlace narrows query on pages to those that lie directly in the place, which is "scope_id"
// for a project or folder.
func inPlace(query *gorm.DB, place biz.PagePlace) *gorm.DB {
	if place.Kind == biz.PageResource {
		return query.Where("pages.parent_id = ?", place.ID)
	}
	return query.Where("pages.scope_id = ? AND pages.parent_id IS NULL", place.ID)
}

// SiblingPages implements biz.PageWriter.
func (w workspaceWriter) SiblingPages(ctx context.Context, workspaceID string, place biz.PagePlace) ([]biz.Page, error) {
	tx := w.tx.WithContext(ctx)
	return findPages(tx, inPlace(currentPages(tx, workspaceID), place).Order(inOrder))
}

// pageNeighbors is workspaceWriter.neighbors for the pages in the place.
func (w workspaceWriter) pageNeighbors(ctx context.Context, workspaceID string, place biz.PagePlace) ([]neighbor, error) {
	var found []neighbor
	err := inPlace(w.tx.WithContext(ctx).Table("pages").Select("id, position, deletion_id IS NOT NULL AS trashed").Where("workspace_id = ?", workspaceID), place).
		Order(inOrder).Scan(&found).Error
	return found, err
}

// InsertPage implements biz.PageWriter.
func (w workspaceWriter) InsertPage(ctx context.Context, p biz.Page) error {
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: p.WorkspaceID, EventGroup: "page", ResourceID: p.ID, Action: "created", ProjectID: p.ProjectID, PageID: p.ID})
	neighbors, err := w.pageNeighbors(ctx, p.WorkspaceID, p.Place())
	if err != nil {
		return err
	}
	position := 0
	if len(neighbors) > 0 {
		position = neighbors[len(neighbors)-1].Position + 1
	}
	row := page{ID: p.ID, WorkspaceID: p.WorkspaceID, ProjectID: p.ProjectID, ScopeID: p.ScopeID, ParentID: nullable(p.ParentID), Position: position,
		Title: p.Title, Icon: p.Icon, Visibility: p.Visibility, OwnerID: nullable(p.OwnerID)}
	if p.Audience != nil {
		row.AudienceID = &p.Audience.PageID
	}
	recordOf(w.tx).notePages(p.ID)
	tx := w.tx.WithContext(ctx)
	if err := tx.Create(&row).Error; err != nil {
		return err
	}
	return follow(tx, p.WorkspaceID, biz.Subject{PageID: p.ID}, p.OwnerID)
}

// UpdatePage implements biz.PageWriter.
func (w workspaceWriter) UpdatePage(ctx context.Context, p biz.Page) error {
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: p.WorkspaceID, EventGroup: "page", ResourceID: p.ID, Action: "updated", ProjectID: p.ProjectID, PageID: p.ID})
	recordOf(w.tx).notePages(p.ID)
	return w.tx.WithContext(ctx).Table("pages").Where("id = ?", p.ID).
		UpdateColumns(map[string]any{"title": p.Title, "icon": p.Icon, "updated_at": nextUpdate()}).Error
}

// PlacePage implements biz.PageWriter.
func (w workspaceWriter) PlacePage(ctx context.Context, p biz.Page, siblings []string) error {
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: p.WorkspaceID, EventGroup: "page", PageID: p.ID, ResourceID: p.ID, Action: "moved"})
	if err := w.noteBranch(ctx, p.WorkspaceID, p.ID); err != nil {
		return err
	}
	neighbors, err := w.pageNeighbors(ctx, p.WorkspaceID, p.Place())
	if err != nil {
		return err
	}
	tx := w.tx.WithContext(ctx)
	if err := tx.Table("pages").Where("id = ?", p.ID).UpdateColumns(map[string]any{"project_id": p.ProjectID, "scope_id": p.ScopeID,
		"parent_id": nullable(p.ParentID), "updated_at": nextUpdate()}).Error; err != nil {
		return err
	}
	if err := settleBranch(tx, p.ID); err != nil {
		return err
	}
	ids, err := branchPages(tx, p.ID, true)
	if err != nil {
		return err
	}
	// What went to the Trash from below the page belongs to its project.
	if err := tx.Exec("UPDATE deletions SET project_id = ? WHERE workspace_id = ? AND resource_id = ANY(?::uuid[]) AND project_id <> ?",
		p.ProjectID, p.WorkspaceID, anyOf(ids), p.ProjectID).Error; err != nil {
		return err
	}
	// The neighbors did not change themselves, so they keep updated_at.
	return tx.Exec(`UPDATE pages SET position = place.number - 1
		FROM unnest(?::uuid[]) WITH ORDINALITY AS place (id, number)
		WHERE pages.workspace_id = ? AND pages.id = place.id AND position <> place.number - 1`,
		anyOf(withTrashed(neighbors, siblings, p.ID)), p.WorkspaceID).Error
}

// SetPageAudience implements biz.PageWriter.
func (w workspaceWriter) SetPageAudience(ctx context.Context, p biz.Page) error {
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: p.WorkspaceID, EventGroup: "page", PageID: p.ID, ResourceID: p.ID, Action: "visibility_changed"})
	if err := w.noteBranch(ctx, p.WorkspaceID, p.ID); err != nil {
		return err
	}
	tx := w.tx.WithContext(ctx)
	if err := tx.Where("page_id = ?", p.ID).Delete(&pagePerson{}).Error; err != nil {
		return err
	}
	if p.Visibility == biz.RestrictedPage {
		var people []pagePerson
		for userID, permissions := range p.Audience.People {
			for _, permission := range permissions {
				people = append(people, pagePerson{PageID: p.ID, WorkspaceID: p.WorkspaceID, UserID: userID, Permission: permission})
			}
		}
		if len(people) > 0 {
			if err := tx.Create(&people).Error; err != nil {
				return err
			}
		}
	}
	changes := map[string]any{"visibility": p.Visibility, "audience_id": nil, "updated_at": nextUpdate()}
	if p.Visibility != biz.InheritedPage {
		changes["audience_id"] = p.ID
	}
	if err := tx.Table("pages").Where("id = ?", p.ID).UpdateColumns(changes).Error; err != nil {
		return err
	}
	return settleBranch(tx, p.ID)
}

// settleBranch gives the page with id and everything below it, also in the Trash, the project,
// the scope and the audience that follow from the parent and the visibility of each. The page
// itself has to have the project and the scope already when it has no parent. Whatever changes
// a parent or a visibility calls it.
func settleBranch(tx *gorm.DB, id string) error {
	return tx.Exec(`WITH RECURSIVE branch AS (
			SELECT top.id, COALESCE(parent.project_id, top.project_id) AS project_id, COALESCE(parent.scope_id, top.scope_id) AS scope_id,
				CASE top.visibility WHEN 'inherited' THEN parent.audience_id ELSE top.id END AS audience_id
			FROM pages AS top LEFT JOIN pages AS parent ON parent.id = top.parent_id WHERE top.id = ?
			UNION ALL
			SELECT below.id, branch.project_id, branch.scope_id, CASE below.visibility WHEN 'inherited' THEN branch.audience_id ELSE below.id END
			FROM pages AS below JOIN branch ON below.parent_id = branch.id
		)
		UPDATE pages SET project_id = branch.project_id, scope_id = branch.scope_id, audience_id = branch.audience_id
		FROM branch WHERE pages.id = branch.id
			AND (pages.project_id, pages.scope_id, pages.audience_id) IS DISTINCT FROM (branch.project_id, branch.scope_id, branch.audience_id)`, id).Error
}

// branchPages returns the IDs of the page with id and of everything below it. Without all it leaves out
// what is in the Trash.
func branchPages(tx *gorm.DB, id string, all bool) ([]string, error) {
	var ids []string
	err := tx.Raw(`WITH RECURSIVE branch AS (
			SELECT id FROM pages WHERE id = @id
			UNION SELECT below.id FROM pages AS below JOIN branch ON below.parent_id = branch.id WHERE @all OR below.deletion_id IS NULL
		) SELECT id FROM branch`, map[string]any{"id": id, "all": all}).Scan(&ids).Error
	return ids, err
}

// PagesBelow implements biz.PageWriter.
func (w workspaceWriter) PagesBelow(ctx context.Context, workspaceID, id string) ([]biz.PlacedPage, error) {
	tx := w.tx.WithContext(ctx)
	ids, err := branchPages(tx, id, true)
	if err != nil {
		return nil, err
	}
	placed, err := placedPages(tx, workspaceID, ids)
	delete(placed, id)
	return slices.Collect(maps.Values(placed)), err
}

// noteBranch names the page with id and everything below it that is not in the Trash, whose place, audience
// or existence the transaction is about to change, and keeps who may view them until then.
func (w workspaceWriter) noteBranch(ctx context.Context, workspaceID, id string) error {
	tx := w.tx.WithContext(ctx)
	ids, err := branchPages(tx, id, false)
	if err != nil {
		return err
	}
	return notePagesBefore(tx, workspaceID, ids)
}

// TrashPage implements biz.TrashWriter.
func (w workspaceWriter) TrashPage(ctx context.Context, d biz.Deletion) error {
	tx := w.tx.WithContext(ctx)
	ids, err := branchPages(tx, d.ResourceID, false)
	if err != nil {
		return err
	}
	if err := notePagesBefore(tx, d.WorkspaceID, ids); err != nil {
		return err
	}
	row := newDeletionRow(d)
	if err := tx.Create(&row).Error; err != nil {
		return err
	}
	return tx.Exec("UPDATE pages SET deletion_id = ? WHERE id = ANY(?::uuid[])", d.ID, anyOf(ids)).Error
}

// UntrashPage implements biz.TrashWriter.
func (w workspaceWriter) UntrashPage(ctx context.Context, d biz.Deletion) error {
	tx := w.tx.WithContext(ctx)
	var ids []string
	if err := tx.Table("pages").Where("deletion_id = ?", d.ID).Pluck("id", &ids).Error; err != nil {
		return err
	}
	recordOf(tx).notePages(ids...)
	if err := tx.Table("pages").Where("id = ?", d.ResourceID).UpdateColumn("updated_at", nextUpdate()).Error; err != nil {
		return err
	}
	if err := tx.Table("pages").Where("deletion_id = ?", d.ID).UpdateColumn("deletion_id", nil).Error; err != nil {
		return err
	}
	return tx.Where("id = ?", d.ID).Delete(&deletion{}).Error
}

// purgePage removes the page of d with everything below it, also what was in the Trash before.
func purgePage(tx *gorm.DB, d biz.Deletion) error {
	ids, err := branchPages(tx, d.ResourceID, true)
	if err != nil {
		return err
	}
	if err := notePagesBefore(tx, d.WorkspaceID, ids); err != nil {
		return err
	}
	if err := tx.Exec("DELETE FROM pages WHERE id = ANY(?::uuid[])", anyOf(ids)).Error; err != nil {
		return err
	}
	return tx.Exec("DELETE FROM deletions WHERE workspace_id = ? AND resource_id = ANY(?::uuid[])", d.WorkspaceID, anyOf(ids)).Error
}

// notePagesBefore is noteItemsBefore for pages.
func notePagesBefore(tx *gorm.DB, workspaceID string, ids []string) error {
	r := recordOf(tx)
	r.notePages(ids...)
	if len(r.pages) > biz.MaxLiveItems {
		return nil
	}
	found, err := findPages(tx, storedPages(tx, workspaceID).Where("pages.id = ANY(?::uuid[])", anyOf(ids)))
	if err != nil {
		return err
	}
	if r.pagesBefore == nil {
		r.pagesBefore = map[string]biz.PageAccess{}
	}
	for _, p := range found {
		if _, known := r.pagesBefore[p.ID]; !known {
			r.pagesBefore[p.ID] = p.PageAccess
		}
	}
	return nil
}

// placedPages returns the pages with ids that are stored, also those in the Trash.
func placedPages(tx *gorm.DB, workspaceID string, ids []string) (map[string]biz.PlacedPage, error) {
	found, err := findPages(tx, storedPages(tx, workspaceID).Where("pages.id = ANY(?::uuid[])", anyOf(ids)))
	if err != nil {
		return nil, err
	}
	var trashed []string
	if err := tx.Table("pages").Where("id = ANY(?::uuid[]) AND deletion_id IS NOT NULL", anyOf(ids)).Pluck("id", &trashed).Error; err != nil {
		return nil, err
	}
	placed := make(map[string]biz.PlacedPage, len(found))
	for _, p := range found {
		placed[p.ID] = biz.PlacedPage{PageAccess: p.PageAccess}
	}
	for _, id := range trashed {
		p := placed[id]
		p.Trashed = true
		placed[id] = p
	}
	return placed, nil
}
