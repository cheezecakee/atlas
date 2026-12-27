package memory

import (
	"cmp"
	"context"
	"maps"
	"slices"

	v "github.com/cheezecakee/atlas/internal/core/domain/view"
	"github.com/cheezecakee/atlas/internal/core/ports"
)

type ViewReader struct {
	store *Store
}

func newViewReader(store *Store) *ViewReader {
	return &ViewReader{store: store}
}

func (r *ViewReader) GetByID(ctx context.Context, exerciseID int) (v.View, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	if exercise, exists := r.store.viewStore.exercises[exerciseID]; exists {
		return exercise, nil
	}
	return v.View{}, ports.ErrExerciseNotFound
}

func (r *ViewReader) GetAll(ctx context.Context) ([]v.View, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	exercises := slices.Collect(maps.Values(r.store.viewStore.exercises))
	slices.SortFunc(exercises, func(a, b v.View) int {
		return cmp.Compare(a.ID, b.ID)
	})

	return exercises, nil
}
