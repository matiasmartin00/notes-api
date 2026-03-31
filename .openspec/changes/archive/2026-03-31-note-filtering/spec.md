# Delta Spec: Note Filtering

> Change: `note-filtering` | Base: `notes-api.md` (REQ-2: List Notes)

## ADDED Requirements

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

## MODIFIED Requirements

### REQ-2: List Notes (Updated)

The system MUST accept `GET /notes` with optional query parameters `completed` and `search`. When no parameters are provided, it MUST return all notes ordered by `createdAt` descending. When parameters are provided, filtering rules from REQ-5, REQ-6, and REQ-7 apply. An empty result set MUST return `200` with `[]`.

(Previously: returned all notes unconditionally with no query parameter support.)

#### Scenario: No params returns all notes (unchanged)

- GIVEN two notes exist in the database
- WHEN the client sends `GET /notes`
- THEN the response status MUST be `200`
- AND the body MUST contain both notes ordered by `createdAt` descending

## Domain Changes

### ListFilter Struct (model.go)

| Field | Type | Description |
|-------|------|-------------|
| Completed | *bool | nil = no filter; true = only completed; false = only incomplete |
| Search | string | empty = no filter; non-empty = LIKE substring match |

### NoteStore Interface (store.go)

| Method | Current Signature | New Signature |
|--------|-------------------|---------------|
| List | `List(ctx context.Context) ([]Note, error)` | `List(ctx context.Context, filter ListFilter) ([]Note, error)` |

## API Contract

```
GET /notes?completed={true|false}&search={term}

Query Params:
  completed  — optional; "true" or "false"; present+empty/invalid → 400
  search     — optional; empty or absent → no text filter

Responses:
  200  — []{Note}  (may be empty [])
  400  — {"error": "invalid completed filter"}
```

## Acceptance Criteria Map

| Criterion | Scenario(s) |
|-----------|-------------|
| No params → all notes | REQ-2: No params (unchanged) |
| completed=true → completed only | REQ-5: Filter completed=true |
| completed=false → incomplete only | REQ-5: Filter completed=false |
| completed= → 400 | REQ-5: Empty completed value |
| completed=invalid → 400 | REQ-5: Invalid completed value |
| search=term → fuzzy match | REQ-6: Search title, Search content |
| search= → all notes | REQ-6: Empty search |
| search absent → all notes | REQ-6: Search absent |
| completed+search → AND | REQ-7: Combined filters |
| No results → 200 [] | REQ-7: Combined no results |
