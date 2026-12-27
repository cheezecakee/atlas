package memory

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strings"

	ex "github.com/cheezecakee/atlas/internal/core/domain/exercise"
	"github.com/cheezecakee/atlas/internal/core/ports"
)

type ExerciseReader struct {
	store *Store
}

func newExerciseReader(store *Store) *ExerciseReader {
	return &ExerciseReader{store: store}
}

func (r *ExerciseReader) GetByID(ctx context.Context, id int) (ex.Exercise, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	if exercise, exists := r.store.exerciseStore.exercises[id]; exists {
		return exercise, nil
	}

	return ex.Exercise{}, ports.ErrExerciseNotFound
}

func (r *ExerciseReader) GetByName(ctx context.Context, name string) (ex.Exercise, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	exercisesAll := slices.Collect(maps.Values(r.store.exerciseStore.exercises))

	name = strings.ToLower(strings.TrimSpace(name))

	for _, exercise := range exercisesAll {
		if exercise.Name == name {
			return exercise, nil
		}
	}

	return ex.Exercise{}, ports.ErrExerciseNotFound
}

func (r *ExerciseReader) GetAll(ctx context.Context) ([]ex.Exercise, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	exercises := slices.Collect(maps.Values(r.store.exerciseStore.exercises))
	slices.SortFunc(exercises, func(a, b ex.Exercise) int {
		return cmp.Compare(*a.ID, *b.ID)
	})

	return exercises, nil
}
