# Notes API — Specification

> Living document. Source of truth for the current state of the Notes API.
> Last synced from: `.openspec/changes/note-filtering/spec.md`
> Last updated: 2026-03-31

## Purpose

REST API for managing personal task notes. Supports creation, listing, and completion of notes backed by SQLite.

## Domain Model

### Note

| Field | Type | Constraints |
|-------|------|-------------|
| id | UUID v4 | Server-generated, immutable |
| title | string | MUST NOT be empty |
| content | string | MAY be empty or omitted |
| completed | boolean | Default: false |
| createdAt | RFC 3339 timestamp | Server-generated, immutable |

### ListFilter

| Field | Type | Description |
|-------|------|-------------|
| Completed | *bool | nil = no filter; true = only completed; false = only incomplete |
| Search | string | empty = no filter; non-empty = LIKE substring match on title OR content |

### NoteStore Interface

| Method | Signature |
|--------|-----------|
| Create | `Create(ctx context.Context, n Note) (Note, error)` |
| List | `List(ctx context.Context, filter ListFilter) ([]Note, error)` |
| Complete | `Complete(ctx context.Context, id string) (Note, error)` |

## Requirements

### REQ-1: Create Note

The system MUST accept `POST /notes` with a JSON body containing `title` (required) and `content` (optional). It MUST persist the note and return `201 Created` with the full note including server-generated `id` and `createdAt`. The `completed` field MUST default to `false`.

#### Scenario: Create note with title and content

- GIVEN the API is running
- WHEN the client sends `POST /notes` with `{"title":"Buy milk","content":"Go to store"}`
- THEN the response status MUST be `201`
- AND the body MUST contain `id` (valid UUID), `title`, `content`, `completed: false`, and `createdAt`

#### Scenario: Create note with title only

- GIVEN the API is running
- WHEN the client sends `POST /notes` with `{"title":"Buy milk"}`
- THEN the response status MUST be `201`
- AND `content` MUST be an empty string

#### Scenario: Create note without title returns 400

- GIVEN the API is running
- WHEN the client sends `POST /notes` with `{"content":"no title"}`
- THEN the response status MUST be `400`
- AND the body MUST contain an error message indicating title is required

#### Scenario: Create note with empty title returns 400

- GIVEN the API is running
- WHEN the client sends `POST /notes` with `{"title":""}`
- THEN the response status MUST be `400`

### REQ-2: List Notes

The system MUST accept `GET /notes` with optional query parameters `completed` and `search`. When no parameters are provided, it MUST return all notes ordered by `createdAt` descending. When parameters are provided, filtering rules from REQ-5, REQ-6, and REQ-7 apply. An empty result set MUST return `200` with `[]`.

#### Scenario: List notes returns all notes (no params)

- GIVEN two notes exist in the database
- WHEN the client sends `GET /notes`
- THEN the response status MUST be `200`
- AND the body MUST contain both notes ordered by `createdAt` descending

#### Scenario: List notes when none exist returns empty array

- GIVEN no notes exist
- WHEN the client sends `GET /notes`
- THEN the response status MUST be `200`
- AND the body MUST be `[]`

### REQ-3: Complete Note

The system MUST accept `PATCH /notes/{id}/complete` and set the note's `completed` field to `true`. The operation MUST be idempotent — completing an already-completed note MUST return `200 OK`.

#### Scenario: Complete an existing note

- GIVEN a note exists with `completed: false`
- WHEN the client sends `PATCH /notes/{id}/complete`
- THEN the response status MUST be `200`
- AND the body MUST contain `id` and `completed: true`

#### Scenario: Complete an already-completed note (idempotent)

- GIVEN a note exists with `completed: true`
- WHEN the client sends `PATCH /notes/{id}/complete`
- THEN the response status MUST be `200`
- AND `completed` MUST remain `true`

#### Scenario: Complete with unknown ID returns 404

- GIVEN no note exists with ID `00000000-0000-0000-0000-000000000000`
- WHEN the client sends `PATCH /notes/00000000-0000-0000-0000-000000000000/complete`
- THEN the response status MUST be `404`

### REQ-4: Error Response Format

All error responses (4xx) MUST return JSON with an `error` string field.

#### Scenario: Error body structure

- GIVEN any request that triggers a 4xx
- THEN the response Content-Type MUST be `application/json`
- AND the body MUST match `{"error":"<message>"}`

### REQ-5: Filter Notes by Completion Status

The system MUST accept an optional `completed` query parameter on `GET /notes`. When present, it MUST be exactly `"true"` or `"false"`. The system MUST return only notes matching the filter. If the `completed` key is present but its value is empty or not `"true"`/`"false"`, the system MUST return `400` with `{"error":"invalid completed filter"}`.

