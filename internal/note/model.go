package note

import (
	"errors"
	"strings"
	"time"
)

// Note represents a task note in the system.
type Note struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"createdAt"`
}

// ListFilter holds optional filters for listing notes.
type ListFilter struct {
	Completed *bool  // nil = no filter; non-nil = filter by value
	Search    string // empty = no filter; non-empty = LIKE match on title OR content
}

// Validate checks that the note has a non-empty title (whitespace-only is rejected).
func (n Note) Validate() error {
	if strings.TrimSpace(n.Title) == "" {
		return errors.New("title is required")
	}
	return nil
}
