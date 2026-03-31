# Tasks: Note Filtering

## Phase 1: Model (Foundation)

- [ ] 1.1 Add `ListFilter` struct to `internal/note/model.go` with fields `Completed *bool` and `Search string`
  - Verify: `go build ./...` passes; struct is importable from handler/store

## Phase 2: Store (Core Implementation)

- [ ] 2.1 Change `NoteStore.List` interface signature in `internal/note/store.go` from `List(ctx context.Context) ([]Note, error)` to `List(ctx context.Context, filter ListFilter) ([]Note, error)`
  - Verify: interface definition updated (will break compilation until callers update)
- [ ] 2.2 Rewrite `SQLiteStore.List` in `internal/note/store.go` to build dynamic SQL with `WHERE` clauses: `completed = ?` when `filter.Completed != nil`, `(title LIKE ? OR content LIKE ?)` when `filter.Search != ""`, joined with `AND`. Use `[]any` args slice for parameterized queries. Add `import "strings"`.
  - Verify: `go vet ./internal/note/` passes on store.go

## Phase 3: Store Tests

- [ ] 3.1 Update existing `TestStoreList` and `TestStoreListEmpty` in `internal/note/store_test.go` to pass `ListFilter{}` to `store.List()`
  - Verify: existing tests compile
- [ ] 3.2 Add `TestStoreListFilterCompletedTrue` — seed completed + incomplete notes, call `List(ctx, ListFilter{Completed: boolPtr(true)})`, assert only completed returned (REQ-5 scenario 1)
- [ ] 3.3 Add `TestStoreListFilterCompletedFalse` — assert only incomplete returned (REQ-5 scenario 2)
- [ ] 3.4 Add `TestStoreListSearchTitle` — seed note with known title, search substring, assert match (REQ-6 scenario 1)
- [ ] 3.5 Add `TestStoreListSearchContent` — search by content substring (REQ-6 scenario 2)
- [ ] 3.6 Add `TestStoreListCombinedFilters` — both completed + search, assert AND logic (REQ-7 scenario 1)
- [ ] 3.7 Add `TestStoreListCombinedNoResults` — combined filters with no match returns `[]` (REQ-7 scenario 2)
  - Verify: `go test ./internal/note/ -run TestStoreList` — all pass

## Phase 4: Handler (Integration / Wiring)

- [ ] 4.1 Update `ListNotes` in `internal/note/handler.go`: parse `completed` query param with `r.URL.Query().Has("completed")` + switch on `"true"`/`"false"`, return 400 with `"invalid completed filter"` on any other value. Parse `search` with `r.URL.Query().Get("search")`. Build `ListFilter` and pass to `store.List(ctx, filter)`.
  - Verify: `go build ./...` passes (all callers compile)

## Phase 5: Handler Tests

- [ ] 5.1 Update `mockStore.List` signature in `internal/note/handler_test.go` to accept `ListFilter` parameter
  - Verify: existing handler tests compile and pass
- [ ] 5.2 Add `TestHandlerListFilterCompleted` — `GET /notes?completed=true` returns 200 with only completed notes (integration with real store)
- [ ] 5.3 Add `TestHandlerListFilterCompletedFalse` — `GET /notes?completed=false` returns 200 with only incomplete notes
- [ ] 5.4 Add `TestHandlerListCompletedEmpty400` — `GET /notes?completed=` returns 400 with `{"error":"invalid completed filter"}` (REQ-5 scenario 3)
- [ ] 5.5 Add `TestHandlerListCompletedInvalid400` — `GET /notes?completed=maybe` returns 400 (REQ-5 scenario 4)
- [ ] 5.6 Add `TestHandlerListSearch` — `GET /notes?search=grocer` returns matching note (REQ-6 scenario 1)
- [ ] 5.7 Add `TestHandlerListSearchEmpty` — `GET /notes?search=` returns all notes (REQ-6 scenario 3)
- [ ] 5.8 Add `TestHandlerListCombined` — `GET /notes?completed=true&search=store` returns AND-filtered results (REQ-7 scenario 1)
  - Verify: `go test ./internal/note/ -run TestHandler` — all pass

## Phase 6: Full Verification

- [ ] 6.1 Run full test suite: `go test ./...` — all tests pass, no regressions
- [ ] 6.2 Run `go vet ./...` — no warnings
