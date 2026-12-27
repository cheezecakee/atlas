package memory

import (
	"context"

	"github.com/cheezecakee/logr"

	ex "github.com/cheezecakee/atlas/internal/core/domain/exercise"
	"github.com/cheezecakee/atlas/internal/core/ports"
)

type ExerciseWriter struct {
	store *Store
}

func newExerciseWriter(store *Store) *ExerciseWriter {
	return &ExerciseWriter{store: store}
}

func (w *ExerciseWriter) Add(ctx context.Context, exercise ex.Exercise) (ex.Exercise, error) {
	w.store.mu.Lock()
	defer w.store.mu.Unlock()

	w.store.exerciseStore.lastID++
	lastID := w.store.exerciseStore.lastID

	exercise.ID = &lastID

	w.store.exerciseStore.exercises[lastID] = exercise

	logr.Get().Info("Exercise created!")

	return exercise, nil
}

func (w *ExerciseWriter) Update(ctx context.Context, exercise ex.Exercise) (ex.Exercise, error) {
	w.store.mu.Lock()
	defer w.store.mu.Unlock()

	if exercise.ID == nil {
		return ex.Exercise{}, ports.ErrExerciseNotFound
	}

	if _, exists := w.store.exerciseStore.exercises[*exercise.ID]; !exists {
		return ex.Exercise{}, ports.ErrExerciseNotFound
	}

	// update all rows
	w.store.exerciseStore.exercises[*exercise.ID] = exercise

	logr.Get().Info("Exercise updated!")

	return exercise, nil
}

func (w *ExerciseWriter) Delete(ctx context.Context, id int) error {
	w.store.mu.Lock()
	defer w.store.mu.Unlock()

	if _, exists := w.store.exerciseStore.exercises[id]; exists {
		delete(w.store.exerciseStore.exercises, id)

		logr.Get().Info("Exercise deleted!")
		return nil
	}
	return ports.ErrExerciseNotFound
}
