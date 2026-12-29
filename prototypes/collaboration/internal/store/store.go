// Package store keeps documents in PostgreSQL, the only place that decides
// whether an edit is saved and whether its author may save it.
package store

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"grindstone/prototypes/collaboration/internal/document"
)

//go:embed schema.sql
var schema string

var (
	// ErrSession is returned when the token names no current session.
	ErrSession = errors.New("session has ended")
	// ErrDenied is returned when the user may not do this to the document.
	ErrDenied = errors.New("access denied")
	// ErrNotFound is returned for a revision that does not exist.
	ErrNotFound = errors.New("not found")
)

// Role is what a user may do with a document.
type Role string

// An editor may also read.
const (
	Reader Role = "reader"
	Editor Role = "editor"
)

// Access is what one session may do with one document.
type Access struct {
	Token     string
	UserID    string
	UserName  string
	Role      Role
	ExpiresAt time.Time
}

// Stored is a saved update that brings a document from any earlier state to
// Seq. A snapshot is one that contains everything before it.
type Stored struct {
	Seq  int64
	Body []byte
}

// Revision is a retained version of a document.
type Revision struct {
	ID        int64         `json:"id"`
	Name      string        `json:"name"`
	UserID    string        `json:"userId"`
	CreatedAt time.Time     `json:"createdAt"`
	Content   document.Node `json:"content"`
}

// Store is safe for concurrent use.
type Store struct {
	pool *pgxpool.Pool
}

// Open connects to PostgreSQL and creates the prototype's tables.
func Open(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	// Two servers may start at once, and IF NOT EXISTS alone does not stop
	// them from creating the same table.
	if _, err := pool.Exec(ctx, "BEGIN; SELECT pg_advisory_xact_lock(81);"+schema+"COMMIT;"); err != nil {
		pool.Close()
		return nil, fmt.Errorf("create tables: %w", err)
	}
	return &Store{pool: pool}, nil
}

// Close releases the connections.
func (s *Store) Close() { s.pool.Close() }

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

const currentAccess = `
SELECT s.user_id, s.user_name, s.expires_at, a.role
FROM sessions s LEFT JOIN access a ON a.user_id = s.user_id AND a.document_id = $2
WHERE s.token = $1 AND s.expires_at > clock_timestamp()`

// Authorize returns what the session behind token may do with a document. The
// error is ErrSession or ErrDenied when that is nothing.
func (s *Store) Authorize(ctx context.Context, documentID, token string) (Access, error) {
	return authorize(ctx, s.pool, currentAccess, documentID, token)
}

func authorize(ctx context.Context, q querier, query, documentID, token string) (Access, error) {
	access := Access{Token: token}
	var role *Role
	err := q.QueryRow(ctx, query, token, documentID).Scan(&access.UserID, &access.UserName, &access.ExpiresAt, &role)
	if errors.Is(err, pgx.ErrNoRows) {
		return Access{}, ErrSession
	}
	if err != nil {
		return Access{}, fmt.Errorf("read access: %w", err)
	}
	if role == nil {
		return Access{}, ErrDenied
	}
	access.Role = *role
	return access, nil
}

// lockEditor checks inside tx that access is still that of an editor. Its
// locks make a change of the session or the role wait for the end of tx, so
// nothing is saved after such a change was committed.
func lockEditor(ctx context.Context, tx pgx.Tx, documentID string, access Access) error {
	for _, lock := range []struct {
		query string
		args  []any
	}{
		{"SELECT 1 FROM sessions WHERE token = $1 FOR SHARE", []any{access.Token}},
		{"SELECT 1 FROM access WHERE document_id = $1 AND user_id = $2 FOR SHARE", []any{documentID, access.UserID}},
	} {
		if _, err := tx.Exec(ctx, lock.query, lock.args...); err != nil {
			return fmt.Errorf("lock access: %w", err)
		}
	}
	now, err := authorize(ctx, tx, currentAccess, documentID, access.Token)
	if err != nil {
		return err
	}
	if now.UserID != access.UserID {
		return ErrSession
	}
	if now.Role != Editor {
		return ErrDenied
	}
	return nil
}

