package memory

import (
	"context"

	"github.com/cheezecakee/logr"

	v "github.com/cheezecakee/atlas/internal/core/domain/view"
	"github.com/cheezecakee/atlas/internal/core/ports"
)

type ViewWriter struct {
	store *Store
}

func newViewWriter(store *Store) *ViewWriter {
	return &ViewWriter{store: store}
}

func (w *ViewWriter) Add(ctx context.Context, view v.View) (v.View, error) {
	w.store.mu.Lock()
	defer w.store.mu.Unlock()

	w.store.viewStore.exercises[view.ID] = view

	logr.Get().Info("Exercise view created!")
	return view, nil
}

func (w *ViewWriter) Update(ctx context.Context, view v.View) (v.View, error) {
	w.store.mu.Lock()
	defer w.store.mu.Unlock()

	if _, exists := w.store.viewStore.exercises[view.ID]; exists {
		w.store.viewStore.exercises[view.ID] = view
		logr.Get().Info("Exercise view updated!")
		return view, nil
	}

	return v.View{}, ports.ErrExerciseNotFound
}

func (w *ViewWriter) Delete(ctx context.Context, id int) error {
	w.store.mu.Lock()
	defer w.store.mu.Unlock()

	if _, exists := w.store.viewStore.exercises[id]; exists {
		delete(w.store.viewStore.exercises, id)
		logr.Get().Info("Exercise view deleted!")
		return nil
	}

	return ports.ErrExerciseNotFound
}
