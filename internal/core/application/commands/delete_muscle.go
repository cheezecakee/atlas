package commands

import (
	"context"
	"fmt"

	"github.com/cheezecakee/atlas/internal/core/ports"
)

type DeleteMuscleCommand struct {
	ID int `json:"id"`
}

type DeleteMuscleResp struct{}

func (cmd *DeleteMuscleCommand) Handle(ctx context.Context) (any, error) {
	muscles, err := read.Exercise.Muscle.GetByMuscleID(ctx, cmd.ID)
	if err != nil {
		return DeleteMuscleResp{}, fmt.Errorf("failed to check if the muscle is in use: %w", err)
	}
	if len(muscles) > 0 {
		return DeleteMuscleResp{}, ports.ErrMuscleInUse
	}

	err = write.Muscle.Delete(ctx, cmd.ID)
	if err != nil {
		if err == ports.ErrMuscleNotFound {
			return DeleteMuscleResp{}, ports.ErrMuscleNotFound
		}
		return DeleteMuscleResp{}, fmt.Errorf("failed to delete muscle: %w", err)
	}

	return DeleteMuscleResp{}, nil
}

func init() {
	register(&DeleteMuscleCommand{})
}