// Load returns what is saved after a sequence number, in order: 0 asks for the
// whole document.
func (s *Store) Load(ctx context.Context, documentID string, after int64) ([]Stored, error) {
	var stored []Stored
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) (err error) {
		stored, err = load(ctx, tx, documentID, after)
		return err
	})
	return stored, err
}

func load(ctx context.Context, tx pgx.Tx, documentID string, after int64) ([]Stored, error) {
	var stored []Stored
	var snapshot Stored
	err := tx.QueryRow(ctx, "SELECT snapshot_seq, snapshot FROM documents WHERE id = $1", documentID).Scan(&snapshot.Seq, &snapshot.Body)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read snapshot: %w", err)
	}
	if snapshot.Seq > after {
		stored = append(stored, snapshot)
		after = snapshot.Seq
	}
	rows, err := tx.Query(ctx, "SELECT seq, body FROM updates WHERE document_id = $1 AND seq > $2 ORDER BY seq", documentID, after)
	if err != nil {
		return nil, fmt.Errorf("read updates: %w", err)
	}
	updates, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Stored])
	if err != nil {
		return nil, fmt.Errorf("read updates: %w", err)
	}
	return append(stored, updates...), nil
}

func open(stored []Stored) (*document.Document, error) {
	bodies := make([][]byte, len(stored))
	for i, s := range stored {
		bodies[i] = s.Body
	}
	return document.Open(bodies...)
}

// Read returns the saved document.
func (s *Store) Read(ctx context.Context, documentID string) (*document.Document, error) {
	stored, err := s.Load(ctx, documentID, 0)
	if err != nil {
		return nil, err
	}
	return open(stored)
}

// Append saves a change if access still allows it, and returns its number and
// how many updates are stored since the last snapshot.
func (s *Store) Append(ctx context.Context, documentID string, access Access, change []byte) (seq, backlog int64, err error) {
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockEditor(ctx, tx, documentID, access); err != nil {
			return err
		}
		seq, backlog, err = appendUpdate(ctx, tx, documentID, access.UserID, change)
		return err
	})
	return seq, backlog, err
}

// appendUpdate numbers the change. The row lock it takes lasts until the end
// of tx, so changes of one document commit in the order of their numbers.
func appendUpdate(ctx context.Context, tx pgx.Tx, documentID, userID string, change []byte) (seq, backlog int64, err error) {
	err = tx.QueryRow(ctx, "UPDATE documents SET last_seq = last_seq + 1 WHERE id = $1 RETURNING last_seq, last_seq - snapshot_seq", documentID).Scan(&seq, &backlog)
	if err != nil {
		return 0, 0, fmt.Errorf("number update: %w", err)
	}
	_, err = tx.Exec(ctx, "INSERT INTO updates (document_id, seq, body, user_id) VALUES ($1, $2, $3, $4)", documentID, seq, change, userID)
	if err != nil {
		return 0, 0, fmt.Errorf("save update: %w", err)
	}
	return seq, backlog, nil
}

// Compact joins the snapshot and the updates after it into a new snapshot and
// reports how many updates that removed. Revisions stay as they are.
func (s *Store) Compact(ctx context.Context, documentID string) (removed int64, err error) {
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		doc, last, err := lockDocument(ctx, tx, documentID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "UPDATE documents SET snapshot = $2, snapshot_seq = $3 WHERE id = $1", documentID, doc.State(), last); err != nil {
			return fmt.Errorf("save snapshot: %w", err)
		}
		tag, err := tx.Exec(ctx, "DELETE FROM updates WHERE document_id = $1 AND seq <= $2", documentID, last)
		if err != nil {
			return fmt.Errorf("remove updates: %w", err)
		}
		removed = tag.RowsAffected()
		return nil
	})
	return removed, err
}

func lockDocument(ctx context.Context, tx pgx.Tx, documentID string) (doc *document.Document, last int64, err error) {
	err = tx.QueryRow(ctx, "SELECT last_seq FROM documents WHERE id = $1 FOR UPDATE", documentID).Scan(&last)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, 0, ErrNotFound
	}
	if err != nil {
		return nil, 0, fmt.Errorf("lock document: %w", err)
	}
	stored, err := load(ctx, tx, documentID, 0)
	if err != nil {
		return nil, 0, err
	}
	doc, err = open(stored)
	return doc, last, err
}

