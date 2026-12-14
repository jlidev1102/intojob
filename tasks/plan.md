# Implementation Plan: Interview Steps

Source of truth: the "Interview Steps" section of [`SPEC.md`](../SPEC.md) and [`docs/intent/interview-steps.md`](../docs/intent/interview-steps.md). This plan only orders the work; behaviour and limits are defined there.

The earlier URL-import plan is kept as [`url-import-plan.md`](url-import-plan.md) and [`url-import-todo.md`](url-import-todo.md).

## Overview

Each job gets an ordered list of interview steps (name, details, done). The user can type steps in the New job form, tick them off on the detail page, and add, edit and delete them there. URL import also extracts steps from a posting's interview-process section, with every stated detail.

## Architecture Decisions

- **Same pattern as skills.** A new `interview_steps` table, one job to many steps, preloaded in `List`/`Archive`, cleaned in `Create`, migrated in `app.go`. No new packages and no new dependencies.
- **Manual first, import last.** Tasks 1-6 deliver the whole feature by hand, so the data model and UI are proven before any LLM work. Import (Tasks 7-8) only pre-fills what already exists.
- **Step edits are service methods returning the updated `Job`**, exposed as thin `App` methods. The frontend replaces the job in state with the result, as `ArchiveJob` already does.
- **Position is an integer set by the service.** `Create` assigns 0..n-1 in form order, `Add` uses `max(position)+1`, reads order by position. Delete leaves gaps, which is harmless.
- **Done checkbox uses shadcn's Checkbox**, built on `@base-ui/react`, which is already a dependency. Adding the component file is not a new dependency.
- **Extraction is independent of persistence.** Task 7 touches only `internal/extract`, so it can start at any time. It is the main risk (an LLM must find a loosely-defined section and keep every detail), so run its live check early.
- **Step ops are scoped to the job.** The service verifies a step belongs to the given job where the job id is known, so a stale id cannot change another job.

## Dependency Graph

```
Task 1  model + Create (backend) ──► Task 2  form editor + detail list (manual entry)
                                          │
                                          ├─► Task 3  tick done + progress
                                          ├─► Task 4  add step on detail page
                                          ├─► Task 5  edit step
                                          └─► Task 6  delete step
Task 7  extraction (steps in tool schema + prompt) ──┐
Task 2 (form editor) ────────────────────────────────┴─► Task 8  Import pre-fills steps + docs
```

Task 7 has no dependency and can run in parallel with anything. Tasks 3-6 each need Task 2 but not each other (they share `JobDetail` in `App.tsx`, so do them one at a time to avoid merge conflicts).

## Task List

### Phase 1: Manual entry

- [x] Task 1: Job stores interview steps (M)
- [x] Task 2: Enter steps in the form and see them on the detail page (M)

### Checkpoint: Manual entry

### Phase 2: Tracking

- [x] Task 3: Tick steps done and see progress (M)
- [x] Task 4: Add a step on the detail page (S)
- [x] Task 5: Edit a step on the detail page (S)
- [x] Task 6: Delete a step on the detail page (S)

### Checkpoint: Tracking

### Phase 3: Import

- [x] Task 7: Extract interview steps from a posting (M)
- [ ] Task 8: Import pre-fills steps, and docs updated (S)

### Checkpoint: Complete

Details for each task are in [`todo.md`](todo.md).

## Risks and Mitigations

| Risk | Impact | Mitigation |
|---|---|---|
| The model invents steps or drops details | High | Prompt says "only from a section describing the process; include every stated detail; none if absent". Add a fixture with no process section and assert empty. Run the opt-in live test on 2-3 real postings before Task 8. |
| `max_tokens` (1500) truncates the tool call when details are long | Medium | Raise it in Task 7; test that a long-details reply still parses. |
| Regenerated `wailsjs` bindings drift or are forgotten | Medium | Each task that adds a bound method or type runs `wails generate module` and commits `frontend/wailsjs/`. |
| Detail-page edits clash because Tasks 3-6 all touch `JobDetail` | Low | Do them in order, one commit each. |
| Step op on a stale id changes the wrong row | Low | Service checks the step exists (and belongs to the job); unknown id returns `ErrNotFound`. |
| Existing local databases lack the new table | Low | `AutoMigrate` creates it; Task 1 test opens a pre-feature job and lists it. |

## Open Questions

- None blocking. Confirm the step cap is 10 (already set in the spec).
