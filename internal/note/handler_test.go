package note

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestRouter(t *testing.T) (*chi.Mux, *SQLiteStore) {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	require.NoError(t, Migrate(db))

	store := NewSQLiteStore(db)
	r := chi.NewRouter()
	r.Post("/notes", CreateNote(store))
	r.Get("/notes", ListNotes(store))
	r.Patch("/notes/{id}/complete", CompleteNote(store))

	return r, store
}

func TestHandlerCreateWithTitleAndContent(t *testing.T) {
	r, _ := setupTestRouter(t)

	body := `{"title":"Buy milk","content":"Go to store"}`
	req := httptest.NewRequest(http.MethodPost, "/notes", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var note Note
	require.NoError(t, json.NewDecoder(w.Body).Decode(&note))
	assert.NotEmpty(t, note.ID)
	assert.Equal(t, "Buy milk", note.Title)
	assert.Equal(t, "Go to store", note.Content)
	assert.False(t, note.Completed)
	assert.False(t, note.CreatedAt.IsZero())
}

func TestHandlerCreateTitleOnly(t *testing.T) {
	r, _ := setupTestRouter(t)

	body := `{"title":"Buy milk"}`
	req := httptest.NewRequest(http.MethodPost, "/notes", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var note Note
	require.NoError(t, json.NewDecoder(w.Body).Decode(&note))
	assert.Equal(t, "", note.Content)
}

func TestHandlerCreateMissingTitle(t *testing.T) {
	r, _ := setupTestRouter(t)

	body := `{"content":"no title"}`
	req := httptest.NewRequest(http.MethodPost, "/notes", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var errResp map[string]string
	require.NoError(t, json.NewDecoder(w.Body).Decode(&errResp))
	assert.Contains(t, errResp["error"], "title")
}

func TestHandlerCreateEmptyTitle(t *testing.T) {
	r, _ := setupTestRouter(t)

	body := `{"title":""}`
	req := httptest.NewRequest(http.MethodPost, "/notes", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandlerListNotes(t *testing.T) {
	r, store := setupTestRouter(t)
	ctx := httptest.NewRequest(http.MethodGet, "/", nil).Context()

	_, err := store.Create(ctx, Note{Title: "First"})
	require.NoError(t, err)
	_, err = store.Create(ctx, Note{Title: "Second"})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/notes", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var notes []Note
	require.NoError(t, json.NewDecoder(w.Body).Decode(&notes))
	assert.Len(t, notes, 2)
}

func TestHandlerListNotesEmpty(t *testing.T) {
	r, _ := setupTestRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/notes", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// Verify response is an empty JSON array []
	assert.JSONEq(t, `[]`, w.Body.String())
}

func TestHandlerCompleteNote(t *testing.T) {
	r, store := setupTestRouter(t)
	ctx := httptest.NewRequest(http.MethodGet, "/", nil).Context()

	created, err := store.Create(ctx, Note{Title: "Task"})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPatch, "/notes/"+created.ID+"/complete", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var note Note
	require.NoError(t, json.NewDecoder(w.Body).Decode(&note))
	assert.True(t, note.Completed)
	assert.Equal(t, created.ID, note.ID)
}

func TestHandlerCompleteIdempotent(t *testing.T) {
	r, store := setupTestRouter(t)
	ctx := httptest.NewRequest(http.MethodGet, "/", nil).Context()

	created, err := store.Create(ctx, Note{Title: "Task"})
	require.NoError(t, err)

	// Complete once
	req := httptest.NewRequest(http.MethodPatch, "/notes/"+created.ID+"/complete", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	// Complete again — idempotent
	req = httptest.NewRequest(http.MethodPatch, "/notes/"+created.ID+"/complete", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	var note Note
	require.NoError(t, json.NewDecoder(w.Body).Decode(&note))
	assert.True(t, note.Completed)
}

func TestHandlerCompleteUnknownID(t *testing.T) {
	r, _ := setupTestRouter(t)

	req := httptest.NewRequest(http.MethodPatch, "/notes/00000000-0000-0000-0000-000000000000/complete", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var errResp map[string]string
	require.NoError(t, json.NewDecoder(w.Body).Decode(&errResp))
	assert.Equal(t, "note not found", errResp["error"])
}

// --- Whitespace-only title validation ---

func TestHandlerCreateWhitespaceOnlyTitle(t *testing.T) {
	r, _ := setupTestRouter(t)

	body := `{"title":"   "}`
	req := httptest.NewRequest(http.MethodPost, "/notes", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var errResp map[string]string
	require.NoError(t, json.NewDecoder(w.Body).Decode(&errResp))
	assert.Contains(t, errResp["error"], "title")
}

// --- Invalid UUID on complete endpoint ---

func TestHandlerCompleteInvalidUUID(t *testing.T) {
	r, _ := setupTestRouter(t)

	req := httptest.NewRequest(http.MethodPatch, "/notes/not-a-uuid/complete", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var errResp map[string]string
	require.NoError(t, json.NewDecoder(w.Body).Decode(&errResp))
	assert.Equal(t, "invalid note id", errResp["error"])
}

// --- Mock store for error-path coverage ---

// mockStore implements NoteStore with configurable errors.
type mockStore struct {
	createErr   error
	listErr     error
	completeErr error
}

func (m *mockStore) Create(_ context.Context, _ Note) (Note, error) {
	if m.createErr != nil {
		return Note{}, m.createErr
	}
	return Note{ID: "mock-id", Title: "mock"}, nil
}

func (m *mockStore) List(_ context.Context, _ ListFilter) ([]Note, error) {
	if m.listErr != nil {
		return nil, m.listErr
	}
	return []Note{}, nil
}

func (m *mockStore) Complete(_ context.Context, _ string) (Note, error) {
	if m.completeErr != nil {
		return Note{}, m.completeErr
	}
	return Note{ID: "mock-id", Completed: true}, nil
}

func setupMockRouter(store NoteStore) *chi.Mux {
	r := chi.NewRouter()
	r.Post("/notes", CreateNote(store))
	r.Get("/notes", ListNotes(store))
	r.Patch("/notes/{id}/complete", CompleteNote(store))
	return r
}

func TestHandlerCreateStoreError(t *testing.T) {
	store := &mockStore{createErr: errors.New("db connection lost")}
	r := setupMockRouter(store)

	body := `{"title":"Valid title"}`
	req := httptest.NewRequest(http.MethodPost, "/notes", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var errResp map[string]string
	require.NoError(t, json.NewDecoder(w.Body).Decode(&errResp))
	assert.Equal(t, "failed to create note", errResp["error"])
}

func TestHandlerListStoreError(t *testing.T) {
	store := &mockStore{listErr: errors.New("db connection lost")}
	r := setupMockRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/notes", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var errResp map[string]string
	require.NoError(t, json.NewDecoder(w.Body).Decode(&errResp))
	assert.Equal(t, "failed to list notes", errResp["error"])
}

func TestHandlerCompleteStoreError(t *testing.T) {
	store := &mockStore{completeErr: errors.New("db connection lost")}
	r := setupMockRouter(store)

	// Use a valid UUID so it passes UUID validation
	req := httptest.NewRequest(http.MethodPatch, "/notes/00000000-0000-0000-0000-000000000000/complete", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var errResp map[string]string
	require.NoError(t, json.NewDecoder(w.Body).Decode(&errResp))
	assert.Equal(t, "failed to complete note", errResp["error"])
}

// --- Filter tests (integration with real store) ---

func TestHandlerListFilterCompleted(t *testing.T) {
	r, store := setupTestRouter(t)
	ctx := context.Background()

	a, err := store.Create(ctx, Note{Title: "A"})
	require.NoError(t, err)
	_, err = store.Complete(ctx, a.ID)
	require.NoError(t, err)

	_, err = store.Create(ctx, Note{Title: "B"})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/notes?completed=true", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var notes []Note
	require.NoError(t, json.NewDecoder(w.Body).Decode(&notes))
	assert.Len(t, notes, 1)
	assert.Equal(t, "A", notes[0].Title)
	assert.True(t, notes[0].Completed)
}

func TestHandlerListFilterCompletedFalse(t *testing.T) {
	r, store := setupTestRouter(t)
	ctx := context.Background()

	a, err := store.Create(ctx, Note{Title: "A"})
	require.NoError(t, err)
	_, err = store.Complete(ctx, a.ID)
	require.NoError(t, err)

	_, err = store.Create(ctx, Note{Title: "B"})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/notes?completed=false", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var notes []Note
	require.NoError(t, json.NewDecoder(w.Body).Decode(&notes))
	assert.Len(t, notes, 1)
	assert.Equal(t, "B", notes[0].Title)
	assert.False(t, notes[0].Completed)
}

func TestHandlerListCompletedEmpty400(t *testing.T) {
	r, _ := setupTestRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/notes?completed=", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var errResp map[string]string
	require.NoError(t, json.NewDecoder(w.Body).Decode(&errResp))
	assert.Equal(t, "invalid completed filter", errResp["error"])
}

func TestHandlerListCompletedInvalid400(t *testing.T) {
	r, _ := setupTestRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/notes?completed=maybe", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var errResp map[string]string
	require.NoError(t, json.NewDecoder(w.Body).Decode(&errResp))
	assert.Equal(t, "invalid completed filter", errResp["error"])
}

func TestHandlerListSearch(t *testing.T) {
	r, store := setupTestRouter(t)
	ctx := context.Background()

	_, err := store.Create(ctx, Note{Title: "Buy groceries", Content: "milk, eggs"})
	require.NoError(t, err)
	_, err = store.Create(ctx, Note{Title: "Read book", Content: "chapter 5"})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/notes?search=grocer", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var notes []Note
	require.NoError(t, json.NewDecoder(w.Body).Decode(&notes))
	assert.Len(t, notes, 1)
	assert.Equal(t, "Buy groceries", notes[0].Title)
}

func TestHandlerListSearchEmpty(t *testing.T) {
	r, store := setupTestRouter(t)
	ctx := context.Background()

	_, err := store.Create(ctx, Note{Title: "First"})
	require.NoError(t, err)
	_, err = store.Create(ctx, Note{Title: "Second"})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/notes?search=", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var notes []Note
	require.NoError(t, json.NewDecoder(w.Body).Decode(&notes))
	assert.Len(t, notes, 2)
}

func TestHandlerListCombined(t *testing.T) {
	r, store := setupTestRouter(t)
	ctx := context.Background()

	a, err := store.Create(ctx, Note{Title: "Buy milk", Content: "store"})
	require.NoError(t, err)
	_, err = store.Complete(ctx, a.ID)
	require.NoError(t, err)

	_, err = store.Create(ctx, Note{Title: "Buy eggs", Content: "store"})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/notes?completed=true&search=store", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var notes []Note
	require.NoError(t, json.NewDecoder(w.Body).Decode(&notes))
	assert.Len(t, notes, 1)
	assert.Equal(t, "Buy milk", notes[0].Title)
	assert.True(t, notes[0].Completed)
}
