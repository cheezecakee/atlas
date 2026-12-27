package memory

import (
	"cmp"
	"context"
	"maps"
	"slices"

	ex "github.com/cheezecakee/atlas/internal/core/domain/exercise"
	"github.com/cheezecakee/atlas/internal/core/ports"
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

	if muscle, exists := r.store.exerciseStore.muscle.muscles[id]; exists {
		return muscle, nil
	}

	return ex.ExerciseMuscle{}, ports.ErrExerciseMuscleNotFound
}

func (r *ExerciseMuscleReader) GetByExerciseID(ctx context.Context, exerciseID int) ([]ex.ExerciseMuscle, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	musclesAll := slices.Collect(maps.Values(r.store.exerciseStore.muscle.muscles))
	slices.SortFunc(musclesAll, func(a, b ex.ExerciseMuscle) int {
		return cmp.Compare(*a.ID, *b.ID)
	})

	muscles := []ex.ExerciseMuscle{}

	for _, muscle := range musclesAll {
		if muscle.ExerciseID == exerciseID {
			muscles = append(muscles, muscle)
		}
	}

	return muscles, nil
}

func (r *ExerciseMuscleReader) GetByMuscleID(ctx context.Context, muscleID int) ([]ex.ExerciseMuscle, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	musclesAll := slices.Collect(maps.Values(r.store.exerciseStore.muscle.muscles))
	slices.SortFunc(musclesAll, func(a, b ex.ExerciseMuscle) int {
		return cmp.Compare(*a.ID, *b.ID)
	})

	muscles := []ex.ExerciseMuscle{}

	for _, muscle := range musclesAll {
		if muscle.MuscleID == muscleID {
			muscles = append(muscles, muscle)
		}
	}

	return muscles, nil
}
