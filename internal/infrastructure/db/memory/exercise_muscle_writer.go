package memory

import (
	"context"

	"github.com/cheezecakee/logr"

	"github.com/fitrkr/atlas/internal/core/domain/exercise"
)

type ExerciseMuscleWriter struct {
	store *Store
}

func newExerciseMuscleWriter(store *Store) *ExerciseMuscleWriter {
	return &ExerciseMuscleWriter{store: store}
}

func (w *ExerciseMuscleWriter) Add(ctx context.Context, muscles []exercise.ExerciseMuscle) error {
	w.store.mu.Lock()
	defer w.store.mu.Unlock()

	logr.Get().Infof("Created %d muscles!", len(muscles))
	return nil
}

func (w *ExerciseMuscleWriter) Delete(ctx context.Context, ids []int) error {
	w.store.mu.Lock()
	defer w.store.mu.Unlock()

	if len(ids) == 0 {
		return nil
	}

	logr.Get().Infof("Deleted %d muscles!")
	return nil
}
