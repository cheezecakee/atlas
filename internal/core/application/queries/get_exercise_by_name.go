package queries

import (
	"context"
	"fmt"

	"github.com/cheezecakee/atlas/internal/core/domain/exercise"
	"github.com/cheezecakee/atlas/internal/core/ports"
)

type GetExerciseByNameQuery struct {
	Name string `json:"name"`
}

type GetExerciseByNameResp struct {
	Exercise exercise.Exercise
}

func (qry *GetExerciseByNameQuery) Handle(ctx context.Context) (any, error) {
	ex, err := read.Exercise.GetByName(ctx, qry.Name)
	if err != nil {
		return GetExerciseByNameResp{}, fmt.Errorf("failed to get exercise: %w", err)
	}

	if ex.DeletedAt != nil && ex.PurgeAt != nil {
		return GetExerciseByNameResp{}, fmt.Errorf("exercise %s: %w", ex.Name, ports.ErrExerciseNotFound)
	}

	return GetExerciseByNameResp{Exercise: ex}, nil
}

func init() {
	register(&GetExerciseByNameQuery{})
}
