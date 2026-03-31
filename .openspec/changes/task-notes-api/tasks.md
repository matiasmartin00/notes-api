# Tasks: Task Notes API

## Phase 1: Project Scaffolding

- [x] 1.1 Run `go mod init sdd-test` to create `go.mod` (Go 1.22+). Create directory structure: `cmd/api/`, `internal/note/`. Verify: `go.mod` exists, dirs exist.
- [x] 1.2 Add dependencies: `go get github.com/go-chi/chi/v5`, `go get modernc.org/sqlite`, `go get github.com/google/uuid`, `go get github.com/stretchr/testify`. Verify: `go.sum` exists, `go mod tidy` succeeds.

## Phase 2: Domain Model

- [x] 2.1 Create `internal/note/model.go`: `Note` struct with json-tagged fields (`id`, `title`, `content`, `completed`, `createdAt`), `Validate() error` method returning error when Title is empty. Package `note`. Verify: `go build ./internal/note/` compiles.

## Phase 3: Store Layer + Tests

- [x] 3.1 Create `internal/note/store.go`: `NoteStore` interface (`Create`, `List`, `Complete`), `ErrNotFound` sentinel, `SQLiteStore` struct wrapping `*sql.DB`, `NewSQLiteStore(db)` constructor, `Migrate(db *sql.DB) error` running CREATE TABLE + PRAGMAs. Verify: compiles.
- [x] 3.2 Implement `SQLiteStore.Create`: insert note with uuid.New(), return full Note with createdAt from DB. Verify: compiles.
- [x] 3.3 Implement `SQLiteStore.List`: SELECT all notes ORDER BY created_at DESC, return `[]Note` (empty slice, never nil). Verify: compiles.
- [x] 3.4 Implement `SQLiteStore.Complete`: UPDATE completed=true WHERE id=?, return updated Note or `ErrNotFound` if no rows affected. Verify: compiles.
- [x] 3.5 Create `internal/note/store_test.go`: test Create persists and returns valid Note, List returns all ordered, List empty returns `[]Note{}`, Complete sets completed=true, Complete unknown ID returns ErrNotFound, Complete is idempotent. Use `:memory:` SQLite + `testify/assert`. Verify: `go test ./internal/note/ -run TestStore -v` passes.

## Phase 4: Handler Layer + Tests

- [x] 4.1 Create `internal/note/handler.go`: `CreateNote(store NoteStore) http.HandlerFunc` — decode JSON, validate, call store.Create, return 201 or 400 with `{"error":"..."}`. Set Content-Type application/json. Verify: compiles.
- [x] 4.2 Add `ListNotes(store NoteStore) http.HandlerFunc` — call store.List, return 200 with JSON array. Verify: compiles.
- [x] 4.3 Add `CompleteNote(store NoteStore) http.HandlerFunc` — extract `{id}` via `chi.URLParam`, call store.Complete, return 200 or 404. Verify: compiles.
- [x] 4.4 Create `internal/note/handler_test.go`: tests using `httptest` + chi router + real in-memory store. Cover: POST 201 with title+content, POST 201 title-only (content=""), POST 400 missing title, POST 400 empty title, GET 200 returns notes, GET 200 empty=`[]`, PATCH 200 completes note, PATCH 200 idempotent, PATCH 404 unknown ID, error body is `{"error":"..."}`. Verify: `go test ./internal/note/ -run TestHandler -v` passes.

## Phase 5: Wiring + Build

- [x] 5.1 Create `cmd/api/main.go`: open SQLite file `notes.db`, call `note.Migrate(db)`, create `SQLiteStore`, mount chi routes (POST/GET /notes, PATCH /notes/{id}/complete), `ListenAndServe(":8080", r)`. Verify: `go build ./cmd/api/` succeeds.
- [x] 5.2 Create `Makefile` with targets: `build` (go build -o bin/api ./cmd/api), `test` (go test -race ./...), `run` (go run ./cmd/api). Verify: `make build && make test` pass.
- [x] 5.3 Run full verification: `go test -race -count=1 ./...` — all tests green, no races. `go vet ./...` clean. Verify: zero failures.

## Summary

- **Total tasks**: 15
- **Completed**: 15/15
- **Status**: ALL COMPLETE
