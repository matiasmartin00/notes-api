package note

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestStore(t *testing.T) *SQLiteStore {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	require.NoError(t, Migrate(db))
	return NewSQLiteStore(db)
}

func TestStoreCreate(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	created, err := store.Create(ctx, Note{Title: "Buy milk", Content: "Go to store"})
	require.NoError(t, err)

	assert.NotEmpty(t, created.ID, "ID should be generated")
	assert.Equal(t, "Buy milk", created.Title)
	assert.Equal(t, "Go to store", created.Content)
	assert.False(t, created.Completed)
	assert.False(t, created.CreatedAt.IsZero(), "CreatedAt should be set")
}

func TestStoreCreateTitleOnly(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	created, err := store.Create(ctx, Note{Title: "Buy milk"})
	require.NoError(t, err)

	assert.Equal(t, "", created.Content, "Content should default to empty string")
}

func TestStoreList(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	_, err := store.Create(ctx, Note{Title: "First"})
	require.NoError(t, err)
	_, err = store.Create(ctx, Note{Title: "Second"})
	require.NoError(t, err)

	notes, err := store.List(ctx, ListFilter{})
	require.NoError(t, err)

	assert.Len(t, notes, 2)
}

func TestStoreListEmpty(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	notes, err := store.List(ctx, ListFilter{})
	require.NoError(t, err)

	assert.NotNil(t, notes, "List should return empty slice, not nil")
	assert.Empty(t, notes)
	assert.Equal(t, []Note{}, notes)
}

func TestStoreComplete(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	created, err := store.Create(ctx, Note{Title: "Task"})
	require.NoError(t, err)
	assert.False(t, created.Completed)

	completed, err := store.Complete(ctx, created.ID)
	require.NoError(t, err)

	assert.True(t, completed.Completed)
	assert.Equal(t, created.ID, completed.ID)
	assert.Equal(t, "Task", completed.Title)
}

func TestStoreCompleteUnknownID(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	_, err := store.Complete(ctx, "00000000-0000-0000-0000-000000000000")
	assert.True(t, errors.Is(err, ErrNotFound), "should return ErrNotFound for unknown ID")
}

func TestStoreCompleteIdempotent(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	created, err := store.Create(ctx, Note{Title: "Task"})
	require.NoError(t, err)

	// Complete once
	first, err := store.Complete(ctx, created.ID)
	require.NoError(t, err)
	assert.True(t, first.Completed)

	// Complete again — should succeed and remain true
	second, err := store.Complete(ctx, created.ID)
	require.NoError(t, err)
	assert.True(t, second.Completed)
}

// --- Filtering tests ---

func boolPtr(b bool) *bool { return &b }

func TestStoreListFilterCompletedTrue(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	a, err := store.Create(ctx, Note{Title: "A"})
	require.NoError(t, err)
	_, err = store.Complete(ctx, a.ID)
	require.NoError(t, err)

	_, err = store.Create(ctx, Note{Title: "B"})
	require.NoError(t, err)

	notes, err := store.List(ctx, ListFilter{Completed: boolPtr(true)})
	require.NoError(t, err)

	assert.Len(t, notes, 1)
	assert.Equal(t, "A", notes[0].Title)
	assert.True(t, notes[0].Completed)
}

func TestStoreListFilterCompletedFalse(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	a, err := store.Create(ctx, Note{Title: "A"})
	require.NoError(t, err)
	_, err = store.Complete(ctx, a.ID)
	require.NoError(t, err)

	_, err = store.Create(ctx, Note{Title: "B"})
	require.NoError(t, err)

	notes, err := store.List(ctx, ListFilter{Completed: boolPtr(false)})
	require.NoError(t, err)

	assert.Len(t, notes, 1)
	assert.Equal(t, "B", notes[0].Title)
	assert.False(t, notes[0].Completed)
}

func TestStoreListSearchTitle(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	_, err := store.Create(ctx, Note{Title: "Buy groceries", Content: "milk, eggs"})
	require.NoError(t, err)
	_, err = store.Create(ctx, Note{Title: "Read book", Content: "chapter 5"})
	require.NoError(t, err)

	notes, err := store.List(ctx, ListFilter{Search: "grocer"})
	require.NoError(t, err)

	assert.Len(t, notes, 1)
	assert.Equal(t, "Buy groceries", notes[0].Title)
}

func TestStoreListSearchContent(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	_, err := store.Create(ctx, Note{Title: "Shopping", Content: "buy milk and eggs"})
	require.NoError(t, err)
	_, err = store.Create(ctx, Note{Title: "Exercise", Content: "run 5k"})
	require.NoError(t, err)

	notes, err := store.List(ctx, ListFilter{Search: "milk"})
	require.NoError(t, err)

	assert.Len(t, notes, 1)
	assert.Equal(t, "Shopping", notes[0].Title)
}

func TestStoreListCombinedFilters(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	a, err := store.Create(ctx, Note{Title: "Buy milk", Content: "store"})
	require.NoError(t, err)
	_, err = store.Complete(ctx, a.ID)
	require.NoError(t, err)

	_, err = store.Create(ctx, Note{Title: "Buy eggs", Content: "store"})
	require.NoError(t, err)

	notes, err := store.List(ctx, ListFilter{Completed: boolPtr(true), Search: "store"})
	require.NoError(t, err)

	assert.Len(t, notes, 1)
	assert.Equal(t, "Buy milk", notes[0].Title)
	assert.True(t, notes[0].Completed)
}

func TestStoreListCombinedNoResults(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	a, err := store.Create(ctx, Note{Title: "Buy milk", Content: "store"})
	require.NoError(t, err)
	_, err = store.Complete(ctx, a.ID)
	require.NoError(t, err)

	notes, err := store.List(ctx, ListFilter{Completed: boolPtr(false), Search: "milk"})
	require.NoError(t, err)

	assert.NotNil(t, notes)
	assert.Empty(t, notes)
}
