package exercise

import (
	"errors"
	"time"
)

var ErrEmptyMuscleID = errors.New("empty muscle id")

type ExerciseMuscle struct {
	ID         *int
	ExerciseID int
	MuscleID   int

	Activation Activation

	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func NewExerciseMuscle(exerciseID, muscleID int, level string) (ExerciseMuscle, error) {
	if exerciseID < 0 {
		return ExerciseMuscle{}, ErrEmptyExericiseID
	}
	if muscleID < 0 {
		return ExerciseMuscle{}, ErrEmptyMuscleID
	}

	activation, err := NewActivationLevel(level)
	if err != nil {
		return ExerciseMuscle{}, err
	}

	return ExerciseMuscle{
		ExerciseID: exerciseID,
		MuscleID:   muscleID,
		Activation: activation,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}, nil
}

func (em *ExerciseMuscle) Touch() {
	em.UpdatedAt = time.Now()
}
