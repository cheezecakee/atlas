package memory

import (
	"context"
	"maps"
	"slices"
	"strings"

	ex "github.com/cheezecakee/atlas/internal/core/domain/exercise"
	"github.com/cheezecakee/atlas/internal/core/ports"
)

type ExerciseAliasReader struct {
	store *Store
}

func newExerciseAliasReader(store *Store) *ExerciseAliasReader {
	return &ExerciseAliasReader{store: store}
}

func (r *ExerciseAliasReader) GetByName(ctx context.Context, name string, languageCode ex.LanguageCode) (ex.Alias, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	if alias, exists := r.store.exerciseStore.alias.aliases[aliasKey{name, languageCode}]; exists {
		return alias, nil
	}

	return ex.Alias{}, ports.ErrExerciseAliasNotFound
}

func (r *ExerciseAliasReader) GetByExerciseID(ctx context.Context, exerciseID int) ([]ex.Alias, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	aliasesAll := slices.Collect(maps.Values(r.store.exerciseStore.alias.aliases))
	slices.SortFunc(aliasesAll, func(a, b ex.Alias) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})

	aliases := []ex.Alias{}

	for _, alias := range aliasesAll {
		if alias.ExerciseID == exerciseID {
			aliases = append(aliases, alias)
		}
	}

	return aliases, nil
}
