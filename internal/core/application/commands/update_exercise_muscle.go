package commands

import (
	"context"
	"fmt"

	"github.com/cheezecakee/atlas/internal/core/domain/exercise"
	"github.com/cheezecakee/atlas/internal/core/ports"
)

type MuscleReq struct {
	MuscleID   int    `json:"muscle_id"`
	Activation string `json:"activation"`
}

type UpdateExerciseMuscleCommand struct {
	Remove     []int       `json:"remove,omitempty"`
	Add        []MuscleReq `json:"add,omitempty"`
	ExerciseID int         `json:"exercise_id"`
}

type UpdateExerciseMuscleResp struct {
	Muscles []exercise.ExerciseMuscle
}

func (cmd *UpdateExerciseMuscleCommand) Handle(ctx context.Context) (any, error) {
	_, err := read.Exercise.GetByID(ctx, cmd.ExerciseID)
	if err != nil {
		return UpdateExerciseMuscleResp{}, err
	}

	muscles, err := read.Exercise.Muscle.GetByExerciseID(ctx, cmd.ExerciseID)
	if err != nil {
		return UpdateExerciseMuscleResp{}, err
	}
	muscleMap := make(map[int]exercise.ExerciseMuscle)

	for i := range muscles {
		muscleMap[*muscles[i].ID] = muscles[i]
	}

	for _, id := range cmd.Remove {
		if _, exists := muscleMap[id]; !exists {
			return nil, fmt.Errorf("exercise muscle %d: %w", id, ports.ErrExerciseMuscleNotFound)
		}
		delete(muscleMap, id)
	}

	musclesUpdateMap := make(map[int]exercise.ExerciseMuscle)
	for _, v := range muscleMap {
		musclesUpdateMap[v.MuscleID] = v
	}

	var musclesUpdate []exercise.ExerciseMuscle
	for _, m := range cmd.Add {
		if _, exists := musclesUpdateMap[m.MuscleID]; exists {
			return nil, fmt.Errorf("muscle %d: %w", m.MuscleID, ports.ErrDuplicateExerciseMuscle)
		}

		if _, err := read.Muscle.GetByID(ctx, m.MuscleID); err != nil {
			return nil, fmt.Errorf("muscle %d: %w", m.MuscleID, err)
		}

		muscle, err := exercise.NewExerciseMuscle(cmd.ExerciseID, m.MuscleID, m.Activation)
		if err != nil {
			return nil, fmt.Errorf("failed to create exercise muscle: %w", err)
		}

		musclesUpdate = append(musclesUpdate, muscle)
		musclesUpdateMap[m.MuscleID] = muscle
	}

	if len(cmd.Remove) != 0 {
		if err := write.Exercise.Muscle.Delete(ctx, cmd.Remove); err != nil {
			return nil, fmt.Errorf("failed to delete exercise muscles: %w", err)
		}
	}

	if len(musclesUpdate) != 0 {
		musclesUpdate, err = write.Exercise.Muscle.Add(ctx, musclesUpdate)
		if err != nil {
			return nil, fmt.Errorf("failed to insert exercise muscles: %w", err)
		}

		return UpdateExerciseMuscleResp{Muscles: musclesUpdate}, nil
	}

	return UpdateExerciseMuscleResp{}, nil
}

func init() {
	register(&UpdateExerciseMuscleCommand{})
}
