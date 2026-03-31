# Task Notes API — Specification

## Purpose

REST API for managing personal task notes. Supports creation, listing, and completion of notes backed by SQLite.

## Domain Model

| Field | Type | Constraints |
|-------|------|-------------|
| id | UUID v4 | Server-generated, immutable |
| title | string | MUST NOT be empty |
| content | string | MAY be empty or omitted |
| completed | boolean | Default: false |
| createdAt | RFC 3339 timestamp | Server-generated, immutable |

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

The system MUST accept `GET /notes` and return `200 OK` with a JSON array of all persisted notes ordered by `createdAt` descending.

#### Scenario: List notes returns all notes

- GIVEN two notes exist in the database
- WHEN the client sends `GET /notes`
- THEN the response status MUST be `200`
- AND the body MUST be a JSON array containing both notes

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
| List returns all notes | REQ-2: List all |
| Empty list returns [] | REQ-2: Empty array |
| Complete sets completed=true | REQ-3: Complete existing |
| Unknown ID returns 404 | REQ-3: Unknown ID |
| Idempotent complete | REQ-3: Already-completed |
| Error format consistent | REQ-4: Error body structure |
