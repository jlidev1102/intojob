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
