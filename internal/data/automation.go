package data

import (
	"context"
	"encoding/json"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

// automationIdentity acts for one rule, at the place that viewPlaceColumns describes.
type automationIdentity struct {
	ID, WorkspaceID   string
	ProjectID, NodeID *string
	Name              string
}

type automationRule struct {
	ID, WorkspaceID, IdentityID string
	Enabled                     bool
	Definition                  biz.RuleDefinition `gorm:"serializer:json"`
	CreatedAt, UpdatedAt        time.Time
}

type automationGrant struct {
	IdentityID, Permission string
	Condition              biz.GrantCondition
	Target                 string
}

type automationExclusion struct {
	RuleID, WorkspaceID string
	ProjectID, NodeID   *string
}

// rulePlaceColumns returns project_id and node_id for the place, both nil for the workspace.
func rulePlaceColumns(p biz.RulePlace) (projectID, nodeID *string) {
	switch p.Kind {
	case biz.WorkspacePlace:
		return nil, nil
	case biz.ProjectPlace:
		return &p.ID, nil
	default:
		return nil, &p.ID
	}
}

// foundPlace is a biz.RulePlace as selectPlace reads it.
type foundPlace struct {
	PlaceKind    biz.PlaceKind
	PlaceID      string
	PlaceName    string
	PlaceScopeID string
	PlaceTrashed bool
}

func (row foundPlace) entity() biz.RulePlace {
	return biz.RulePlace{Kind: row.PlaceKind, ID: row.PlaceID, Name: row.PlaceName, ScopeID: row.PlaceScopeID, Trashed: row.PlaceTrashed}
}

// selectPlace adds the columns of a foundPlace to selected. "placed" is a table with
// workspace_id, project_id and node_id.
func selectPlace(query *gorm.DB, selected string) *gorm.DB {
	return query.Select(selected + `,
			COALESCE(node.kind, CASE WHEN project.id IS NULL THEN 'workspace' ELSE 'project' END) AS place_kind,
			COALESCE(node.id, project.id, placed.workspace_id) AS place_id, COALESCE(node.name, project.name, '') AS place_name,
			CASE node.kind WHEN 'list' THEN COALESCE(node.parent_id, node.project_id) ELSE COALESCE(node.id, project.id, placed.workspace_id) END AS place_scope_id,
			COALESCE(node.deletion_id, project.deletion_id) IS NOT NULL AS place_trashed`).
		Joins("LEFT JOIN projects AS project ON project.id = placed.project_id").
		Joins("LEFT JOIN project_nodes AS node ON node.id = placed.node_id")
}

// WithAutomationSnapshot implements biz.AutomationRepo.
func (s *Store) WithAutomationSnapshot(ctx context.Context, fn func(biz.AutomationSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithAutomationTransaction runs fn in a transaction covering the automation rules of a
// workspace.
func (s *Store) WithAutomationTransaction(ctx context.Context, fn func(biz.AutomationWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// AutomationRules implements biz.AutomationSnapshot.
func (s *Store) AutomationRules(ctx context.Context, workspaceID string, q biz.RuleQuery) ([]biz.AutomationRule, error) {
	db := s.db.WithContext(ctx)
	query := selectPlace(db.Table("automation_rules AS rule").Joins("JOIN automation_identities AS placed ON placed.id = rule.identity_id").Joins("LEFT JOIN incoming_webhooks AS hook ON hook.rule_id = rule.id"), "rule.*, placed.name AS name, hook.id AS incoming_id").
		Where("rule.workspace_id = ?", workspaceID).Order("rule.id")
	if q.IDs != nil {
		query = query.Where("rule.id = ANY(?::uuid[])", anyOf(q.IDs))
	}
	if q.PlaceIDs != nil {
		query = query.Where("COALESCE(placed.node_id, placed.project_id, placed.workspace_id) = ANY(?::uuid[])", anyOf(q.PlaceIDs))
	}
	if q.Triggers != nil {
		query = query.Where("rule.definition->'trigger'->>'kind' IN ?", q.Triggers)
	}
	var rows []struct {
		IncomingID *string
		Rule       automationRule `gorm:"embedded"`
		Name       string
		Place      foundPlace `gorm:"embedded"`
	}
	if err := query.Scan(&rows).Error; err != nil || len(rows) == 0 {
		return nil, err
	}
	rules, ids, identityIDs := make([]biz.AutomationRule, len(rows)), make([]string, len(rows)), make([]string, len(rows))
	// at has the position of each rule by its ID and by that of its identity.
	at := make(map[string]int, 2*len(rows))
	for i, row := range rows {
		r := row.Rule
		ids[i], identityIDs[i] = r.ID, r.IdentityID
		at[r.ID], at[r.IdentityID] = i, i
		rules[i] = biz.AutomationRule{IncomingID: valueOf(row.IncomingID), ID: r.ID, WorkspaceID: r.WorkspaceID, IdentityID: r.IdentityID, Name: row.Name, Place: row.Place.entity(), Enabled: r.Enabled,
			Definition: r.Definition, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
	}
	var grants []automationGrant
	if err := db.Where("identity_id = ANY(?::uuid[])", anyOf(identityIDs)).Order("permission, condition, target").Find(&grants).Error; err != nil {
		return nil, err
	}
	for _, g := range grants {
		i := at[g.IdentityID]
		rules[i].Grants = append(rules[i].Grants, biz.Grant{Permission: g.Permission, Condition: g.Condition, Target: g.Target})
	}
	var exclusions []struct {
		RuleID string
		Place  foundPlace `gorm:"embedded"`
	}
	err := selectPlace(db.Table("automation_exclusions AS placed"), "placed.rule_id").Where("placed.rule_id = ANY(?::uuid[])", anyOf(ids)).
		Order("place_name, place_id").Scan(&exclusions).Error
	for _, e := range exclusions {
		i := at[e.RuleID]
		rules[i].Exclusions = append(rules[i].Exclusions, e.Place.entity())
	}
	return rules, err
}

// RuleReferences implements biz.AutomationSnapshot.
func (s *Store) RuleReferences(ctx context.Context, workspaceID string, ids []string) (map[biz.RuleReference]string, error) {
	found := map[biz.RuleReference]string{}
	if len(ids) == 0 {
		return found, nil
	}
	var rows []struct {
		Kind        biz.ReferenceKind
		ID, ScopeID string
	}
	err := s.db.WithContext(ctx).Raw(`SELECT kind, id, scope_id FROM (
			SELECT 'status' AS kind, id, workspace_id AS scope_id FROM workflow_statuses WHERE workspace_id = @workspace
			UNION ALL SELECT 'type', id, workspace_id FROM work_item_types WHERE workspace_id = @workspace
			UNION ALL SELECT 'priority', id, workspace_id FROM work_item_priorities WHERE workspace_id = @workspace
			UNION ALL SELECT 'estimate', id, workspace_id FROM estimation_values WHERE workspace_id = @workspace
			UNION ALL SELECT 'person', user_id, workspace_id FROM workspace_memberships WHERE workspace_id = @workspace
			UNION ALL SELECT 'labels', id, project_id FROM project_labels WHERE workspace_id = @workspace
			UNION ALL SELECT 'cycles', id, project_id FROM cycles WHERE workspace_id = @workspace
			UNION ALL SELECT 'modules', id, project_id FROM modules WHERE workspace_id = @workspace
			UNION ALL SELECT 'project', id, id FROM projects WHERE workspace_id = @workspace AND deletion_id IS NULL
			UNION ALL SELECT 'list', id, COALESCE(parent_id, project_id) FROM project_nodes WHERE workspace_id = @workspace AND kind = 'list' AND deletion_id IS NULL
			UNION ALL SELECT 'work_item', id, scope_id FROM `+storedWorkItems+` AS item WHERE workspace_id = @workspace
		) AS reference WHERE id = ANY(CAST(@ids AS uuid[]))`, map[string]any{"workspace": workspaceID, "ids": anyOf(ids)}).Scan(&rows).Error
	for _, row := range rows {
		found[biz.RuleReference{Kind: row.Kind, ID: row.ID}] = row.ScopeID
	}
	return found, err
}

// excluding narrows the records of a to those outside the places.
func (a *RecordAccess) excluding(places []biz.RulePlace) {
	if len(places) == 0 {
		return
	}
	projects, nodes := []string{}, []string{}
	for _, p := range places {
		if p.Kind == biz.ProjectPlace {
			projects = append(projects, p.ID)
		} else {
			nodes = append(nodes, p.ID)
		}
	}
	a.Where += ` AND record.project_id <> ALL(CAST(@excluded_projects AS uuid[])) AND record.list_id NOT IN (WITH RECURSIVE below AS (
			SELECT id, project_id FROM project_nodes WHERE id = ANY(CAST(@excluded_nodes AS uuid[]))
			UNION
			SELECT inner_node.id, inner_node.project_id FROM project_nodes AS inner_node
			JOIN below ON inner_node.project_id = below.project_id AND inner_node.parent_id = below.id
		) SELECT id FROM below)`
	a.Args["excluded_projects"], a.Args["excluded_nodes"] = anyOf(projects), anyOf(nodes)
}

// ItemsMatchingForAll implements biz.AutomationSnapshot.
func (s *Store) ItemsMatchingForAll(ctx context.Context, actors []biz.Actor, workspaceID string, asked biz.ResolvedQuery, excluded []biz.RulePlace) ([]biz.ItemReference, int, error) {
	db := s.db.WithContext(ctx)
	matching := db.Table("(?) AS chosen", keyedWorkItems(db))
	for _, actor := range actors {
		q := newItemQuery(asked)
		q.access.excluding(excluded)
		q.access.NeedsFields = true
		where, err := q.wanted(asked)
		if err != nil {
			return nil, 0, err
		}
		matching = matching.Where("chosen.id IN (?)", q.matches(db, actor, workspaceID, where).Select("item.id"))
	}
	matching = matching.Session(&gorm.Session{})
	var total int64
	if err := matching.Count(&total).Error; err != nil || asked.Limit < 1 {
		return nil, int(total), err
	}
	var items []biz.ItemReference
	// IDs are UUIDv7, so they sort in the order of creation.
	err := matching.Select("chosen.id, chosen.key, chosen.title").Order("chosen.id DESC").Limit(asked.Limit).Scan(&items).Error
	return items, int(total), err
}

func (w workspaceWriter) AutomationRules(ctx context.Context, workspaceID string, q biz.RuleQuery) ([]biz.AutomationRule, error) {
	return (&Store{db: w.tx}).AutomationRules(ctx, workspaceID, q)
}

func (w workspaceWriter) RuleReferences(ctx context.Context, workspaceID string, ids []string) (map[biz.RuleReference]string, error) {
	return (&Store{db: w.tx}).RuleReferences(ctx, workspaceID, ids)
}

func (w workspaceWriter) ItemsMatchingForAll(ctx context.Context, actors []biz.Actor, workspaceID string, asked biz.ResolvedQuery, excluded []biz.RulePlace) ([]biz.ItemReference, int, error) {
	return (&Store{db: w.tx}).ItemsMatchingForAll(ctx, actors, workspaceID, asked, excluded)
}

func (w workspaceWriter) InsertAutomationRule(ctx context.Context, r biz.AutomationRule) error {
	tx := w.tx.WithContext(ctx)
	projectID, nodeID := rulePlaceColumns(r.Place)
	if err := tx.Create(&automationIdentity{ID: r.IdentityID, WorkspaceID: r.WorkspaceID, ProjectID: projectID, NodeID: nodeID, Name: r.Name}).Error; err != nil {
		return err
	}
	if err := insertAutomationGrants(tx, r); err != nil {
		return err
	}
	if err := tx.Create(&automationRule{ID: r.ID, WorkspaceID: r.WorkspaceID, IdentityID: r.IdentityID, Enabled: r.Enabled, Definition: r.Definition}).Error; err != nil {
		return err
	}
	for _, e := range r.Exclusions {
		if err := insertExclusion(tx, r, e); err != nil {
			return err
		}
	}
	return nil
}

func insertAutomationGrants(tx *gorm.DB, r biz.AutomationRule) error {
	if len(r.Grants) == 0 {
		return nil
	}
	rows := make([]automationGrant, len(r.Grants))
	for i, g := range r.Grants {
		rows[i] = automationGrant{IdentityID: r.IdentityID, Permission: g.Permission, Condition: g.Condition, Target: g.Target}
	}
	return tx.Create(&rows).Error
}

func insertExclusion(tx *gorm.DB, r biz.AutomationRule, place biz.RulePlace) error {
	projectID, nodeID := rulePlaceColumns(place)
	return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&automationExclusion{RuleID: r.ID, WorkspaceID: r.WorkspaceID, ProjectID: projectID, NodeID: nodeID}).Error
}

func (w workspaceWriter) UpdateAutomationRule(ctx context.Context, r biz.AutomationRule) error {
	tx := w.tx.WithContext(ctx)
	// A map of changes does not go through the serializer of the column.
	definition, err := json.Marshal(r.Definition)
	if err != nil {
		return err
	}
	if err := tx.Model(&automationIdentity{}).Where("id = ?", r.IdentityID).UpdateColumn("name", r.Name).Error; err != nil {
		return err
	}
	if err := tx.Where("identity_id = ?", r.IdentityID).Delete(&automationGrant{}).Error; err != nil {
		return err
	}
	if err := insertAutomationGrants(tx, r); err != nil {
		return err
	}
	return touchAutomationRule(tx, r.ID, map[string]any{"enabled": r.Enabled, "definition": string(definition)})
}

// touchAutomationRule stores the changes of the rule with id, which has a new revision then.
func touchAutomationRule(tx *gorm.DB, id string, changes map[string]any) error {
	changes["updated_at"] = nextUpdate()
	return tx.Model(&automationRule{}).Where("id = ?", id).UpdateColumns(changes).Error
}

func (w workspaceWriter) SetExclusion(ctx context.Context, r biz.AutomationRule, place biz.RulePlace, excluded bool) error {
	tx := w.tx.WithContext(ctx)
	if excluded {
		if err := insertExclusion(tx, r, place); err != nil {
			return err
		}
	} else if err := tx.Where("rule_id = ? AND COALESCE(node_id, project_id) = ?", r.ID, place.ID).Delete(&automationExclusion{}).Error; err != nil {
		return err
	}
	return touchAutomationRule(tx, r.ID, map[string]any{})
}

func (w workspaceWriter) DeleteAutomationRule(ctx context.Context, r biz.AutomationRule) error {
	return w.tx.WithContext(ctx).Where("workspace_id = ? AND id = ?", r.WorkspaceID, r.IdentityID).Delete(&automationIdentity{}).Error
}

// revokeAutomationField removes the grants for the field from every automation rule of the
// workspace. The rules get a new revision, and do nothing until somebody repairs them.
func revokeAutomationField(tx *gorm.DB, workspaceID, key string) error {
	return tx.Exec(`WITH revoked AS (
			DELETE FROM automation_grants USING automation_identities AS identity
			WHERE identity.id = automation_grants.identity_id AND identity.workspace_id = ? AND automation_grants.target = ?
			RETURNING automation_grants.identity_id
		)
		UPDATE automation_rules SET updated_at = GREATEST(?, updated_at + interval '1 microsecond') WHERE identity_id IN (SELECT identity_id FROM revoked)`,
		workspaceID, key, time.Now().UTC()).Error
}
