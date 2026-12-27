package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type projectNode struct {
	ID, WorkspaceID, ProjectID string
	Kind                       biz.NodeKind
	ParentID                   *string
	Position                   int
	Name, Icon                 string
	WorkflowID, CreatedBy      *string
	CreatedAt, UpdatedAt       time.Time
}

func (row projectNode) entity() biz.Node {
	return biz.Node{ID: row.ID, WorkspaceID: row.WorkspaceID, ProjectID: row.ProjectID, Kind: row.Kind, ParentID: valueOf(row.ParentID),
		Name: row.Name, Icon: row.Icon, WorkflowID: valueOf(row.WorkflowID), CreatedBy: valueOf(row.CreatedBy), CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}

// projectNodes selects the folders and lists of the workspace, except those in the
// Trash. Everything that reads them starts here.
func projectNodes(db *gorm.DB, workspaceID string) *gorm.DB {
	return db.Model(&projectNode{}).Where("project_nodes.workspace_id = ? AND project_nodes.deletion_id IS NULL", workspaceID)
}

// WithTreeSnapshot implements biz.TreeRepo.
func (s *Store) WithTreeSnapshot(ctx context.Context, fn func(biz.TreeSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithTreeTransaction runs fn in a transaction covering the trees of a workspace
// and the access to them.
func (s *Store) WithTreeTransaction(ctx context.Context, fn func(biz.TreeWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// Node implements the reading of one node in biz.TreeSnapshot.
func (s *Store) Node(ctx context.Context, workspaceID string, kind biz.NodeKind, id string) (biz.Node, error) {
	var row projectNode
	err := projectNodes(s.db.WithContext(ctx), workspaceID).Where("kind = ? AND id = ?", kind, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.Node{}, biz.NotFound
	}
	return row.entity(), err
}

// Nodes implements the reading of whole trees in biz.TreeSnapshot.
func (s *Store) Nodes(ctx context.Context, workspaceID, projectID string) ([]biz.Node, error) {
	query := projectNodes(s.db.WithContext(ctx), workspaceID)
	if projectID != "" {
		query = query.Where("project_id = ?", projectID)
	}
	var rows []projectNode
	if err := query.Order("position, id").Find(&rows).Error; err != nil {
		return nil, err
	}
	nodes := make([]biz.Node, len(rows))
	for i, row := range rows {
		nodes[i] = row.entity()
	}
	return nodes, nil
}

func (w workspaceWriter) Node(ctx context.Context, workspaceID string, kind biz.NodeKind, id string) (biz.Node, error) {
	return (&Store{db: w.tx}).Node(ctx, workspaceID, kind, id)
}

func (w workspaceWriter) Nodes(ctx context.Context, workspaceID, projectID string) ([]biz.Node, error) {
	return (&Store{db: w.tx}).Nodes(ctx, workspaceID, projectID)
}

// InsertNode and PlaceNode are the only places that give a folder its scope and
// the scope its parent, so that access follows the tree.
func (w workspaceWriter) InsertNode(ctx context.Context, n biz.Node) error {
	if n.Kind == biz.FolderNode {
		if err := w.InsertScope(ctx, n.WorkspaceID, biz.Scope{ID: n.ID, Kind: biz.FolderScope, ParentID: n.HolderID()}); err != nil {
			return err
		}
	}
	neighbors, err := w.neighbors(ctx, n)
	if err != nil {
		return err
	}
	position := 0
	if len(neighbors) > 0 {
		position = neighbors[len(neighbors)-1].Position + 1
	}
	return w.tx.WithContext(ctx).Create(&projectNode{ID: n.ID, WorkspaceID: n.WorkspaceID, ProjectID: n.ProjectID, Kind: n.Kind,
		ParentID: nullable(n.ParentID), Position: position, Name: n.Name, Icon: n.Icon, WorkflowID: nullable(n.WorkflowID), CreatedBy: nullable(n.CreatedBy)}).Error
}

// neighbor is a node that shares its parent with another.
type neighbor struct {
	ID       string
	Position int
	Trashed  bool
}

// neighbors returns the nodes with the parent of n in their order, also n itself
// and those in the Trash. Each keeps a position of its own there. A restore only
// has to end the deletion then, and the node is back between its former neighbors.
func (w workspaceWriter) neighbors(ctx context.Context, n biz.Node) ([]neighbor, error) {
	var found []neighbor
	err := w.tx.WithContext(ctx).Raw(`SELECT id, position, deletion_id IS NOT NULL AS trashed FROM project_nodes
		WHERE workspace_id = ? AND project_id = ? AND parent_id IS NOT DISTINCT FROM ?::uuid
		ORDER BY position, id`, n.WorkspaceID, n.ProjectID, nullable(n.ParentID)).Scan(&found).Error
	return found, err
}

// withTrashed adds the neighbors in the Trash to siblings, which are the others in
// their new order. Each stays behind the one that it followed, and leading ones stay
// first. The node with movedID takes none along.
func withTrashed(neighbors []neighbor, siblings []string, movedID string) []string {
	followers := map[string][]string{}
	leader := ""
	for _, n := range neighbors {
		switch {
		case n.Trashed:
			followers[leader] = append(followers[leader], n.ID)
		case n.ID != movedID:
			leader = n.ID
		}
	}
	ordered := followers[""]
	for _, id := range siblings {
		ordered = append(append(ordered, id), followers[id]...)
	}
	return ordered
}

func (w workspaceWriter) UpdateNode(ctx context.Context, n biz.Node) error {
	return projectNodes(w.tx.WithContext(ctx), n.WorkspaceID).Where("id = ?", n.ID).
		UpdateColumns(map[string]any{"name": n.Name, "icon": n.Icon, "workflow_id": nullable(n.WorkflowID), "updated_at": nextUpdate()}).Error
}

func (w workspaceWriter) PlaceNode(ctx context.Context, n biz.Node, siblings []string) error {
	neighbors, err := w.neighbors(ctx, n)
	if err != nil {
		return err
	}
	tx := w.tx.WithContext(ctx)
	if n.Kind == biz.FolderNode {
		err := tx.Model(&accessScope{}).Where("workspace_id = ? AND id = ?", n.WorkspaceID, n.ID).Update("parent_id", n.HolderID()).Error
		if err != nil {
			return err
		}
	}
	err = projectNodes(tx, n.WorkspaceID).Where("id = ?", n.ID).
		UpdateColumns(map[string]any{"parent_id": nullable(n.ParentID), "updated_at": nextUpdate()}).Error
	if err != nil {
		return err
	}
	// The neighbors did not change themselves, so they keep updated_at.
	return tx.Exec(`UPDATE project_nodes SET position = place.number - 1
		FROM unnest(?::uuid[]) WITH ORDINALITY AS place (id, number)
		WHERE project_nodes.workspace_id = ? AND project_nodes.id = place.id AND position <> place.number - 1`,
		anyOf(withTrashed(neighbors, siblings, n.ID)), n.WorkspaceID).Error
}
