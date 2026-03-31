# Design: Task Notes API

## Technical Approach

Flat-package Go REST API: `internal/note/` holds model, store interface, SQLite implementation, and HTTP handlers. `cmd/api/main.go` wires dependencies and starts the server. Chi router for stdlib-compatible routing. modernc.org/sqlite for zero-CGo persistence. UUID v4 for note IDs generated server-side.

## Architecture Decisions

| Decision | Choice | Alternatives | Rationale |
|----------|--------|-------------|-----------|
| Router | go-chi/chi v5 | gin, stdlib mux | Stdlib-compatible `http.Handler`; no framework lock-in; lightweight middleware stack |
| SQLite driver | modernc.org/sqlite | mattn/go-sqlite3 | Pure Go — no CGo dependency; simpler cross-compilation; acceptable perf for single-user |
| Package layout | Flat `internal/note/` | DDD layers, hexagonal | 3 endpoints, 1 entity — nested packages add complexity for zero benefit |
| ID generation | google/uuid v4 | auto-increment, ULID | Universally unique; no DB-sequence coupling; standard in REST APIs |
| Test strategy | In-memory SQLite (`:memory:`) | Mocks, testcontainers | Real SQL execution; fast; no external deps; catches real query bugs |

## Data Flow

```
Client --HTTP--> chi Router --> Handler func --> NoteStore interface --> SQLiteStore --> SQLite DB
                                     |                                        |
                                     +---- JSON encode/decode ----------------+
```

**POST /notes**: Handler decodes JSON body -> validates title present -> calls `store.Create(Note)` -> returns 201 + JSON note.
**GET /notes**: Handler calls `store.List()` -> returns 200 + JSON array.
**PATCH /notes/{id}/complete**: Handler extracts `{id}` from URL -> calls `store.Complete(id)` -> returns 200 + updated note or 404.

## File Changes

| File | Action | Description |
|------|--------|-------------|
| `go.mod` | Create | Module `sdd-test`, Go 1.22+, 4 dependencies |
| `cmd/api/main.go` | Create | Open DB, call Migrate(), create store, mount routes, start server :8080 |
| `internal/note/model.go` | Create | `Note` struct (json tags, camelCase), `Validate() error` method |
| `internal/note/store.go` | Create | `NoteStore` interface + `SQLiteStore` struct + `Migrate()` function |
| `internal/note/handler.go` | Create | `CreateNote`, `ListNotes`, `CompleteNote` handler funcs |
| `internal/note/store_test.go` | Create | Store tests with `:memory:` SQLite |
| `internal/note/handler_test.go` | Create | Handler tests with httptest + real in-memory store |
| `Makefile` | Create | `build`, `test`, `run` targets |

## Interfaces / Contracts

```go
// model.go
type Note struct {
    ID        string    `json:"id"`
    Title     string    `json:"title"`
    Content   string    `json:"content"`
    Completed bool      `json:"completed"`
    CreatedAt time.Time `json:"createdAt"`
}

func (n Note) Validate() error // returns error if Title is empty

// store.go
type NoteStore interface {
    Create(ctx context.Context, n Note) (Note, error)
    List(ctx context.Context) ([]Note, error)
    Complete(ctx context.Context, id string) (Note, error) // returns ErrNotFound if missing
}

var ErrNotFound = errors.New("note not found")
```

**Database schema** (executed by `Migrate(db *sql.DB) error`):

```sql
CREATE TABLE IF NOT EXISTS notes (
    id         TEXT PRIMARY KEY,
    title      TEXT NOT NULL,
    content    TEXT DEFAULT '',
    completed  BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

Connection setup: `PRAGMA journal_mode=WAL; PRAGMA foreign_keys=ON;`

**API contracts**:

| Endpoint | Request Body | Success | Error |
|----------|-------------|---------|-------|
| `POST /notes` | `{"title":"str","content":"str?"}` | 201 `Note` | 400 `{"error":"title is required"}` |
| `GET /notes` | — | 200 `[Note]` | — |
| `PATCH /notes/{id}/complete` | — | 200 `Note` | 404 `{"error":"note not found"}` |

**Handler signatures** (take store as closure parameter):

```go
func CreateNote(store NoteStore) http.HandlerFunc
func ListNotes(store NoteStore) http.HandlerFunc
func CompleteNote(store NoteStore) http.HandlerFunc
```

**Wiring in main.go**:

```go
r := chi.NewRouter()
r.Post("/notes", note.CreateNote(store))
r.Get("/notes", note.ListNotes(store))
r.Patch("/notes/{id}/complete", note.CompleteNote(store))
http.ListenAndServe(":8080", r)
```

## Testing Strategy

| Layer | What to Test | Approach |
|-------|-------------|----------|
| Store | Create persists, List returns all, Complete toggles, Complete unknown -> ErrNotFound | `SQLiteStore` with `:memory:` DB; `testify/assert` |
| Handler | 201/400 on create, 200 on list, 200/404 on complete, JSON shape, idempotent complete | `httptest.NewServer` with chi router + real in-memory store |
| Race | All of the above | `go test -race ./...` |

## Migration / Rollout

No migration required. Greenfield project — `Migrate()` runs `CREATE TABLE IF NOT EXISTS` at startup. No existing data to preserve.

## Open Questions

None — scope is fully defined by proposal.
