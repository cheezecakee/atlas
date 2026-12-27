package memory

import (
	"context"

	"github.com/cheezecakee/logr"

	m "github.com/cheezecakee/atlas/internal/core/domain/muscle"
	"github.com/cheezecakee/atlas/internal/core/ports"
)

type MuscleWriter struct {
	store *Store
}

func newMuscleWriter(store *Store) *MuscleWriter {
	return &MuscleWriter{store: store}
}

func (w *MuscleWriter) Add(ctx context.Context, muscle m.Muscle) (m.Muscle, error) {
	w.store.mu.Lock()
	defer w.store.mu.Unlock()

	w.store.muscleStore.lastID++
	lastID := w.store.muscleStore.lastID

	muscle.ID = &lastID

	w.store.muscleStore.muscles[lastID] = muscle

	logr.Get().Info("Muscle created!")
	return muscle, nil
}

func (w *MuscleWriter) Update(ctx context.Context, muscle m.Muscle) (m.Muscle, error) {
	w.store.mu.Lock()
	defer w.store.mu.Unlock()

	if muscle.ID == nil {
		return m.Muscle{}, ports.ErrMuscleNotFound
	}

	if _, exists := w.store.muscleStore.muscles[*muscle.ID]; !exists {
		return muscle, ports.ErrMuscleNotFound
	}

	// update all rows
	w.store.muscleStore.muscles[*muscle.ID] = muscle

	logr.Get().Info("Muscle updated!")
	return muscle, nil
}

func (w *MuscleWriter) Delete(ctx context.Context, id int) error {
	w.store.mu.Lock()
	defer w.store.mu.Unlock()

	if _, exists := w.store.muscleStore.muscles[id]; exists {
		delete(w.store.muscleStore.muscles, id)
		logr.Get().Info("Muscle deleted!")
		return nil
	}

	return ports.ErrMuscleNotFound
}
