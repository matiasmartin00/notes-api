# Proposal: Task Notes API

## Intent

Implement a personal Task Notes REST API to validate the full SDD flow (spec -> implement -> verify). Users need to create, list, and complete notes via a lightweight HTTP API backed by SQLite.

## Scope

### In Scope
- POST /notes — create a note (title required, content optional)
- GET /notes — list all notes
- PATCH /notes/{id}/complete — mark note as completed (idempotent)
- Note model: id (uuid), title, content, completed, createdAt
- SQLite persistence with WAL mode
- Handler + store tests with in-memory SQLite
- Error responses: 400 (missing title), 404 (unknown ID)

### Out of Scope
- Authentication / authorization
- UI or frontend
- Multi-user support
- Soft/hard delete
- Pagination, filtering, sorting
- OpenAPI spec generation (deferred)

## Approach

Chi router with stdlib-compatible handlers. Single `internal/note/` package containing model, store (interface + SQLite impl), and handlers. `cmd/api/main.go` wires dependencies. modernc.org/sqlite (pure Go, no CGo). UUID v4 for IDs. In-memory SQLite for test isolation.

## Affected Areas

| Area | Impact | Description |
|------|--------|-------------|
| `cmd/api/main.go` | New | Entry point, DI wiring, server start |
| `internal/note/model.go` | New | Note struct, validation |
| `internal/note/store.go` | New | NoteStore interface + SQLite impl |
| `internal/note/handler.go` | New | HTTP handlers (Create, List, Complete) |
| `internal/note/handler_test.go` | New | Handler unit tests |
| `internal/note/store_test.go` | New | Store integration tests |
| `migrations/001_create_notes.sql` | New | Schema DDL |
| `go.mod` / `go.sum` | New | Module + 4 deps (chi, uuid, sqlite, testify) |
| `Makefile` | New | build, test, run targets |

## Risks

| Risk | Likelihood | Mitigation |
|------|------------|------------|
| SQLite write serialization under load | Low | Single-user scope; WAL mode sufficient |
| modernc.org/sqlite binary size (~15MB) | Low | Acceptable for this use case |
| Schema drift without migration tool | Low | Single table; startup Migrate() function |

## Rollback Plan

Greenfield project — rollback is `git revert` or branch deletion. No existing functionality is affected.

## Dependencies

- Go 1.22+
- github.com/go-chi/chi/v5
- modernc.org/sqlite
- github.com/google/uuid
- github.com/stretchr/testify

## Success Criteria

- [x] POST /notes returns 201 with persisted note (uuid, title, content, completed=false, createdAt)
- [x] POST /notes without title returns 400
- [x] GET /notes returns all created notes as JSON array
- [x] PATCH /notes/{id}/complete returns 200 and sets completed=true
- [x] PATCH /notes/{unknown-id}/complete returns 404
- [x] Completing an already-completed note returns 200 (idempotent)
- [x] All tests pass with `go test -race ./...`
- [x] Response time < 200ms locally
