package memory

import (
	"context"

	"github.com/fitrkr/atlas/internal/core/domain/exercise"
	ex "github.com/fitrkr/atlas/internal/core/domain/exercise"
)

type ExerciseAliasReader struct {
	store *Store
}

func newExerciseAliasReader(store *Store) *ExerciseAliasReader {
	return &ExerciseAliasReader{store: store}
}

func (r *ExerciseAliasReader) GetByID(ctx context.Context, id int) (ex.Alias, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	return &row, nil
}

func (r *ExerciseAliasReader) GetByName(ctx context.Context, name string) (ex.Alias, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	var row exercise.Alias
	return &row, nil
}

func (r *ExerciseAliasReader) GetByExerciseID(ctx context.Context, exerciseID int) ([]ex.Alias, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	return aliases, nil
}
