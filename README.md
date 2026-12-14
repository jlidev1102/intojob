# injob

An agentic job seeker: reads a job description, tailors your resume/CV to it, and tracks
progress of each opportunity (applied, interview rounds, offers). It **never applies for you** —
it only prepares documents.

A desktop app built with Wails v2 (Go backend + React/TypeScript frontend). See `WAILS_README.md` for template notes.

Data lives in an embedded SQLite database (`injob.db` in the OS user config dir, e.g. `~/Library/Application Support/injob/` on macOS). It's created on first launch, so users install nothing besides the app.

## Run

```bash
make dev    # wails dev (needs the wails CLI: go install github.com/wailsapp/wails/v2/cmd/wails@latest)
make build  # production build
```

## Interview steps

Each job has an ordered list of interview steps (up to 10), each with a name and optional details. Add them in the **New job** dialog, or on the job's detail page, where you can also tick steps off in any order, edit them, add more and delete them. The detail page shows how many are done. Import fills the list for you when the posting describes its interview process.

## Import a job from a URL

In the **New job** dialog, paste a job posting URL and click **Import**. The app downloads the page, asks Claude to read it, and pre-fills employer, title, salary, required skills (with years of experience) and, when the posting describes its interview process, the interview steps (a name and every stated detail for each). Review and edit, then click **Create**. Nothing is saved until you do. Anything the posting doesn't state is left blank.

### Set up the API key

Import calls the Claude API, which is a separate product from a Claude Pro subscription and is billed pay-as-you-go. Reading one posting with the small `claude-haiku-5-5` model costs a fraction of a cent.

1. Sign in to the Claude Console (console.anthropic.com), add a payment method or prepaid credit, and create an API key. The key is shown only once.
2. Copy `.env.example` to `.env.local` in the project root and paste the key after `ANTHROPIC_API_KEY=`. You can set the `ANTHROPIC_API_KEY` environment variable instead, and it takes priority.
3. Start the app from the project root with `make dev`. The key is read each time you import, so adding it later doesn't need a restart.

`.env.local` is git-ignored. Never commit it.

### Limitations

- **Run from the project root.** The key file is looked up in the working directory. A built app launched from Finder won't find it; use the environment variable until this is handled.
- **No login, no JavaScript rendering.** The app reads the page as downloaded, plus the job data many sites embed for search engines (this is why Ashby links work). Pages that need a login or build everything with JavaScript and embed no such data (many LinkedIn and Indeed postings) usually return no readable text.
- **Local addresses are blocked.** `localhost` and private-network URLs are refused on purpose.
- **Review the result.** The model can misread a page, so check the fields before saving.

### Tests

`go test ./...` runs offline and never calls the API. To run one real call against a saved posting (costs a fraction of a cent): `ANTHROPIC_LIVE=1 go test ./internal/extract -run Live -v` (this also checks that a posting with an interview-process section returns its steps and one without returns none)
