package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/cheezecakee/atlas/internal/core/domain/exercise"
	"github.com/cheezecakee/atlas/internal/core/ports"
)

type UpdateAlias struct {
	Add    []AliasReq `json:"add,omitempty"`
	Remove []AliasReq `json:"remove,omitempty"`
}

type UpdateMuscle struct {
	Add    []MuscleReq `json:"add,omitempty"`
	Remove []int       `json:"remove,omitempty"`
}

type UpdateExerciseCommand struct {
	ID          int          `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Position    string       `json:"position"`
	Aliases     UpdateAlias  `json:"aliases,omitempty"`
	Muscles     UpdateMuscle `json:"muscles,omitempty"`
}

type UpdateExerciseResp struct {
	Exercise exercise.Exercise
}

func (cmd *UpdateExerciseCommand) Handle(ctx context.Context) (any, error) {
	exists, err := read.Exercise.GetByID(ctx, cmd.ID)
	if err != nil {
		return nil, ports.ErrExerciseNotFound
	}

	cmd.Name = strings.ToLower(strings.TrimSpace(cmd.Name))

	if cmd.Name != "" && cmd.Name != exists.Name {

		if found, err := read.Exercise.GetByName(ctx, cmd.Name); err == nil && found.Name == cmd.Name {
			return UpdateExerciseResp{}, ports.ErrDuplicateExercise
		}

		if _, err := read.Exercise.Alias.GetByName(ctx, cmd.Name, exercise.US_EN); err == nil {
			return UpdateExerciseResp{}, ports.ErrDuplicateExerciseAlias
		}

		exists.Name = cmd.Name
	}

	if cmd.Description != "" {
		description := strings.TrimSpace(cmd.Description)
		exists.Description = &description
	}

	if cmd.Position != "" {
		position, err := exercise.NewBodyPosition(cmd.Position)
		if err != nil {
			return UpdateExerciseResp{}, exercise.ErrInvalidPosition
		}
		exists.Position = position
	}

	exists.Touch()

	if err = cmd.updateRelations(ctx, cmd.ID); err != nil {
		return UpdateExerciseResp{}, fmt.Errorf("failed to update exercise relations: %w", err)
	}

	ex, err := write.Exercise.Update(ctx, exists)
	if err != nil {
		return nil, fmt.Errorf("failed to update exercise: %w", err)
	}

	return UpdateExerciseResp{Exercise: ex}, nil
}

func (cmd *UpdateExerciseCommand) updateRelations(ctx context.Context, exerciseID int) error {
	muscles := &UpdateExerciseMuscleCommand{ExerciseID: exerciseID, Remove: cmd.Muscles.Remove, Add: cmd.Muscles.Add}
	if _, err := bus.Send(ctx, muscles); err != nil {
		return fmt.Errorf("failed to add muscles: %w", err)
	}

	aliases := &UpdateAliasCommand{ExerciseID: exerciseID, Remove: cmd.Aliases.Remove, Add: cmd.Aliases.Add}
	if _, err := bus.Send(ctx, aliases); err != nil {
		return fmt.Errorf("failed to add aliases: %w", err)
	}

	return nil
}

func init() {
	register(&UpdateExerciseCommand{})
}
