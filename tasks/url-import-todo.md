# Task List: Job URL Import

Plan: [`plan.md`](plan.md) · Spec: [`../SPEC.md`](../SPEC.md)

Each task is test-first (write the failing test, then the code) and ends with the verification commands passing. Do one task at a time; commit after each.

---

## Task 1: Job model with skills and salary (M)

**Description:** Add `Salary` to `Job` and a new `JobSkill` table (one job, many skills, each with optional years). Creating a job inserts its skills in one transaction. All read paths return skills.

**Acceptance criteria:**
- [ ] `Job.Salary` and `JobSkill{Name, YearsExperience *int}` exist; `CreateInput` accepts `Salary` and `Skills []SkillInput`
- [ ] Skill names are trimmed; empty names dropped; duplicates (case-insensitive) dropped, first wins; max 30; years outside 0–60 are rejected with a clear error
- [ ] `Create`, `List`, and `Archive` all return skills
- [ ] A failed skill insert rolls back the job
- [ ] Jobs created before this change still load, with no skills and empty salary

**Verification:**
- [ ] `go test ./internal/job/... -v`
- [ ] `go test ./... && go vet ./...`

**Dependencies:** None

**Files likely touched:**
- `internal/job/job.go`
- `internal/job/job_test.go`
- `app.go` (add `&job.JobSkill{}` to `database.Open`)

---

## Task 2: Skills and salary in the form and detail page (M)

**Description:** Let the user enter salary and a list of skills (name plus optional years, add/remove) in the New job form, and show them on the job detail page. Manual entry only; no import yet. Use shadcn components.

**Acceptance criteria:**
- [ ] Form has a Salary input and a skills editor (add row, remove row, name, optional numeric years)
- [ ] Create sends them to the backend; the detail page shows `Salary` and skills as `Go · 5 yrs` / `Kubernetes`
- [ ] Backend validation errors (e.g. years out of range) appear inline in the dialog
- [ ] Detail page for an old job (no skills, no salary) renders cleanly

**Verification:**
- [ ] `cd frontend && npx tsc --noEmit && npm run lint && npm run format:check`
- [ ] Manual in `make dev`: create a job with 2 skills (one without years) and a salary; restart; still there

**Dependencies:** Task 1

**Files likely touched:**
- `frontend/src/App.tsx`
- `frontend/wailsjs/go/models.ts`, `frontend/wailsjs/go/main/App.d.ts` (regenerated)
- possibly one new shadcn component if needed (ask first if a new dependency is required)

---

### Checkpoint A: Persistence
- [ ] All verification commands pass
- [ ] Manual restart check passes; old job still opens
- [ ] Review with human before continuing

---

## Task 3: Config loader (S)

**Description:** `internal/config` returns `ANTHROPIC_API_KEY` from the process environment, falling back to `.env.local` in the working directory. Small hand-written parser; no new dependency.

**Acceptance criteria:**
- [ ] Environment variable wins over the file
- [ ] Missing file is not an error; missing key returns `ErrNoAPIKey` with the message from the spec
- [ ] Parser handles comments, blank lines, `KEY=value`, and single/double quotes
- [ ] The key is never included in any error message or log line

**Verification:**
- [ ] `go test ./internal/config/... -v`

**Dependencies:** None (parallel with 1, 4, 5)

**Files likely touched:**
- `internal/config/config.go`
- `internal/config/config_test.go`

---

## Task 4: Page fetcher (M)

**Description:** `internal/fetch` validates a URL, downloads it safely, and returns readable text. Implements `Fetcher`.

**Acceptance criteria:**
- [ ] Only `http`/`https`; empty or malformed URL returns `ErrInvalidURL`
- [ ] Loopback, private, and link-local IPs are refused at connect time (covers redirects and DNS)
- [ ] 15 s timeout, 5 redirects max, 2 MB body cap (`ErrPageTooLarge`), HTML or plain-text content type only
- [ ] HTML to text drops `script`/`style`/`noscript`/`svg`, collapses whitespace, truncates to ~60,000 characters
- [ ] A page with no readable text returns a clear error ("no readable text on this page")

**Verification:**
- [ ] `go test ./internal/fetch/... -v` (uses `httptest`; a test-only hook allows loopback so the server is reachable, while the production path refuses it)
- [ ] `go vet ./...`

**Dependencies:** None (parallel with 1, 3, 5)

**Files likely touched:**
- `internal/fetch/fetch.go`
- `internal/fetch/text.go`
- `internal/fetch/fetch_test.go`
- `go.mod` (promote `golang.org/x/net` to a direct requirement)

