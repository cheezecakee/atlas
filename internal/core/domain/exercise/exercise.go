// Package exercise
package exercise

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrEmptyName        = errors.New("empty name")
	ErrEmptyExericiseID = errors.New("empty exercise id")
)

type Exercise struct {
	ID          *int    `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`

	Position Position `json:"position"`

	Muscle []ExerciseMuscle `json:"muscle"`
	Alias  []Alias          `json:"alias"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
	PurgeAt   *time.Time `json:"purge_at"`
}

func New(name, description, bodyPosition string) (Exercise, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Exercise{}, ErrEmptyName
	}
	name = strings.ToLower(name)

	position, err := NewBodyPosition(bodyPosition)
	if err != nil {
		return Exercise{}, err
	}

	return Exercise{
		Name:        name,
		Description: &description,
		Position:    position,

		Muscle: []ExerciseMuscle{},
		Alias:  []Alias{},

		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}, nil
}

func (e *Exercise) SoftDelete() {
	now := time.Now()
	e.DeletedAt = &now

	purge := now.AddDate(0, 0, 30)
	e.PurgeAt = &purge
}

func (e *Exercise) Touch() {
	e.UpdatedAt = time.Now()
}
