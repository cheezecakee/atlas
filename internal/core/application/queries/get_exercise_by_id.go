package queries

import (
	"context"
	"fmt"

	"github.com/cheezecakee/atlas/internal/core/domain/exercise"
	"github.com/cheezecakee/atlas/internal/core/ports"
)

type GetExerciseByIDQuery struct {
	ID int `json:"id"`
}

type GetExerciseByIDResp struct {
	Exercise exercise.Exercise
}

func (qry *GetExerciseByIDQuery) Handle(ctx context.Context) (any, error) {
	ex, err := read.Exercise.GetByID(ctx, qry.ID)
	if err != nil {
		return GetExerciseByIDResp{}, fmt.Errorf("failed to get exercise: %w", err)
	}

	if ex.DeletedAt != nil && ex.PurgeAt != nil {
		return GetExerciseByIDResp{}, fmt.Errorf("exercise %d: %w", qry.ID, ports.ErrExerciseNotFound)
	}

	return GetExerciseByIDResp{Exercise: ex}, nil
}

func init() {
	register(&GetExerciseByIDQuery{})
}
