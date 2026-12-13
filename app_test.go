package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/injob/app/internal/config"
	"github.com/injob/app/internal/extract"
)

type fakeFetcher struct {
	text string
	err  error
	url  string
}

func (f *fakeFetcher) Text(_ context.Context, u string) (string, error) {
	f.url = u
	return f.text, f.err
}

type fakeExtractor struct {
	out         extract.Extracted
	err         error
	page        string
	hadDeadline bool
	called      bool
}

func (f *fakeExtractor) Job(ctx context.Context, page string) (extract.Extracted, error) {
	f.called = true
	f.page = page
	_, f.hadDeadline = ctx.Deadline()
	return f.out, f.err
}

func newTestApp(f *fakeFetcher, e *fakeExtractor) *App {
	// An injected extractor means the real key is never looked up or used.
	return &App{fetcher: f, extractor: e}
}

func TestImportSuccess(t *testing.T) {
	f := &fakeFetcher{text: "page text"}
	e := &fakeExtractor{out: extract.Extracted{Employer: "Acme", Title: "Dev"}}
	got, err := newTestApp(f, e).ImportJobFromURL(" https://example.com/job ")
	if err != nil || got.Employer != "Acme" || got.Title != "Dev" {
		t.Fatalf("got %+v, %v", got, err)
	}
	if f.url != " https://example.com/job " { // the fetcher does its own trimming
		t.Fatalf("fetcher got %q", f.url)
	}
	if e.page != "page text" {
		t.Fatalf("extractor got %q", e.page)
	}
	if !e.hadDeadline {
		t.Fatal("extractor context must carry a deadline")
	}
}

func TestImportFetchErrorPassesThroughAndSkipsExtractor(t *testing.T) {
	boom := errors.New("the page returned HTTP 404")
	e := &fakeExtractor{}
	_, err := newTestApp(&fakeFetcher{err: boom}, e).ImportJobFromURL("https://example.com")
	if !errors.Is(err, boom) || e.called {
		t.Fatalf("err=%v extractorCalled=%v", err, e.called)
	}
}

func TestImportExtractErrorPassesThrough(t *testing.T) {
	boom := errors.New("Claude API rate limit reached")
	_, err := newTestApp(&fakeFetcher{text: "x"}, &fakeExtractor{err: boom}).ImportJobFromURL("https://example.com")
	if !errors.Is(err, boom) {
		t.Fatalf("got %v", err)
	}
}

func TestImportWithoutKeyFailsBeforeDownloading(t *testing.T) {
	t.Setenv(config.KeyName, "")
	f := &fakeFetcher{text: "x"}
	a := &App{fetcher: f, configDir: t.TempDir()} // no extractor, no .env.local
	_, err := a.ImportJobFromURL("https://example.com")
	if !errors.Is(err, config.ErrNoAPIKey) || f.url != "" {
		t.Fatalf("err=%v fetched=%q", err, f.url)
	}
}

func TestImportReadsKeyFromDotEnvLocal(t *testing.T) {
	t.Setenv(config.KeyName, "")
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env.local"), []byte(config.KeyName+"=test-key\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := &App{fetcher: &fakeFetcher{err: errors.New("stop here")}, configDir: dir}
	// The key resolves, so we reach the fetcher instead of ErrNoAPIKey.
	if _, err := a.ImportJobFromURL("https://example.com"); errors.Is(err, config.ErrNoAPIKey) {
		t.Fatalf("key in .env.local was not found: %v", err)
	}
}

func TestImportHasOverallDeadline(t *testing.T) {
	if importTimeout <= 0 || importTimeout > 2*time.Minute {
		t.Fatalf("importTimeout = %v", importTimeout)
	}
}
