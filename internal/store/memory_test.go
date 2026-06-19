package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"urlwatch/internal/domain"
)

func TestMemoryStoreSaveAndGet(t *testing.T) {
	store := NewMemoryStore()
	batch := domain.Batch{
		ID:        "b_test",
		CreatedAt: time.Unix(0, 0),
		Summary:   domain.Summary{Total: 1, Up: 1},
		Results:   []domain.CheckResult{{URL: "https://go.dev", OK: true}},
	}

	if err := store.Save(context.Background(), batch); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	got, err := store.Get(context.Background(), batch.ID)
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if got.ID != batch.ID || got.Summary.Total != 1 {
		t.Fatalf("unexpected batch: %+v", got)
	}
}

func TestMemoryStoreNotFound(t *testing.T) {
	store := NewMemoryStore()

	_, err := store.Get(context.Background(), "b_missing")
	if !errors.Is(err, domain.ErrBatchNotFound) {
		t.Fatalf("expected ErrBatchNotFound, got %v", err)
	}
}
