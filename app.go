package main

import (
	"context"
	"fmt"

	"github.com/injob/app/internal/database"
	"gorm.io/gorm"
)

// App struct
type App struct {
	ctx context.Context
	db  *gorm.DB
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
	a.db, err = database.Open(path) // pass models here to AutoMigrate
	if err != nil {
		panic(err)
	}
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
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
