package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/cheezecakee/atlas/internal/core/domain/muscle"
)

type UpdateMuscleCommand struct {
	ID        int    `json:"id"`
	GroupType string `json:"group_type"`
	Name      string `json:"name"`
}

type UpdateMuscleResp struct {
	Muscle muscle.Muscle
}

func (cmd *UpdateMuscleCommand) Handle(ctx context.Context) (any, error) {
	existing, err := read.Muscle.GetByID(ctx, cmd.ID)
	if err != nil {
		return UpdateMuscleResp{}, fmt.Errorf("failed to read muscle: %w", err)
	}

	cmd.Name = strings.TrimSpace(strings.ToLower(cmd.Name))
	cmd.GroupType = strings.TrimSpace(strings.ToLower(cmd.GroupType))

	if cmd.Name != "" {
		existing.Name = cmd.Name
	}

	if cmd.GroupType != "" && cmd.GroupType != existing.Group.ToString() {
		group, err := muscle.NewMuscleGroupType(cmd.GroupType)
		if err != nil {
			return UpdateMuscleResp{}, fmt.Errorf("invalid group type: %w", err)
		}
		existing.Group = group
	}
	existing.Touch()

	muscleUpdate, err := write.Muscle.Update(ctx, existing)
	if err != nil {
		return UpdateMuscleResp{}, fmt.Errorf("failed to update muscle: %w", err)
	}

	return UpdateMuscleResp{Muscle: muscleUpdate}, nil
}

func init() {
	register(&UpdateMuscleCommand{})
}
