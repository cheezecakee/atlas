package memory

import (
	"context"
	"maps"
	"slices"
	"strings"

	"github.com/cheezecakee/logr"

	ex "github.com/cheezecakee/atlas/internal/core/domain/exercise"
	"github.com/cheezecakee/atlas/internal/core/ports"
)

type ExerciseAliasWriter struct {
	store *Store
}

func newExerciseAliasWriter(store *Store) *ExerciseAliasWriter {
	return &ExerciseAliasWriter{store: store}
}

func (w *ExerciseAliasWriter) Add(ctx context.Context, aliases []ex.Alias) ([]ex.Alias, error) {
	w.store.mu.Lock()
	defer w.store.mu.Unlock()

	for _, alias := range aliases {
		w.store.exerciseStore.alias.aliases[*newAliasKey(alias.Name, alias.LanguageCode)] = alias
	}

	logr.Get().Infof("Created %d aliases!", len(aliases))
	return aliases, nil
}

func (w *ExerciseAliasWriter) Delete(ctx context.Context, name string, languageCode ex.LanguageCode) error {
	w.store.mu.Lock()
	defer w.store.mu.Unlock()

	key := aliasKey{name, languageCode}

	if _, exists := w.store.exerciseStore.alias.aliases[key]; exists {
		delete(w.store.exerciseStore.alias.aliases, key)
		logr.Get().Info("Deleted aliases!")
		return nil
	}

	return ports.ErrExerciseAliasNotFound
}

func (w *ExerciseAliasWriter) DeleteAll(ctx context.Context, exerciseID int) error {
	w.store.mu.Lock()
	defer w.store.mu.Unlock()

	aliasesAll := slices.Collect(maps.Values(w.store.exerciseStore.alias.aliases))
	slices.SortFunc(aliasesAll, func(a, b ex.Alias) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})

	for _, alias := range aliasesAll {
		if alias.ExerciseID == exerciseID {
			delete(w.store.exerciseStore.alias.aliases, aliasKey{alias.Name, alias.LanguageCode})
		}
	}

	logr.Get().Info("Deleted aliases!")
	return nil
}
