package store

import (
	"context"
	"fmt"
	"sync"

	"urlwatch/internal/domain"
)

type MemoryStore struct {
	mu      sync.RWMutex
	batches map[string]domain.Batch
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{batches: make(map[string]domain.Batch)}
}

func (s *MemoryStore) Save(ctx context.Context, b domain.Batch) error {
	select {
	case <-ctx.Done():
		return fmt.Errorf("save batch: %w", ctx.Err())
	default:
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.batches[b.ID] = b
	return nil
}

func (s *MemoryStore) Get(ctx context.Context, id string) (domain.Batch, error) {
	select {
	case <-ctx.Done():
		return domain.Batch{}, fmt.Errorf("get batch: %w", ctx.Err())
	default:
	}

	s.mu.RLock()
	defer s.mu.RUnlock()
	batch, ok := s.batches[id]
	if !ok {
		return domain.Batch{}, domain.ErrBatchNotFound
	}
	return batch, nil
}
