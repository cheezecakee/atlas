package commands

import (
	"context"
	"errors"
	"fmt"

	"github.com/cheezecakee/atlas/internal/core/ports"
)

type DeleteExerciseCommand struct {
	ID int `json:"id"`
}

type DeleteExerciseResp struct{}

func (cmd *DeleteExerciseCommand) Handle(ctx context.Context) (any, error) {
	exercise, err := read.Exercise.GetByID(ctx, cmd.ID)
	if err != nil {
		return DeleteExerciseResp{}, ports.ErrExerciseNotFound
	}

	if exercise.DeletedAt != nil && exercise.PurgeAt != nil {
		return DeleteExerciseResp{}, fmt.Errorf("exercise %d is already scheduled for deletion: %w", cmd.ID, ports.ErrExerciseNotFound)
	}

	exercise.SoftDelete()

	if err := write.View.Delete(ctx, cmd.ID); err != nil && !errors.Is(err, ports.ErrExerciseNotFound) {
		return DeleteExerciseResp{}, fmt.Errorf("failed to delete exercise view: %w", err)
	}

	_, err = write.Exercise.Update(ctx, exercise)
	if err != nil {
		if err == ports.ErrExerciseNotFound {
			return DeleteExerciseResp{}, ports.ErrExerciseNotFound
		}
		return DeleteExerciseResp{}, fmt.Errorf("failed to delete exercise: %w", err)
	}

	return DeleteExerciseResp{}, nil
}

func init() {
	register(&DeleteExerciseCommand{})
}
