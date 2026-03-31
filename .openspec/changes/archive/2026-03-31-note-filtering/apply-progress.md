# Apply Progress: Note Filtering

**Status**: complete
**Mode**: Standard (no TDD)
**Date**: 2026-03-31

## Completed Tasks (18/18)

### Phase 1: Model
- [x] 1.1 Add `ListFilter` struct to model.go

### Phase 2: Store
- [x] 2.1 Change `NoteStore.List` interface signature
- [x] 2.2 Rewrite `SQLiteStore.List` with dynamic WHERE clauses

### Phase 3: Store Tests
- [x] 3.1 Update existing store tests to pass `ListFilter{}`
- [x] 3.2 `TestStoreListFilterCompletedTrue`
- [x] 3.3 `TestStoreListFilterCompletedFalse`
- [x] 3.4 `TestStoreListSearchTitle`
- [x] 3.5 `TestStoreListSearchContent`
- [x] 3.6 `TestStoreListCombinedFilters`
- [x] 3.7 `TestStoreListCombinedNoResults`

### Phase 4: Handler
- [x] 4.1 Update `ListNotes` handler with query param parsing + validation

### Phase 5: Handler Tests
- [x] 5.1 Update `mockStore.List` signature
- [x] 5.2 `TestHandlerListFilterCompleted`
- [x] 5.3 `TestHandlerListFilterCompletedFalse`
- [x] 5.4 `TestHandlerListCompletedEmpty400`
- [x] 5.5 `TestHandlerListCompletedInvalid400`
- [x] 5.6 `TestHandlerListSearch`
- [x] 5.7 `TestHandlerListSearchEmpty`
- [x] 5.8 `TestHandlerListCombined`

### Phase 6: Verification
- [x] 6.1 `go test -race -count=1 ./...` — all pass
- [x] 6.2 `go vet ./...` — no warnings

## Files Changed

| File | Action | What Was Done |
|------|--------|---------------|
| `internal/note/model.go` | Modified | Added `ListFilter` struct with `Completed *bool` and `Search string` |
| `internal/note/store.go` | Modified | Updated `NoteStore.List` signature to accept `ListFilter`; rewrote `SQLiteStore.List` with dynamic WHERE clauses using `[]any` args |
| `internal/note/handler.go` | Modified | Added query param parsing for `completed` (Has+switch) and `search` (Get); validation returns 400 for invalid completed values |
| `internal/note/handler_test.go` | Modified | Updated `mockStore.List` signature; added 7 new handler filter tests |
| `internal/note/store_test.go` | Modified | Updated existing List tests; added 6 new store filter tests |

## Deviations from Design

None — implementation matches design exactly.

## Issues Found

None.

## Test Results

```
ok  sdd-test/internal/note  1.847s (race enabled)
go vet ./... — clean
```
