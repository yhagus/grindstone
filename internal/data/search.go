package data

import (
	"context"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// SearchWorkspace decides visibility and reads the results and their total in one snapshot.
func (s *Store) SearchWorkspace(ctx context.Context, actor biz.Actor, workspaceID string, search biz.WorkspaceSearch) (found []biz.SearchResult, total int, err error) {
	err = s.WithAccessSnapshot(ctx, func(db *gorm.DB, snapshot *Store) error {
		workspace, err := snapshot.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		scopes, err := biz.Navigation(ctx, snapshot, actor, workspace.ID, nil)
		if err != nil {
			return err
		}
		var reached, paths []string
		for _, scope := range scopes {
			if scope.PathOnly {
				paths = append(paths, scope.ID)
			} else {
				reached = append(reached, scope.ID)
			}
		}
		// The title and key are open with the work item. Seeing a module or a cycle
		// through it also needs the field, as in visibleSetItems.
		access := workItemAccess
		access.Open = map[string]string{"project_id": "record.project_id"}
		access.ViewField = biz.ViewWorkItemField
		access.Fields = map[string]string{biz.CyclesField: "true", biz.ModulesField: "true"}
		var rows []struct {
			Result biz.SearchResult `gorm:"embedded"`
			Total  int
		}
		err = db.Raw(searchSQL, map[string]any{
			"pages": VisiblePages(db, actor, workspace.ID), "recent": anyOf(search.RecentIDs),
			"items":   VisibleRecords(db, actor, workspace.ID, access),
			"facts":   visibleFacts(db, actor, workspace.ID, recordedFacts(db).Where("was_at_end")).Select("fact.cycle_id"),
			"reached": anyOf(reached), "paths": anyOf(paths), "user": actor.UserID,
			"workspace": workspace.ID, "query": search.Query, "identifier": search.Identifier, "number": search.Number,
		}).Scan(&rows).Error
		for _, row := range rows {
			found = append(found, row.Result)
			total = row.Total
		}
		return err
	})
	return found, total, err
}

// Only the last word is a prefix. PostgreSQL quotes the words before the prefix operator
// is appended, so no punctuation typed by a user can supply a query operator.
const searchSQL = `WITH terms AS (
	SELECT (NULLIF(phraseto_tsquery('simple', @query)::text, '') || ':*')::tsquery AS phrase
), visible_items AS (@items), items AS NOT MATERIALIZED (
	SELECT w.id, w.title, naming.identifier || '-' || current_key.number AS key
	FROM work_items AS w JOIN visible_items AS visible ON visible.id = w.id
	JOIN work_item_keys AS current_key ON current_key.item_id = w.id AND current_key.is_current
	JOIN project_identifiers AS naming ON naming.project_id = w.project_id AND naming.is_current
	WHERE w.workspace_id = @workspace AND w.deletion_id IS NULL
), documents AS NOT MATERIALIZED (
	SELECT p.id, p.title FROM pages AS p JOIN (@pages) AS visible ON visible.id = p.id
	WHERE p.workspace_id = @workspace AND p.deletion_id IS NULL
), exact AS (
	SELECT given.item_id FROM work_item_keys AS given
	JOIN project_identifiers AS naming ON naming.project_id = given.project_id
	WHERE naming.workspace_id = @workspace AND naming.identifier = @identifier AND given.number = @number
), passages AS (
	SELECT part.page_id, min(part.start_at) AS start_at
	FROM page_search_parts AS part JOIN documents ON documents.id = part.page_id
	CROSS JOIN terms WHERE part.words @@ phrase GROUP BY part.page_id
), current_text AS (
	SELECT written.page_id, substr(written.text, passages.start_at, 8400) AS excerpt
	FROM passages JOIN page_texts AS written ON written.page_id = passages.page_id
	JOIN page_documents AS doc ON doc.page_id = written.page_id AND doc.revision = written.revision
), nodes AS NOT MATERIALIZED (
	SELECT n.id, n.kind, n.name FROM project_nodes AS n WHERE n.workspace_id = @workspace AND n.deletion_id IS NULL
	AND CASE WHEN n.kind = 'folder' THEN n.id ELSE COALESCE(n.parent_id, n.project_id) END = ANY(CAST(@reached AS uuid[]))
), matches(kind, id, title, key, body, project_id, item_id, page_id, priority) AS (
	SELECT 'work_item', id, title, key, NULL::text, NULL::uuid, NULL::uuid, NULL::uuid, CASE WHEN exact.item_id IS NULL THEN 1 ELSE 0 END
	FROM items CROSS JOIN terms LEFT JOIN exact ON exact.item_id = items.id
	WHERE exact.item_id IS NOT NULL OR to_tsvector('simple', title) @@ phrase OR id = ANY(CAST(@recent AS uuid[]))
	UNION ALL
	SELECT 'page', id, title, '', excerpt, NULL, NULL, NULL, CASE WHEN excerpt IS NULL THEN 1 ELSE 2 END
	FROM documents CROSS JOIN terms LEFT JOIN current_text ON current_text.page_id = documents.id
	WHERE excerpt IS NOT NULL OR to_tsvector('simple', title) @@ phrase OR id = ANY(CAST(@recent AS uuid[]))
	UNION ALL
	SELECT 'comment', c.id, COALESCE(i.title, p.title), i.key, c.body, NULL, c.item_id, c.page_id, 3
	FROM work_item_comments AS c CROSS JOIN terms
	LEFT JOIN items AS i ON i.id = c.item_id LEFT JOIN documents AS p ON p.id = c.page_id
	WHERE c.workspace_id = @workspace AND c.deleted_at IS NULL AND (i.id IS NOT NULL OR p.id IS NOT NULL)
	AND (to_tsvector('simple', c.body) @@ phrase OR c.id = ANY(CAST(@recent AS uuid[])))
	UNION ALL
	SELECT 'project', p.id, p.name, naming.identifier, NULL, NULL, NULL, NULL, 1
	FROM projects AS p JOIN project_identifiers AS naming ON naming.project_id = p.id AND naming.is_current
	CROSS JOIN terms
	WHERE p.workspace_id = @workspace AND p.id = ANY(CAST(@reached AS uuid[]))
	AND (to_tsvector('simple', p.name) @@ phrase OR p.id = ANY(CAST(@recent AS uuid[]))
		OR p.id IN (SELECT project_id FROM project_identifiers WHERE workspace_id = @workspace AND identifier = upper(@query)))
	UNION ALL
	SELECT kind, id, name, '', NULL, NULL, NULL, NULL, 1 FROM nodes CROSS JOIN terms
	WHERE to_tsvector('simple', name) @@ phrase OR id = ANY(CAST(@recent AS uuid[]))
	UNION ALL
	SELECT 'member', m.id, u.name, '', NULL, NULL, NULL, NULL, 1
	FROM workspace_memberships AS m JOIN users AS u ON u.id = m.user_id CROSS JOIN terms
	WHERE m.workspace_id = @workspace AND (to_tsvector('simple', u.name) @@ phrase OR m.id = ANY(CAST(@recent AS uuid[])))
	UNION ALL
	SELECT 'view', v.id, v.name, '', NULL, v.project_id, NULL, NULL, 1
	FROM saved_views AS v CROSS JOIN terms
	WHERE v.workspace_id = @workspace AND (v.personal_to IS NULL OR v.personal_to = @user)
	AND (v.project_id IS NULL OR v.project_id = ANY(CAST(@reached AS uuid[])))
	AND (v.node_id IS NULL OR v.node_id IN (SELECT id FROM nodes))
	AND (to_tsvector('simple', v.name) @@ phrase OR v.id = ANY(CAST(@recent AS uuid[])))
	UNION ALL
	SELECT 'module', m.id, m.name, '', NULL, m.project_id, NULL, NULL, 1
	FROM modules AS m CROSS JOIN terms
	WHERE m.workspace_id = @workspace AND (m.project_id = ANY(CAST(@reached AS uuid[]))
		OR m.id IN (SELECT module_id FROM module_items JOIN visible_items AS i ON i.id = item_id AND i.modules))
	AND (to_tsvector('simple', m.name) @@ phrase OR m.id = ANY(CAST(@recent AS uuid[])))
	UNION ALL
	SELECT 'cycle', c.id, c.name, '', NULL, c.project_id, NULL, NULL, 1
	FROM cycles AS c CROSS JOIN terms
	WHERE c.workspace_id = @workspace AND (c.project_id = ANY(CAST(@reached AS uuid[]))
		OR ((c.project_id = ANY(CAST(@paths AS uuid[])) OR c.project_id IN (SELECT project_id FROM visible_items))
			AND (c.id IN (SELECT cycle_id FROM cycle_memberships JOIN visible_items AS i ON i.id = item_id AND i.cycles WHERE removed_at IS NULL)
				OR c.id IN (@facts))))
	AND (to_tsvector('simple', c.name) @@ phrase OR c.id = ANY(CAST(@recent AS uuid[])))
), chosen AS (
	SELECT *, count(*) OVER () AS total FROM matches
	ORDER BY array_position(CAST(@recent AS uuid[]), id), priority, lower(title), id LIMIT 30
)
SELECT result.kind, result.id, title, key, result.project_id, item_id, page_id, total,
	CASE WHEN node.kind = 'folder' THEN node.id END AS folder_id,
	CASE WHEN node.kind = 'list' THEN node.id END AS list_id, v.in_my_work,
	CASE WHEN result.kind = 'member' THEN (
		SELECT count(*) FROM workspace_memberships AS m JOIN users AS u ON u.id = m.user_id
		WHERE m.workspace_id = @workspace AND (u.name, m.id) <= (result.title, result.id)
	) END AS member_position,
	left(CASE WHEN phrase IS NULL THEN body ELSE ts_headline('simple', body, phrase,
		'MaxWords=24, MinWords=8, StartSel="", StopSel=""') END, 240) AS snippet
FROM chosen AS result CROSS JOIN terms
LEFT JOIN saved_views AS v ON result.kind = 'view' AND v.id = result.id
LEFT JOIN project_nodes AS node ON node.id = v.node_id
ORDER BY array_position(CAST(@recent AS uuid[]), result.id), priority, lower(title), result.id`
