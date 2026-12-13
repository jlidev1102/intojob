package main

import (
	"context"

	"github.com/injob/app/internal/database"
	"github.com/injob/app/internal/job"
	"gorm.io/gorm"
)

// App struct
type App struct {
	ctx  context.Context
	db   *gorm.DB
	jobs *job.Service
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
	a.db, err = database.Open(path, &job.Job{}, &job.JobSkill{})
	if err != nil {
		panic(err)
	}
	a.jobs = job.NewService(a.db)
}

// CreateJob stores a new active job.
func (a *App) CreateJob(in job.CreateInput) (job.Job, error) { return a.jobs.Create(in) }

// ListJobs returns jobs whose employer name matches query, newest first.
func (a *App) ListJobs(query string) ([]job.Job, error) { return a.jobs.List(query) }

// ArchiveJob turns a job from active to inactive.
func (a *App) ArchiveJob(id uint) (job.Job, error) { return a.jobs.Archive(id) }

// shutdown closes the database cleanly.
func (a *App) shutdown(ctx context.Context) {
	if a.db == nil {
		return
	}
	if sqlDB, err := a.db.DB(); err == nil {
		_ = sqlDB.Close()
	}
}
