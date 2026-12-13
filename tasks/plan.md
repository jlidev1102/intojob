# Implementation Plan: Job URL Import

Source of truth: [`SPEC.md`](../SPEC.md). This plan only orders the work; behaviour and limits are defined there.

## Overview

Add a URL import to the New job dialog. The Go backend downloads the page, converts it to text, asks Claude Haiku for structured fields, and returns them to pre-fill the form. The user edits and saves. Skills (with per-skill years) are stored in a new one-to-many `job_skills` table; salary is a column on `jobs`.

## Architecture Decisions

- **Persistence before import.** Skills and salary are saved and shown first (Tasks 1–2), so the data model is proven with manual entry before any network or LLM code exists.
- **Three small backend packages** (`config`, `fetch`, `extract`) with no dependency on each other. They are wired together only in `app.go`, so they can be built and tested in parallel.
- **Interfaces at the seams** (`Fetcher`, `Extractor`) so `App.ImportJobFromURL` is tested with fakes. Real network and real API calls never run in `go test ./...`.
- **Plain `net/http`** for the Claude API; **forced tool use** for structured output. No new module dependencies; `golang.org/x/net/html` is already in `go.sum`, we only promote it to a direct import.
- **SSRF guard in the dialer**, not only on the input URL. Checking the resolved IP at connect time also covers redirects and DNS tricks.
- **Vertical slices where possible.** Task 1+2 is a full feature (store and show skills by hand). Task 6+7 is the second (import end to end).

## Dependency Graph

```
Task 1  job model: skills + salary ──► Task 2  form + detail UI (manual entry)
                                              │
Task 3  config ─┐                             │
Task 4  fetch ──┼─► Task 6  ImportJobFromURL ─┴─► Task 7  Import button in form ─► Task 8  polish
Task 5  extract ┘
```

Tasks 1, 3, 4, 5 have no dependency on each other and can run in parallel. Task 2 needs 1. Task 6 needs 3, 4, 5. Task 7 needs 2 and 6.

## Task List

### Phase 1: Persist skills and salary (vertical slice, no network)
- [x] Task 1: Job model with skills and salary
- [ ] Task 2: Skills and salary in the form and detail page

### Checkpoint A: Persistence
- [ ] `go test ./...` and `go vet ./...` pass; `tsc --noEmit` and `npm run lint` clean
- [ ] In `make dev`: create a job with 2 skills (one without years) and a salary; restart the app; it is all still there
- [ ] A job created before this change still opens without error

### Phase 2: Backend building blocks (parallelizable)
- [ ] Task 3: Config loader for `ANTHROPIC_API_KEY`
- [ ] Task 4: Page fetcher (URL guard, download, HTML to text)
- [ ] Task 5: Claude extractor

### Checkpoint B: Building blocks
- [ ] `go test ./...` passes with no network access and no key
- [ ] `ANTHROPIC_LIVE=1 go test ./internal/extract -run Live -v` returns sensible fields for the fixture posting
- [ ] Review with human: prompt wording and tool schema

### Phase 3: Import end to end
- [ ] Task 6: `ImportJobFromURL` bound method
- [ ] Task 7: Import button in the New job form

### Checkpoint C: Feature complete
- [ ] Manual acceptance on 3 real postings (clean, no salary, non-job page): criteria 1–6 in the spec
- [ ] Failure paths each show a readable inline message (bad URL, offline, key missing)
- [ ] `git status` shows no secrets; `git check-ignore .env.local` passes

### Phase 4: Wrap-up
- [ ] Task 8: Setup docs and `.env.example`

## Risks and Mitigations

| Risk | Impact | Mitigation |
|---|---|---|
| Uncommitted work already in the tree (`app.go`, `App.tsx`, `wailsjs/*`, `internal/job/`) overlaps the files this plan edits | Med | Ask the user whether to commit the existing work first so each task's diff stays reviewable. See Open Questions. |
| Many job sites (LinkedIn, Indeed) block bots or render with JavaScript | High | Out of scope by agreement. Show a clear message ("page has no readable job text"), and test that case explicitly. |
| Model returns wrong or invented values | Med | Forced tool schema, "only what is stated" prompt, user reviews before saving, empty beats guessed. |
| Prompt injection in page text | Low | Page text is delimited and declared untrusted. Model output can only fill five reviewable fields. |
| SSRF via redirect or DNS rebinding | Med | Validate the resolved IP inside a custom `DialContext`; cap redirects; test with `httptest` on loopback. |
| `wailsjs` bindings go stale after changing Go types | Low | Regenerate in every task that changes bound types (`wails generate module`); `tsc` catches drift. |
| GORM `Preload` forgotten on one query path | Low | Test asserts skills are present from `Create`, `List`, and `Archive`. |
| No frontend test runner | Low | Accepted. Typecheck, lint, and the manual checks at the checkpoints. |

## Open Questions

- Commit the existing uncommitted work (job CRUD, shadcn components) before Task 1 starts? Recommended: yes, as one commit, so this feature's commits are clean.

## Verification Commands (used throughout)

```
go test ./... && go vet ./... && gofmt -l .
cd frontend && npx tsc --noEmit && npm run lint && npm run format:check
```
