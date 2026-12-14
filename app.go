package main

import (
	"context"
	"time"

	"github.com/injob/app/internal/config"
	"github.com/injob/app/internal/database"
	"github.com/injob/app/internal/extract"
	"github.com/injob/app/internal/fetch"
	"github.com/injob/app/internal/job"
	"gorm.io/gorm"
)

// importTimeout bounds a whole import (download plus Claude) so the UI cannot hang.
const importTimeout = 60 * time.Second

// App struct
type App struct {
	ctx  context.Context
	db   *gorm.DB
	jobs *job.Service

	fetcher   fetch.Fetcher
	extractor extract.Extractor // nil means build one from the API key on demand
	configDir string            // where .env.local lives; empty means the working directory
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	path, err := database.Path()
	if err != nil {
		panic(err)
	}
	a.db, err = database.Open(path, &job.Job{}, &job.JobSkill{}, &job.InterviewStep{})
	if err != nil {
		panic(err)
	}
	a.jobs = job.NewService(a.db)
	a.fetcher = fetch.New()
}

// CreateJob stores a new active job.
func (a *App) CreateJob(in job.CreateInput) (job.Job, error) { return a.jobs.Create(in) }

// ListJobs returns jobs whose employer name matches query, newest first.
func (a *App) ListJobs(query string) ([]job.Job, error) { return a.jobs.List(query) }

// ArchiveJob turns a job from active to inactive.
func (a *App) ArchiveJob(id uint) (job.Job, error) { return a.jobs.Archive(id) }

// SetInterviewStepDone ticks or unticks an interview step and returns its job.
func (a *App) SetInterviewStepDone(stepID uint, done bool) (job.Job, error) {
	return a.jobs.SetStepDone(stepID, done)
}

// AddInterviewStep appends an interview step to a job and returns the job.
func (a *App) AddInterviewStep(jobID uint, in job.StepInput) (job.Job, error) {
	return a.jobs.AddStep(jobID, in)
}

// UpdateInterviewStep changes an interview step's name and details and returns its job.
func (a *App) UpdateInterviewStep(stepID uint, in job.StepInput) (job.Job, error) {
	return a.jobs.UpdateStep(stepID, in)
}

// DeleteInterviewStep removes an interview step and returns its job.
func (a *App) DeleteInterviewStep(stepID uint) (job.Job, error) {
	return a.jobs.DeleteStep(stepID)
}

// ImportJobFromURL downloads the page at url and asks Claude to read the job
// details from it. It only returns them for the form to pre-fill; nothing is
// saved. Errors are user-readable and pass through unchanged.
func (a *App) ImportJobFromURL(url string) (extract.Extracted, error) {
	// Resolve the key first so a missing key fails before any download.
	ex := a.extractor
	if ex == nil {
		key, err := config.APIKey(a.configDir)
		if err != nil {
			return extract.Extracted{}, err
		}
		ex = extract.New(key)
	}
	base := a.ctx
	if base == nil {
		base = context.Background()
	}
	ctx, cancel := context.WithTimeout(base, importTimeout)
	defer cancel()

	text, err := a.fetcher.Text(ctx, url)
	if err != nil {
		return extract.Extracted{}, err
	}
	return ex.Job(ctx, text)
}

// shutdown closes the database cleanly.
func (a *App) shutdown(ctx context.Context) {
	if a.db == nil {
		return
	}
	if sqlDB, err := a.db.DB(); err == nil {
		_ = sqlDB.Close()
	}
}
