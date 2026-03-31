# Task Notes API

A simple REST API for managing personal task notes, built with Go and SQLite.

**This project is a test bed for an SDD (Specification-Driven Development) orchestrator.** The API itself is intentionally simple — the real purpose is to validate the full SDD workflow: specification, design, implementation, verification, and archival driven by an AI orchestrator.

## Stack

- **Go** (Chi router)
- **SQLite** (via `modernc.org/sqlite` — zero-CGo)
- **SDD orchestrator** powering the full development lifecycle

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/notes` | Create a note (title required, content optional) |
| `GET` | `/notes` | List notes (supports `completed` and `search` query filters) |
| `PATCH` | `/notes/{id}/complete` | Mark a note as completed (idempotent) |

## Getting Started

```bash
# Build
make build

# Run
make run
# API starts on :8080

# Test
make test
```

## Project Structure

```
cmd/api/          — Application entrypoint
internal/note/    — Domain model, SQLite store, HTTP handlers, tests
bruno/            — Bruno API collections for local testing
.openspec/        — SDD specifications, designs, and change archives
```

## SDD Context

This project was developed entirely through an SDD orchestrator that follows a structured pipeline:

1. **Explore** — Investigate requirements and codebase
2. **Propose** — Define intent, scope, and approach
3. **Spec** — Write formal requirements and scenarios
4. **Design** — Technical architecture and decisions
5. **Tasks** — Break down into implementation checklist
6. **Apply** — Implement the code
7. **Verify** — Validate against specs and design
8. **Archive** — Sync specs and archive change artifacts

All SDD artifacts are preserved under `.openspec/` for reference.

## License

See [LICENSE](LICENSE).
