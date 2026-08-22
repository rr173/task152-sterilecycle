package demo

import (
	"context"
	"sterilecycle/internal/service"
	"sterilecycle/internal/store"
	"path/filepath"
	"testing"
)

func TestSeedIsIdempotent(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "demo.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := service.New(db)
	first, err := Seed(context.Background(), svc)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Seed(context.Background(), svc)
	if err != nil {
		t.Fatal(err)
	}
	if first.BatchID != second.BatchID {
		t.Fatal("seed created a second batch")
	}
}
