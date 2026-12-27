package memory

import (
	"cmp"
	"context"
	"maps"
	"slices"

	m "github.com/cheezecakee/atlas/internal/core/domain/muscle"
	"github.com/cheezecakee/atlas/internal/core/ports"
)

type MuscleReader struct {
	store *Store
}

func newMuscleReader(store *Store) *MuscleReader {
	return &MuscleReader{store: store}
}

func (r *MuscleReader) GetByID(ctx context.Context, id int) (m.Muscle, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	if muscle, exists := r.store.muscleStore.muscles[id]; exists {
		return muscle, nil
	}

	return m.Muscle{}, ports.ErrMuscleNotFound
}

func (r *MuscleReader) GetAll(ctx context.Context) ([]m.Muscle, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	muscles := slices.Collect(maps.Values(r.store.muscleStore.muscles))
	slices.SortFunc(muscles, func(a, b m.Muscle) int {
		return cmp.Compare(*a.ID, *b.ID)
	})

	return muscles, nil
}

func (r *MuscleReader) GetByGroupType(ctx context.Context, muscleGroup m.MuscleGroup) ([]m.Muscle, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	musclesAll := slices.Collect(maps.Values(r.store.muscleStore.muscles))
	slices.SortFunc(musclesAll, func(a, b m.Muscle) int {
		return cmp.Compare(*a.ID, *b.ID)
	})

	muscles := []m.Muscle{}

	for _, muscle := range musclesAll {
		if muscle.Group == muscleGroup {
			muscles = append(muscles, muscle)
		}
	}

	return muscles, nil
}