// SaveRevision retains the document as it is now.
func (s *Store) SaveRevision(ctx context.Context, documentID string, access Access, name string) (Revision, error) {
	var revision Revision
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockEditor(ctx, tx, documentID, access); err != nil {
			return err
		}
		doc, _, err := lockDocument(ctx, tx, documentID)
		if err != nil {
			return err
		}
		revision, err = saveRevision(ctx, tx, documentID, access.UserID, name, doc.Content())
		return err
	})
	return revision, err
}

func saveRevision(ctx context.Context, tx pgx.Tx, documentID, userID, name string, content document.Node) (Revision, error) {
	revision := Revision{Name: name, UserID: userID, Content: content}
	body, err := json.Marshal(content)
	if err != nil {
		return Revision{}, fmt.Errorf("encode revision: %w", err)
	}
	err = tx.QueryRow(ctx, "INSERT INTO revisions (document_id, name, content, user_id) VALUES ($1, $2, $3, $4) RETURNING id, created_at",
		documentID, name, body, userID).Scan(&revision.ID, &revision.CreatedAt)
	if err != nil {
		return Revision{}, fmt.Errorf("save revision: %w", err)
	}
	return revision, nil
}

// Revision returns a retained version of the document.
func (s *Store) Revision(ctx context.Context, documentID string, id int64) (Revision, error) {
	return readRevision(ctx, s.pool, documentID, id)
}

func readRevision(ctx context.Context, q querier, documentID string, id int64) (Revision, error) {
	revision := Revision{ID: id}
	var body []byte
	err := q.QueryRow(ctx, "SELECT name, user_id, created_at, content FROM revisions WHERE document_id = $1 AND id = $2", documentID, id).
		Scan(&revision.Name, &revision.UserID, &revision.CreatedAt, &body)
	if errors.Is(err, pgx.ErrNoRows) {
		return Revision{}, ErrNotFound
	}
	if err != nil {
		return Revision{}, fmt.Errorf("read revision: %w", err)
	}
	if err := json.Unmarshal(body, &revision.Content); err != nil {
		return Revision{}, fmt.Errorf("decode revision: %w", err)
	}
	return revision, nil
}

// Restore makes the content of a revision current. It is saved as an ordinary
// change after the existing ones, and retained as a revision like the content
// it replaces, so every state stays readable.
func (s *Store) Restore(ctx context.Context, documentID string, access Access, id int64) (Revision, error) {
	var restored Revision
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockEditor(ctx, tx, documentID, access); err != nil {
			return err
		}
		old, err := readRevision(ctx, tx, documentID, id)
		if err != nil {
			return err
		}
		doc, _, err := lockDocument(ctx, tx, documentID)
		if err != nil {
			return err
		}
		if _, err := saveRevision(ctx, tx, documentID, access.UserID, "Before restoring "+old.Name, doc.Content()); err != nil {
			return err
		}
		change, err := doc.Replace(old.Content)
		if err != nil {
			return err
		}
		if _, _, err := appendUpdate(ctx, tx, documentID, access.UserID, change); err != nil {
			return err
		}
		restored, err = saveRevision(ctx, tx, documentID, access.UserID, "Restored "+old.Name, doc.Content())
		return err
	})
	return restored, err
}

// Copy creates a document with the content of another one and no other tie to
// it, as a page made from a template needs. The user becomes its editor.
func (s *Store) Copy(ctx context.Context, documentID string, access Access, copyID string) error {
	source, err := s.Read(ctx, documentID)
	if err != nil {
		return err
	}
	fresh, err := document.Open()
	if err != nil {
		return err
	}
	change, err := fresh.Replace(source.Content())
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "INSERT INTO documents (id) VALUES ($1)", copyID); err != nil {
			return fmt.Errorf("create document: %w", err)
		}
		if _, err := tx.Exec(ctx, "INSERT INTO access (document_id, user_id, role) VALUES ($1, $2, 'editor')", copyID, access.UserID); err != nil {
			return fmt.Errorf("grant access: %w", err)
		}
		_, _, err := appendUpdate(ctx, tx, copyID, access.UserID, change)
		return err
	})
}
