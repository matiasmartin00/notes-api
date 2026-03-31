package main

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	_ "modernc.org/sqlite"

	"sdd-test/internal/note"
)

func main() {
	db, err := sql.Open("sqlite", "notes.db")
	if err != nil {
		log.Fatal("failed to open database:", err)
	}
	defer db.Close()

	if err := note.Migrate(db); err != nil {
		log.Fatal("failed to migrate database:", err)
	}

	store := note.NewSQLiteStore(db)

	r := chi.NewRouter()
	r.Post("/notes", note.CreateNote(store))
	r.Get("/notes", note.ListNotes(store))
	r.Patch("/notes/{id}/complete", note.CompleteNote(store))

	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal("server error:", err)
	}
}
