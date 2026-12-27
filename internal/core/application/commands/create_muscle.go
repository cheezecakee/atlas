package commands

import (
	"context"
	"fmt"

	"github.com/cheezecakee/atlas/internal/core/domain/muscle"
)

type CreateMuscleCommand struct {
	Name      string `json:"name"`
	GroupType string `json:"group_type"`
}

type CreateMuscleResp struct {
	Muscle muscle.Muscle
}

func (cmd *CreateMuscleCommand) Handle(ctx context.Context) (any, error) {
	m, err := muscle.New(cmd.Name, cmd.GroupType)
	if err != nil {
		return CreateMuscleResp{}, fmt.Errorf("failed to create new muscle: %w", err)
	}

	muscleNew, err := write.Muscle.Add(ctx, m)
	if err != nil {
		return CreateMuscleResp{}, fmt.Errorf("failed to insert muscle: %w", err)
	}

	return CreateMuscleResp{
		Muscle: muscleNew,
	}, nil
}

func init() {
	register(&CreateMuscleCommand{})
}
