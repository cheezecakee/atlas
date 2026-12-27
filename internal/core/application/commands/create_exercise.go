package commands

import (
	"context"
	"errors"
	"fmt"

	"github.com/cheezecakee/atlas/internal/core/domain/exercise"
	"github.com/cheezecakee/atlas/internal/core/ports"
)

type CreateExerciseCommand struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Position    string      `json:"position"`
	Aliases     []AliasReq  `json:"aliases,omitempty"`
	Muscles     []MuscleReq `json:"muscles,omitempty"`
}

type CreateExerciseResp struct {
	ID int
}

func (cmd *CreateExerciseCommand) Handle(ctx context.Context) (any, error) {
	ex, err := exercise.New(cmd.Name, cmd.Description, cmd.Position)
	if err != nil {
		return CreateExerciseResp{}, fmt.Errorf("failed to create new exercise: %w", err)
	}

	if _, err := read.Exercise.GetByName(ctx, ex.Name); err == nil {
		return CreateExerciseResp{}, ports.ErrDuplicateExercise
	}
	if _, err := read.Exercise.Alias.GetByName(ctx, ex.Name, exercise.US_EN); err == nil {
		return CreateExerciseResp{}, ports.ErrDuplicateExerciseAlias
	}

	ex, err = write.Exercise.Add(ctx, ex)
	if err != nil {
		return CreateExerciseResp{}, fmt.Errorf("failed to insert exercise: %w", err)
	}

	if err := cmd.addRelations(ctx, *ex.ID); err != nil {
		return CreateExerciseResp{}, errors.Join(err, write.Exercise.Delete(ctx, *ex.ID))
	}

	return CreateExerciseResp{ID: *ex.ID}, nil
}

func (cmd *CreateExerciseCommand) addRelations(ctx context.Context, exerciseID int) error {
	muscles := &UpdateExerciseMuscleCommand{ExerciseID: exerciseID, Add: cmd.Muscles}
	if _, err := bus.Send(ctx, muscles); err != nil {
		return fmt.Errorf("failed to add muscles: %w", err)
	}

	aliases := &UpdateAliasCommand{ExerciseID: exerciseID, Add: cmd.Aliases}
	if _, err := bus.Send(ctx, aliases); err != nil {
		return fmt.Errorf("failed to add aliases: %w", err)
	}

	return nil
}

func init() {
	register(&CreateExerciseCommand{})
}
