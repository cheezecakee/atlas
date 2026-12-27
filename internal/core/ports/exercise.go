// Package ports

package ports

import (
	"context"
	"errors"

	"github.com/cheezecakee/atlas/internal/core/domain/exercise"
)

var (
	ErrExerciseNotFound  = errors.New("exercise does not exist")
	ErrDuplicateExercise = errors.New("exercise already exists")

	ErrExerciseAliasNotFound  = errors.New("exercise alias does not exist")
	ErrDuplicateExerciseAlias = errors.New("exercise alias already exists")

	ErrExerciseMuscleNotFound  = errors.New("exercise muscle does not exist")
	ErrDuplicateExerciseMuscle = errors.New("exercise muscle already exists")
	ErrMuscleInUse             = errors.New("muscle is used by an exercise")
)

type ExerciseWrite interface {
	Add(ctx context.Context, exercise exercise.Exercise) (exercise.Exercise, error)
	Update(ctx context.Context, exercise exercise.Exercise) (exercise.Exercise, error)
	Delete(ctx context.Context, id int) error
}

type ExerciseRead interface {
	GetByID(ctx context.Context, id int) (exercise.Exercise, error)
	GetByName(ctx context.Context, name string) (exercise.Exercise, error)
	GetAll(ctx context.Context) ([]exercise.Exercise, error)
}

type ExerciseMuscleWrite interface {
	Add(ctx context.Context, muscles []exercise.ExerciseMuscle) ([]exercise.ExerciseMuscle, error)
	Delete(ctx context.Context, ids []int) error
}

type ExerciseMuscleRead interface {
	GetByID(ctx context.Context, id int) (exercise.ExerciseMuscle, error)
	GetByExerciseID(ctx context.Context, exerciseID int) ([]exercise.ExerciseMuscle, error)
	GetByMuscleID(ctx context.Context, muscleID int) ([]exercise.ExerciseMuscle, error)
}

type ExerciseAliasWrite interface {
	Add(ctx context.Context, aliases []exercise.Alias) ([]exercise.Alias, error)
	Delete(ctx context.Context, name string, languageCode exercise.LanguageCode) error
	DeleteAll(ctx context.Context, exerciseID int) error
}

type ExerciseAliasRead interface {
	GetByName(ctx context.Context, name string, languageCode exercise.LanguageCode) (exercise.Alias, error)
	GetByExerciseID(ctx context.Context, exerciseID int) ([]exercise.Alias, error)
}
