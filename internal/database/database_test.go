package database

import (
	"path/filepath"
	"testing"
)

type thing struct {
	ID   uint
	Name string
}

func TestOpenCreatesAndPersists(t *testing.T) {
	p := filepath.Join(t.TempDir(), "t.db")
	db, err := Open(p, &thing{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&thing{Name: "a"}).Error; err != nil {
		t.Fatal(err)
	}
	var n int64
	db.Model(&thing{}).Count(&n)
	if n != 1 {
		t.Fatalf("got %d rows", n)
	}
}
