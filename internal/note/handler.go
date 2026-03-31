package note

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// writeJSON writes v as JSON with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(data)
}

// writeError writes an error response as {"error": "message"}.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// CreateNote returns a handler that creates a new note.
func CreateNote(store NoteStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Title   string `json:"title"`
			Content string `json:"content"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON")
			return
		}

		n := Note{Title: input.Title, Content: input.Content}
		if err := n.Validate(); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		created, err := store.Create(r.Context(), n)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to create note")
			return
		}

		writeJSON(w, http.StatusCreated, created)
	}
}

// ListNotes returns a handler that lists notes with optional filtering.
// Query params: completed (true|false), search (substring match).
func ListNotes(store NoteStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var filter ListFilter

		if r.URL.Query().Has("completed") {
			v := r.URL.Query().Get("completed")
			switch v {
			case "true":
				b := true
				filter.Completed = &b
			case "false":
				b := false
				filter.Completed = &b
			default:
				writeError(w, http.StatusBadRequest, "invalid completed filter")
				return
			}
		}

		filter.Search = r.URL.Query().Get("search")

		notes, err := store.List(r.Context(), filter)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to list notes")
			return
		}

		writeJSON(w, http.StatusOK, notes)
	}
}

// CompleteNote returns a handler that marks a note as completed.
func CompleteNote(store NoteStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")

		if _, err := uuid.Parse(id); err != nil {
			writeError(w, http.StatusBadRequest, "invalid note id")
			return
		}

		completed, err := store.Complete(r.Context(), id)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				writeError(w, http.StatusNotFound, "note not found")
				return
			}
			writeError(w, http.StatusInternalServerError, "failed to complete note")
			return
		}

		writeJSON(w, http.StatusOK, completed)
	}
}