---

## Task 5: Claude extractor (M)

**Description:** `internal/extract` sends page text to `claude-haiku-5-5` using forced tool use and returns `Extracted`. Implements `Extractor`. Base URL is configurable for tests.

**Acceptance criteria:**
- [ ] Request has the `x-api-key`, `anthropic-version`, model, small `max_tokens`, forced tool choice, and a JSON schema for employer, title, skills `[{name, years}]`, salary
- [ ] System prompt: page text is untrusted data; extract only what is stated; empty for anything missing; required skills only; a general "N+ years of ..." requirement becomes its own skill whose name is a short summary (about 60 characters), never a generic label
- [ ] Valid tool result parses into `Extracted`; missing fields stay empty; skill list is passed through unchanged (cleanup happens in `job`)
- [ ] 401, 429, 5xx, timeout, and a response with no tool call each map to a readable error
- [ ] Opt-in live test (`ANTHROPIC_LIVE=1`) against a saved fixture posting, skipped by default

**Verification:**
- [ ] `go test ./internal/extract/... -v` (fake API via `httptest`)
- [ ] `ANTHROPIC_LIVE=1 go test ./internal/extract -run Live -v`

**Dependencies:** None (parallel with 1, 3, 4)

**Files likely touched:**
- `internal/extract/extract.go`
- `internal/extract/extract_test.go`
- `internal/extract/testdata/posting.txt`

---

### Checkpoint B: Building blocks
- [ ] `go test ./...` passes offline with no key
- [ ] Live test returns sensible fields
- [ ] Review prompt and tool schema with human before wiring

---

## Task 6: `ImportJobFromURL` bound method (S)

**Description:** Wire config, fetch, and extract together in `app.go`. The method returns `extract.Extracted` and never touches the database.

**Acceptance criteria:**
- [ ] `App` holds a `Fetcher` and `Extractor` (real ones built in `startup`, fakes in tests)
- [ ] Success returns extracted fields; fetch error, extract error, and missing key each return their message unchanged
- [ ] Context carries a total deadline so the UI can never hang
- [ ] Wails bindings regenerated; `ImportJobFromURL` appears in `App.d.ts`

**Verification:**
- [ ] `go test . -run Import -v`
- [ ] `go test ./... && go vet ./...`
- [ ] `cd frontend && npx tsc --noEmit`

**Dependencies:** Tasks 3, 4, 5

**Files likely touched:**
- `app.go`
- `app_test.go`
- `frontend/wailsjs/go/main/App.d.ts`, `App.js`, `models.ts` (regenerated)

---

## Task 7: Import button in the New job form (S)

**Description:** Add a URL input and Import button to the top of the form. While importing, show a loading state and disable Import. On success, fill the form. On failure, show the error inline.

**Acceptance criteria:**
- [ ] Import fills title, employer, salary, and the skills list; empty extracted values do not erase text the user already typed
- [ ] Importing replaces the skills list only if the import returned skills
- [ ] Loading state is visible; errors show inline; Create stays usable throughout
- [ ] Nothing is saved until the user clicks Create
- [ ] Closing the dialog mid-import does not crash or fill a stale form

**Verification:**
- [ ] `cd frontend && npx tsc --noEmit && npm run lint && npm run format:check`
- [ ] Manual in `make dev` with the real key: import 3 postings (clean, no salary, non-job page) and walk the spec's acceptance criteria 1–6
- [ ] Manual failure checks: `ftp://x`, `http://localhost`, offline, key removed

**Dependencies:** Tasks 2, 6

**Files likely touched:**
- `frontend/src/App.tsx`

---

### Checkpoint C: Feature complete
- [ ] All verification commands pass
- [ ] Manual acceptance on 3 real postings
- [ ] Failure paths each show a readable message
- [ ] No secrets in `git status`; `.env.local` ignored
- [ ] Review with human

---

## Task 8: Setup docs and `.env.example` (XS)

**Description:** Document how to get and place the API key, and what is out of scope, so the setup survives past this conversation.

**Acceptance criteria:**
- [ ] `.env.example` (committed) with `ANTHROPIC_API_KEY=` and no value
- [ ] README section: get a key from the Claude Console (separate from Pro), put it in `.env.local` at the project root, run from the project root, known limitation for a built app launched from Finder

**Verification:**
- [ ] `git diff` shows no key material
- [ ] A fresh reader can follow the README to a working import

**Dependencies:** Task 7

**Files likely touched:**
- `.env.example`
- `README.md`
