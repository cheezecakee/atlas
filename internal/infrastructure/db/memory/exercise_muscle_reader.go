package memory

import (
	"context"

	ex "github.com/fitrkr/atlas/internal/core/domain/exercise"
)

type ExerciseMuscleReader struct {
	store *Store
}

func newExerciseMuscleReader(store *Store) *ExerciseMuscleReader {
	return &ExerciseMuscleReader{store: store}
}

func (r *ExerciseMuscleReader) GetByID(ctx context.Context, id int) (ex.ExerciseMuscle, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	return ex.ExerciseMuscle{}, nil
}

func (r *ExerciseMuscleReader) GetByExerciseID(ctx context.Context, exerciseID int) ([]ex.ExerciseMuscle, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	return []ex.ExerciseMuscle{}, nil
}
