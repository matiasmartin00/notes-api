package note

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

// ErrNotFound is returned when a note cannot be found.
var ErrNotFound = errors.New("note not found")

// NoteStore defines the persistence operations for notes.
type NoteStore interface {
	Create(ctx context.Context, n Note) (Note, error)
	List(ctx context.Context, filter ListFilter) ([]Note, error)
	Complete(ctx context.Context, id string) (Note, error)
}

// SQLiteStore implements NoteStore backed by SQLite.
type SQLiteStore struct {
	db *sql.DB
}

// NewSQLiteStore returns a new SQLiteStore wrapping the given database connection.
func NewSQLiteStore(db *sql.DB) *SQLiteStore {
	return &SQLiteStore{db: db}
}

// Migrate creates the notes table and configures connection pragmas.
func Migrate(db *sql.DB) error {
	pragmas := []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA foreign_keys=ON",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			return err
		}
	}

	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS notes (
			id         TEXT PRIMARY KEY,
			title      TEXT NOT NULL,
			content    TEXT DEFAULT '',
			completed  BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	return err
}

// Create inserts a new note with a generated UUID and returns the persisted note.
func (s *SQLiteStore) Create(ctx context.Context, n Note) (Note, error) {
	n.ID = uuid.New().String()
	n.Completed = false

	_, err := s.db.ExecContext(ctx,
		"INSERT INTO notes (id, title, content, completed) VALUES (?, ?, ?, ?)",
		n.ID, n.Title, n.Content, n.Completed,
	)
	if err != nil {
		return Note{}, err
	}

	// Read back to get the server-generated created_at.
	var createdAt string
	err = s.db.QueryRowContext(ctx,
		"SELECT created_at FROM notes WHERE id = ?", n.ID,
	).Scan(&createdAt)
	if err != nil {
		return Note{}, err
	}

	n.CreatedAt, err = time.Parse("2006-01-02 15:04:05", createdAt)
	if err != nil {
		// Try RFC3339 as fallback
		n.CreatedAt, err = time.Parse(time.RFC3339, createdAt)
		if err != nil {
			return Note{}, err
		}
	}

	return n, nil
}

// List returns notes matching the given filter, ordered by created_at descending.
// A zero-value ListFilter returns all notes. Returns empty slice if none match.
func (s *SQLiteStore) List(ctx context.Context, filter ListFilter) ([]Note, error) {
	query := "SELECT id, title, content, completed, created_at FROM notes"
	var conditions []string
	var args []any

	if filter.Completed != nil {
		conditions = append(conditions, "completed = ?")
		args = append(args, *filter.Completed)
	}
	if filter.Search != "" {
		// Escape LIKE wildcards in user input to prevent unintended matches.
		escaped := strings.NewReplacer("%", "\\%", "_", "\\_").Replace(filter.Search)
		conditions = append(conditions, "(title LIKE ? ESCAPE '\\' OR content LIKE ? ESCAPE '\\')")
		term := "%" + escaped + "%"
		args = append(args, term, term)
	}
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY created_at DESC"

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	notes := make([]Note, 0) // empty slice, never nil
	for rows.Next() {
		var n Note
		var createdAt string
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.Completed, &createdAt); err != nil {
			return nil, err
		}
		n.CreatedAt, err = time.Parse("2006-01-02 15:04:05", createdAt)
		if err != nil {
			n.CreatedAt, err = time.Parse(time.RFC3339, createdAt)
			if err != nil {
				return nil, err
			}
		}
		notes = append(notes, n)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return notes, nil
}

// Complete sets a note's completed field to true and returns the updated note.
// Returns ErrNotFound if no note with the given ID exists.
func (s *SQLiteStore) Complete(ctx context.Context, id string) (Note, error) {
	res, err := s.db.ExecContext(ctx,
		"UPDATE notes SET completed = TRUE WHERE id = ?", id,
	)
	if err != nil {
		return Note{}, err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return Note{}, err
	}
	if affected == 0 {
		return Note{}, ErrNotFound
	}

	var n Note
	var createdAt string
	err = s.db.QueryRowContext(ctx,
		"SELECT id, title, content, completed, created_at FROM notes WHERE id = ?", id,
	).Scan(&n.ID, &n.Title, &n.Content, &n.Completed, &createdAt)
	if err != nil {
		return Note{}, err
	}

	n.CreatedAt, err = time.Parse("2006-01-02 15:04:05", createdAt)
	if err != nil {
		n.CreatedAt, err = time.Parse(time.RFC3339, createdAt)
		if err != nil {
			return Note{}, err
		}
	}

	return n, nil
}
