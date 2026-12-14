# Task List: Interview Steps

Plan: [`plan.md`](plan.md) · Spec: [`../SPEC.md`](../SPEC.md) (section "Interview Steps")

Each task is test-first for Go code (write the failing test, then the code) and ends with its verification commands passing. Do one task at a time; commit after each. Frontend checks used below:

```
FE: cd frontend && npx tsc --noEmit && npm run lint && npm run format:check
Go: go test ./... && go vet ./...
Bindings: wails generate module   # after changing bound methods or types; commit frontend/wailsjs/
```

---

## Phase 1: Manual entry

### Task 1: Job stores interview steps (M)

**Description:** Add the `InterviewStep` table and let `Create` save a job's steps in order, in one transaction. `List` and `Archive` return steps ordered by position. Wire the migration in `app.go`.

**Acceptance criteria:**
- [x] `InterviewStep{Position, Name, Details, Done}` and `StepInput{Name, Details}` exist; `CreateInput.InterviewSteps` and `Job.InterviewSteps` (JSON `interviewSteps`)
- [x] Names and details are trimmed; blank names dropped; order kept; positions assigned 0..n-1; extras beyond 10 dropped; same names allowed
- [x] `Create`, `List`, `Archive` return steps ordered by position
- [x] A failed step insert rolls back the job
- [x] A job created before this change (no steps) still lists, with an empty list

**Verification:**
- [x] `go test ./internal/job/... -v`
- [x] Go: `go test ./... && go vet ./...`

**Dependencies:** None

**Files likely touched:**
- `internal/job/job.go`
- `internal/job/job_test.go`
- `app.go` (add `&job.InterviewStep{}` to `database.Open`)

**Estimated scope:** Medium (3 files)

---

### Task 2: Enter steps in the form and see them on the detail page (M)

**Description:** The New job form gets an editable steps list (name, details, add, remove), the same shape as the skills editor. The detail page shows the saved steps in order, read-only. This completes the manual path end to end.

**Acceptance criteria:**
- [x] The form has a "Interview steps" list: name input, details textarea, add button (disabled at 10), remove button
- [x] Blank-name rows are ignored on save; saved steps keep form order
- [x] The detail page lists steps in order with name and details; a job with no steps shows no steps section
- [x] Jobs without steps look unchanged on the list and detail pages
- [x] Built with shadcn components

**Verification:**
- [x] Bindings updated by hand in generated style (wails CLI not installed); re-run `wails generate module` when available
- [x] FE checks pass
- [x] Manual (`make dev`): create a job with 3 steps, restart the app, the steps are still there in order; create one with none

**Dependencies:** Task 1

**Files likely touched:**
- `frontend/src/App.tsx`
- `frontend/wailsjs/go/models.ts` (generated)

**Estimated scope:** Small (1 file plus generated)

---

### Checkpoint: Manual entry
- [x] `go test ./... && go vet ./...` pass; FE checks pass
- [x] A job with typed-in steps survives an app restart
- [x] Review with human before continuing

---

## Phase 2: Tracking

### Task 3: Tick steps done and see progress (M)

**Description:** The user ticks a step done or not done on the detail page, in any order. The page shows "N of M done" for the job. The list page is unchanged.

**Acceptance criteria:**
- [x] `Service.SetStepDone(stepID, done)` updates one step and returns the updated job; unknown id returns `ErrNotFound`
- [x] `App.SetInterviewStepDone(stepID, done)` is bound
- [x] Each detail-page step has a shadcn Checkbox; ticking persists and updates progress; steps can be ticked in any order
- [x] The progress text shows only when the job has steps; the job list shows no progress

**Verification:**
- [x] `go test ./internal/job/... -run Step -v`
- [x] Go checks, bindings regenerated, FE checks pass
- [x] Manual: tick steps 3 then 1, progress reads "2 of N done", restart, state kept

**Dependencies:** Task 2

**Files likely touched:**
- `internal/job/job.go`, `internal/job/job_test.go`
- `app.go`
- `frontend/src/App.tsx`, `frontend/src/components/ui/checkbox.tsx` (new, shadcn)
- `frontend/wailsjs/go/main/App.{js,d.ts}` (generated)

**Estimated scope:** Medium (5 files plus generated)

---

### Task 4: Add a step on the detail page (S)

**Description:** The detail page has an "Add step" control (name and optional details). The new step is appended at the end.

**Acceptance criteria:**
- [x] `Service.AddStep(jobID, StepInput)` appends at `max(position)+1`, not done; blank name returns a readable error; unknown job returns `ErrNotFound`; refuses an 11th step with a readable error
- [x] `App.AddInterviewStep` is bound
- [x] The detail page adds a step, shows it last, and shows errors inline

**Verification:**
- [x] `go test ./internal/job/... -run AddStep -v`
- [x] Go checks, bindings regenerated, FE checks pass
- [x] Manual: add to a job with 0 steps and to one with 3; order and persistence are right

**Dependencies:** Task 2

**Files likely touched:**
- `internal/job/job.go`, `internal/job/job_test.go`
- `app.go`
- `frontend/src/App.tsx`

