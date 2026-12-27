package memory

import (
	"sync"

	"github.com/cheezecakee/atlas/internal/core/domain/exercise"
	"github.com/cheezecakee/atlas/internal/core/domain/muscle"
	"github.com/cheezecakee/atlas/internal/core/domain/view"
	"github.com/cheezecakee/atlas/internal/core/ports"
)

type MuscleStore struct {
	lastID  int
	muscles map[int]muscle.Muscle
}

type aliasKey struct {
	name         string
	languageCode exercise.LanguageCode
}

func newAliasKey(name string, languageCode exercise.LanguageCode) *aliasKey {
	return &aliasKey{
		name:         name,
		languageCode: languageCode,
	}
}

type AliasStore struct {
	lastID  int
	aliases map[aliasKey]exercise.Alias
}

type ExerciseMuscleStore struct {
	lastID  int
	muscles map[int]exercise.ExerciseMuscle
}

type ExerciseStore struct {
	lastID    int
	exercises map[int]exercise.Exercise

	muscle ExerciseMuscleStore
	alias  AliasStore
}

type ViewStore struct {
	exercises map[int]view.View
}

type Store struct {
	mu sync.RWMutex

	muscleStore   MuscleStore
	exerciseStore ExerciseStore
	viewStore     ViewStore
}

type MemoryPortsProvider struct {
	store *Store
}

func NewProvider() *MemoryPortsProvider {
	store := &Store{
		muscleStore: MuscleStore{
			muscles: make(map[int]muscle.Muscle),
		},
		exerciseStore: ExerciseStore{
			exercises: make(map[int]exercise.Exercise),
			muscle: ExerciseMuscleStore{
				muscles: make(map[int]exercise.ExerciseMuscle),
			},
			alias: AliasStore{
				aliases: make(map[aliasKey]exercise.Alias),
			},
		},
		viewStore: ViewStore{
			make(map[int]view.View),
		},
	}
	return &MemoryPortsProvider{store: store}
}

func (m *MemoryPortsProvider) CreatePorts() (ports.Read, ports.Write) {
	read := ports.Read{
		Exercise: ports.ExerciseReadGroup{
			ExerciseRead: newExerciseReader(m.store),
			Alias:        newExerciseAliasReader(m.store),
			Muscle:       newExerciseMuscleReader(m.store),
		},
		Muscle: newMuscleReader(m.store),
		View:   newViewReader(m.store),
	}
	write := ports.Write{
		Exercise: ports.ExerciseWriteGroup{
			ExerciseWrite: newExerciseWriter(m.store),
			Alias:         newExerciseAliasWriter(m.store),
			Muscle:        newExerciseMuscleWriter(m.store),
		},
		Muscle: newMuscleWriter(m.store),
		View:   newViewWriter(m.store),
	}

	return read, write
}
