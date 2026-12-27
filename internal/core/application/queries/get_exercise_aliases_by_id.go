package queries

import (
	"context"
	"fmt"

	"github.com/cheezecakee/atlas/internal/core/domain/exercise"
)

type GetAliasesByIDQuery struct {
	ID int `json:"id"`
}

type GetAliasesByIDResp struct {
	Aliases []exercise.Alias
}

func (qry *GetAliasesByIDQuery) Handle(ctx context.Context) (any, error) {
	aliases, err := read.Exercise.Alias.GetByExerciseID(ctx, qry.ID)
	if err != nil {
		return GetAliasesByIDResp{}, fmt.Errorf("failed to get exercise alias: %w", err)
	}

	return GetAliasesByIDResp{Aliases: aliases}, nil
}

func init() {
	register(&GetAliasesByIDQuery{})
}