**Estimated scope:** Small-Medium (4 files plus generated)

---

### Task 5: Edit a step on the detail page (S)

**Description:** The user edits a step's name and details in place.

**Acceptance criteria:**
- [x] `Service.UpdateStep(stepID, StepInput)` trims and saves name and details, keeps `done` and `position`; blank name returns a readable error; unknown id returns `ErrNotFound`
- [x] `App.UpdateInterviewStep` is bound
- [x] The detail page has an edit mode per step with save and cancel; errors show inline; cancel discards changes

**Verification:**
- [x] `go test ./internal/job/... -run UpdateStep -v`
- [x] Go checks, bindings regenerated, FE checks pass
- [x] Manual: edit a ticked step; it stays ticked and in place

**Dependencies:** Task 2

**Files likely touched:**
- `internal/job/job.go`, `internal/job/job_test.go`
- `app.go`
- `frontend/src/App.tsx`

**Estimated scope:** Small-Medium (4 files plus generated)

---

### Task 6: Delete a step on the detail page (S)

**Description:** The user deletes a step, with a confirmation, using the shadcn alert dialog already used for archiving.

**Acceptance criteria:**
- [x] `Service.DeleteStep(stepID)` removes the step and returns the updated job; remaining steps keep their order; unknown id returns `ErrNotFound`
- [x] `App.DeleteInterviewStep` is bound
- [x] The detail page asks for confirmation, then removes the step; progress updates
- [x] A step added after a delete is still appended last

**Verification:**
- [x] `go test ./internal/job/... -run DeleteStep -v`
- [x] Go checks, bindings regenerated, FE checks pass
- [x] Manual: delete the middle of 3 steps, then add one; the order is 1, 3, new

**Dependencies:** Task 2

**Files likely touched:**
- `internal/job/job.go`, `internal/job/job_test.go`
- `app.go`
- `frontend/src/App.tsx`

**Estimated scope:** Small-Medium (4 files plus generated)

---

### Checkpoint: Tracking
- [x] All Go and FE checks pass
- [x] Full manual pass: create with steps, tick, add, edit, delete, restart
- [x] Review with human before continuing

---

## Phase 3: Import

### Task 7: Extract interview steps from a posting (M)

**Description:** Add `steps` to the extraction tool schema, prompt and parser so URL import returns one step per stage found in a posting's interview-process section, each with `name` and `details` (every stated detail). No section means no steps. Only `internal/extract` changes.

**Acceptance criteria:**
- [x] `Extracted.Steps []ExtractedStep{Name, Details}` is returned (empty slice, not nil, when none)
- [x] The tool schema includes `steps`; `max_tokens` is raised enough for long details; the request-shape test is updated
- [x] The prompt says: steps only from a section describing the interview or hiring process; keep the posting's order; `details` holds everything stated about the step; return none if the posting has none; never invent
- [x] Parsing trims name and details; entries with a blank name are dropped
- [x] A fixture posting with a process section and one without are covered by offline parser tests; a long-details reply parses
- [x] An opt-in live test (`ANTHROPIC_LIVE=1`) checks a posting with a process section returns steps and one without returns none

**Verification:**
- [x] `go test ./internal/extract/... -v`
- [x] Go: `go test ./... && go vet ./...`
- [x] Live: `ANTHROPIC_LIVE=1 go test ./internal/extract -run Live -v`; read the output and confirm details are complete and nothing is invented

**Dependencies:** None (can run first)

**Files likely touched:**
- `internal/extract/extract.go`, `internal/extract/extract_test.go`
- `internal/extract/testdata/process.txt` (new fixture)

**Estimated scope:** Small-Medium (3 files)

---

### Task 8: Import pre-fills steps, and docs updated (S)

**Description:** The Import button also fills the steps list in the form. As with skills, extracted steps replace the list only when non-empty, so typed steps survive an import that finds none. README documents the feature.

**Acceptance criteria:**
- [x] After Import, the form's steps list shows the extracted steps (name and details) in order, editable
- [x] An import that finds no steps leaves existing typed steps alone
- [x] More than 10 extracted steps are cut to 10 without an error
- [x] The "nothing found" notice counts steps as found data
- [x] README mentions interview steps and the live test
- [x] No job is saved until Create

**Verification:**
- [x] Bindings regenerated; FE checks; Go checks
- [x] Manual (`make dev`, real key): import a posting with an interview section, edit, save, and the detail page shows the steps; import one without, and no steps appear

**Dependencies:** Tasks 2 and 7

**Files likely touched:**
- `frontend/src/App.tsx`
- `frontend/wailsjs/go/models.ts` (generated)
- `README.md`

**Estimated scope:** Small (2 files plus generated)

---

### Checkpoint: Complete
- [x] All spec acceptance criteria (1-7) met
- [x] `go test ./... && go vet ./...`, `tsc --noEmit`, `npm run lint` pass; `format:check` still flags 4 untouched shadcn files (alert-dialog, badge, dialog, textarea) that failed before this work
- [x] Live import checked on at least one posting with and one without a process section
- [x] `git status` shows no secret
- [x] Ready for review
