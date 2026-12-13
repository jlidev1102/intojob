package job

import (
	"path/filepath"
	"testing"

	"github.com/injob/app/internal/database"
)

func newService(t *testing.T) *Service {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "t.db"), &Job{})
	if err != nil {
		t.Fatal(err)
	}
	return NewService(db)
}

func TestCreateValidatesAndDefaultsActive(t *testing.T) {
	s := newService(t)
	if _, err := s.Create(CreateInput{Employer: "Acme"}); err != ErrTitleRequired {
		t.Fatalf("got %v", err)
	}
	if _, err := s.Create(CreateInput{Title: "Dev", Employer: "  "}); err != ErrEmployerRequired {
		t.Fatalf("got %v", err)
	}
	j, err := s.Create(CreateInput{Title: " Dev ", Employer: " Acme "})
	if err != nil {
		t.Fatal(err)
	}
	if j.Status != StatusActive || j.Title != "Dev" || j.Employer != "Acme" || j.CreatedAt.IsZero() {
		t.Fatalf("unexpected job %+v", j)
	}
}

func TestArchive(t *testing.T) {
	s := newService(t)
	j, _ := s.Create(CreateInput{Title: "Dev", Employer: "Acme"})
	got, err := s.Archive(j.ID)
	if err != nil || got.Status != StatusInactive {
		t.Fatalf("got %+v, %v", got, err)
	}
	if _, err := s.Archive(j.ID); err != nil { // idempotent
		t.Fatal(err)
	}
	if _, err := s.Archive(999); err != ErrNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestListSearchesEmployer(t *testing.T) {
	s := newService(t)
	s.Create(CreateInput{Title: "A", Employer: "Acme Corp"})
	s.Create(CreateInput{Title: "B", Employer: "Globex"})
	s.Create(CreateInput{Title: "C", Employer: "100%_Real"})

	all, _ := s.List("")
	if len(all) != 3 || all[0].Title != "C" {
		t.Fatalf("expected 3 newest-first, got %+v", all)
	}
	got, _ := s.List("ACME")
	if len(got) != 1 || got[0].Employer != "Acme Corp" {
		t.Fatalf("got %+v", got)
	}
	if got, _ := s.List("%"); len(got) != 1 { // wildcard is literal
		t.Fatalf("got %+v", got)
	}
}
