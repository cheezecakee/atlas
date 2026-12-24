// Package muscle
package muscle

import (
	"errors"
	"strings"
	"time"
)

var ErrEmptyMuscle = errors.New("empty muscle")

type Muscle struct {
	ID        *int
	Group     MuscleGroup
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func New(name, groupType string) (Muscle, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Muscle{}, ErrEmptyMuscle
	}
	name = strings.ToLower(name)

	group, err := NewMuscleGroupType(groupType)
	if err != nil {
		return Muscle{}, err
	}

	return Muscle{
		Name:      name,
		Group:     group,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}, nil
}

func (m *Muscle) Touch() {
	m.UpdatedAt = time.Now()
}
