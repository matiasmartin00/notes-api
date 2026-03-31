# PRD — Task Notes API

## 1. Overview
Build a simple API for managing personal notes. The goal is to validate the full SDD (Specification-Driven Development) flow: definition → implementation → automated validation.

---

## 2. Objective
Allow a user to:
- Create notes
- List notes
- Mark notes as completed

This PRD is optimized to:
- Generate clear specifications
- Facilitate automated code/test generation
- Validate expected behavior

---

## 3. Scope

### Included
- Basic CRUD for notes (no hard delete)
- Database persistence
- REST API

### Excluded
- Authentication
- UI
- Multi-user support

---

## 4. Domain Model

### Note
```json
{
  "id": "uuid",
  "title": "string",
  "content": "string",
  "completed": "boolean",
  "createdAt": "timestamp"
}
```

---

## 5. Functional Requirements

### FR-1: Create Note
**Endpoint:** `POST /notes`

**Request:**
```json
{
  "title": "Buy milk",
  "content": "Go to the supermarket"
}
```

**Response:**
- `201 Created`

```json
{
  "id": "uuid",
  "title": "Buy milk",
  "content": "Go to the supermarket",
  "completed": false,
  "createdAt": "timestamp"
}
```

---

### FR-2: List Notes
**Endpoint:** `GET /notes`

**Response:**
- `200 OK`

```json
[
  {
    "id": "uuid",
    "title": "Buy milk",
    "content": "Go to the supermarket",
    "completed": false,
    "createdAt": "timestamp"
  }
]
```

---

### FR-3: Mark Note as Completed
**Endpoint:** `PATCH /notes/{id}/complete`

**Response:**
- `200 OK`

```json
{
  "id": "uuid",
  "completed": true
}
```

---

## 6. Non-Functional Requirements

- Response time < 200ms locally
- RESTful API
- Persistent data (PostgreSQL or similar)
- Testable code

---

## 7. Acceptance Criteria

- Creating a note returns `201` and persists the data
- Listing notes returns all created notes
- Marking as completed changes `completed = true`
- Creating a note without a `title` is not allowed

---

## 8. Edge Cases

- Create note without title → `400 Bad Request`
- Non-existent ID → `404 Not Found`
- Mark an already completed note as completed → `200 OK` (idempotent)

---

## 9. Success Metrics

- Tests pass at 100%
- API responds correctly according to specification
- An OpenAPI contract can be generated without ambiguities

---

## 10. Notes for SDD

This PRD is designed to:
- Be easily converted into OpenAPI
- Generate automated tests (contract testing)
- Serve as input for code generation

Recommended next step:
→ Derive an OpenAPI spec directly from this PRD
→ Generate contract tests before implementing