#### Scenario: Filter completed=true returns only completed notes

- GIVEN notes exist: "A" (completed: true), "B" (completed: false)
- WHEN the client sends `GET /notes?completed=true`
- THEN the response status MUST be `200`
- AND the body MUST contain only note "A"

#### Scenario: Filter completed=false returns only incomplete notes

- GIVEN notes exist: "A" (completed: true), "B" (completed: false)
- WHEN the client sends `GET /notes?completed=false`
- THEN the response status MUST be `200`
- AND the body MUST contain only note "B"

#### Scenario: Empty completed value returns 400

- GIVEN the API is running
- WHEN the client sends `GET /notes?completed=`
- THEN the response status MUST be `400`
- AND the body MUST be `{"error":"invalid completed filter"}`

#### Scenario: Invalid completed value returns 400

- GIVEN the API is running
- WHEN the client sends `GET /notes?completed=maybe`
- THEN the response status MUST be `400`
- AND the body MUST be `{"error":"invalid completed filter"}`

### REQ-6: Search Notes by Text

The system MUST accept an optional `search` query parameter on `GET /notes`. When present and non-empty, the system MUST return only notes where `title` OR `content` contains the search term (case-insensitive, substring match via SQL LIKE `%term%`). When `search` is absent or empty, no text filter SHALL be applied.

#### Scenario: Search matching title

- GIVEN a note exists with title "Buy groceries" and content "milk, eggs"
- WHEN the client sends `GET /notes?search=grocer`
- THEN the response status MUST be `200`
- AND the body MUST contain the matching note

#### Scenario: Search matching content

- GIVEN a note exists with title "Shopping" and content "buy milk and eggs"
- WHEN the client sends `GET /notes?search=milk`
- THEN the response status MUST be `200`
- AND the body MUST contain the matching note

#### Scenario: Empty search returns all notes

- GIVEN two notes exist
- WHEN the client sends `GET /notes?search=`
- THEN the response status MUST be `200`
- AND the body MUST contain both notes

#### Scenario: Search absent returns all notes

- GIVEN two notes exist
- WHEN the client sends `GET /notes`
- THEN the response status MUST be `200`
- AND the body MUST contain both notes

### REQ-7: Combined Filters Use AND Logic

When both `completed` and `search` are provided, the system MUST apply both filters with AND logic — only notes matching both criteria SHALL be returned.

#### Scenario: Combined completed and search filters

- GIVEN notes: "Buy milk" (completed: true, content: "store"), "Buy eggs" (completed: false, content: "store")
- WHEN the client sends `GET /notes?completed=true&search=store`
- THEN the response status MUST be `200`
- AND the body MUST contain only "Buy milk"

#### Scenario: Combined filters with no results

- GIVEN notes: "Buy milk" (completed: true, content: "store")
- WHEN the client sends `GET /notes?completed=false&search=milk`
- THEN the response status MUST be `200`
- AND the body MUST be `[]`

## Non-Functional Requirements

| NFR | Requirement |
|-----|-------------|
| NFR-1 | Response time MUST be < 200ms locally |
| NFR-2 | API MUST follow RESTful conventions |
| NFR-3 | All handlers MUST be testable with in-memory SQLite |
| NFR-4 | All responses MUST set `Content-Type: application/json` |

## Acceptance Criteria Map

| Criterion | Scenario(s) |
|-----------|-------------|
| Create returns 201 with persisted note | REQ-1: Create with title+content, Create title only |
| Missing title returns 400 | REQ-1: Without title, Empty title |
| List returns all notes (no params) | REQ-2: List all |
| Empty list returns [] | REQ-2: Empty array |
| completed=true → completed only | REQ-5: Filter completed=true |
| completed=false → incomplete only | REQ-5: Filter completed=false |
| completed= → 400 | REQ-5: Empty completed value |
| completed=invalid → 400 | REQ-5: Invalid completed value |
| search=term → fuzzy match | REQ-6: Search title, Search content |
| search= → all notes | REQ-6: Empty search |
| search absent → all notes | REQ-6: Search absent |
| completed+search → AND | REQ-7: Combined filters |
| No results → 200 [] | REQ-7: Combined no results |
| Complete sets completed=true | REQ-3: Complete existing |
| Unknown ID returns 404 | REQ-3: Unknown ID |
| Idempotent complete | REQ-3: Already-completed |
| Error format consistent | REQ-4: Error body structure |

## Implementation Status

- **Status**: Implemented and verified
- **Coverage**: 33 tests passing with -race
- **All scenarios**: Tested and passing (10 filtering + original scenarios)
- **Source changes**: `task-notes-api` (archived 2026-03-31), `note-filtering` (archived 2026-03-31)
