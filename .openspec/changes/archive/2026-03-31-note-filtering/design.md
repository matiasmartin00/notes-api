# Design: Note Filtering

## Technical Approach

Add query-param filtering to `GET /notes` by introducing a `ListFilter` struct, changing the `NoteStore.List` signature to accept it, and building dynamic SQL WHERE clauses with parameterized queries in `SQLiteStore`. Handler parses `completed` and `search` from `r.URL.Query()`, validates, and passes the filter down. No new endpoints, dependencies, or schema changes.

## Architecture Decisions

| Decision | Choice | Alternatives | Rationale |
|----------|--------|-------------|-----------|
| Text matching | `LIKE '%term%'` | FTS5 virtual table | Single-table, small dataset; LIKE avoids schema migration and FTS complexity; upgrade path to FTS5 exists if needed |
| Filter struct design | `Completed *bool`, `Search string` | Separate method signatures, map[string]any | Pointer distinguishes "not provided" from "false"; typed struct is compile-time safe; zero-value `ListFilter{}` means "no filters" preserving backward compat |
| SQL construction | Dynamic WHERE with `[]any` args slice | Query builder lib (squirrel), raw string concat | No new deps; args slice pattern is idiomatic Go + prevents SQL injection; matches existing codebase style |
| Validation location | Handler layer only | Store-level validation | Store receives already-validated `ListFilter`; handler is the HTTP boundary responsible for 400s; store only returns 500-class errors |

## Data Flow

```
Client --GET /notes?completed=true&search=milk-->

  Handler: parse query params → validate → build ListFilter
     |
     v
  store.List(ctx, ListFilter{Completed: boolPtr(true), Search: "milk"})
     |
     v
  SQLiteStore: base query + dynamic WHERE (completed=? AND (title LIKE ? OR content LIKE ?))
     |
     v
  SQLite DB → []Note → JSON 200
```

**Error paths**: Invalid `completed` value → 400 at handler; store error → 500.

## File Changes

| File | Action | Description |
|------|--------|-------------|
| `internal/note/model.go` | Modify | Add `ListFilter` struct |
| `internal/note/store.go` | Modify | Change `NoteStore.List` signature to `List(ctx, filter ListFilter)`; rewrite `SQLiteStore.List` with dynamic WHERE |
| `internal/note/handler.go` | Modify | Parse `completed`/`search` query params in `ListNotes`; validate; pass `ListFilter` to store |
| `internal/note/handler_test.go` | Modify | Update `mockStore.List` signature; add tests for filter params and 400 validation |
| `internal/note/store_test.go` | Modify | Update `List` calls to pass `ListFilter{}`; add filtered query tests |

## Interfaces / Contracts

```go
// model.go — new struct
type ListFilter struct {
    Completed *bool  // nil = no filter; non-nil = filter by value
    Search    string // empty = no filter; non-empty = LIKE match on title OR content
}
```

```go
// store.go — updated interface
type NoteStore interface {
    Create(ctx context.Context, n Note) (Note, error)
    List(ctx context.Context, filter ListFilter) ([]Note, error) // CHANGED
    Complete(ctx context.Context, id string) (Note, error)
}
```

**Dynamic SQL construction** (in `SQLiteStore.List`):

```go
query := "SELECT id, title, content, completed, created_at FROM notes"
var conditions []string
var args []any

if f.Completed != nil {
    conditions = append(conditions, "completed = ?")
    args = append(args, *f.Completed)
}
if f.Search != "" {
    conditions = append(conditions, "(title LIKE ? OR content LIKE ?)")
    term := "%" + f.Search + "%"
    args = append(args, term, term)
}
if len(conditions) > 0 {
    query += " WHERE " + strings.Join(conditions, " AND ")
}
query += " ORDER BY created_at DESC"
```

**Handler validation logic** (in `ListNotes`):

```go
var filter ListFilter
if v := r.URL.Query().Get("completed"); v != "" {
    switch v {
    case "true":
        b := true; filter.Completed = &b
    case "false":
        b := false; filter.Completed = &b
    default:
        writeError(w, http.StatusBadRequest, "invalid completed filter")
        return
    }
}
filter.Search = r.URL.Query().Get("search")
```

**Key detail**: `r.URL.Query().Get("completed")` returns `""` when the key is absent AND when the key is present with empty value (`?completed=`). We use `r.URL.Query().Has("completed")` first to distinguish:
- Key absent → no filter (skip validation)
- Key present but empty/invalid → 400

Updated handler check:

```go
if r.URL.Query().Has("completed") {
    v := r.URL.Query().Get("completed")
    switch v {
    case "true":
        b := true; filter.Completed = &b
    case "false":
        b := false; filter.Completed = &b
    default:
        writeError(w, http.StatusBadRequest, "invalid completed filter")
        return
    }
}
```

## Testing Strategy

| Layer | What to Test | Approach |
|-------|-------------|----------|
| Store | `List(filter)` — no filter returns all; `Completed=true` returns only completed; `Completed=false` returns only incomplete; `Search` matches title; `Search` matches content; combined filters; no matches → empty slice | `SQLiteStore` with `:memory:` DB; seed mix of completed/incomplete notes with known text |
| Handler | `?completed=true` → filtered result; `?completed=false` → filtered; `?completed=` → 400; `?completed=maybe` → 400; `?search=term` → filtered; no params → all notes; combined params; mock store error → 500 | `httptest` + chi router; integration tests with real store AND mock store for error paths |
| Mock update | `mockStore.List` signature updated to accept `ListFilter` | Ensures compilation; error-path tests still work |

## Migration / Rollout

No migration required. No schema changes — only query-side modifications. The `NoteStore` interface change is backward-incompatible within Go code but confined to `internal/note/`; all call sites (handler, main, tests) are updated atomically.

## Open Questions

None — scope is fully defined by proposal.
