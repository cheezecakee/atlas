package memory

import (
	"context"

	"github.com/cheezecakee/logr"

	"github.com/fitrkr/atlas/internal/core/domain/exercise"
)

type ExerciseAliasWriter struct {
	store *Store
}

func newExerciseAliasWriter(store *Store) *ExerciseAliasWriter {
	return &ExerciseAliasWriter{store: store}
}

func (w *ExerciseAliasWriter) Add(ctx context.Context, aliases []exercise.Alias) error {
	w.store.mu.Lock()
	defer w.store.mu.Unlock()

	logr.Get().Infof("Created %d aliases!", len(aliases))
	return nil
}

func (w *ExerciseAliasWriter) Delete(ctx context.Context, ids []int) error {
	w.store.mu.Lock()
	defer w.store.mu.Unlock()
	if len(ids) == 0 {
		return nil
	}

	logr.Get().Infof("Deleted %d aliases!")
	return nil
}
