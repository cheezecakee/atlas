package memory

import (
	"context"

	"github.com/cheezecakee/logr"

	ex "github.com/cheezecakee/atlas/internal/core/domain/exercise"
)

type ExerciseMuscleWriter struct {
	store *Store
}

func newExerciseMuscleWriter(store *Store) *ExerciseMuscleWriter {
	return &ExerciseMuscleWriter{store: store}
}

func (w *ExerciseMuscleWriter) Add(ctx context.Context, muscles []ex.ExerciseMuscle) ([]ex.ExerciseMuscle, error) {
	w.store.mu.Lock()
	defer w.store.mu.Unlock()

	for i := range muscles {
		w.store.exerciseStore.muscle.lastID++

		lastID := w.store.exerciseStore.muscle.lastID

		muscles[i].ID = &lastID

		w.store.exerciseStore.muscle.muscles[*muscles[i].ID] = muscles[i]
	}

	logr.Get().Infof("Created %d muscles!", len(muscles))

	return muscles, nil
}

func (w *ExerciseMuscleWriter) Delete(ctx context.Context, ids []int) error {
	w.store.mu.Lock()
	defer w.store.mu.Unlock()

	if len(ids) == 0 {
		return nil
	}

	for _, id := range ids {
		if _, exists := w.store.exerciseStore.muscle.muscles[id]; exists {
			delete(w.store.exerciseStore.muscle.muscles, id)
		}
	}

	logr.Get().Info("Deleted exercise muscles!")
	return nil
}
