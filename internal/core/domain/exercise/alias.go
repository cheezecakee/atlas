package exercise

import (
	"errors"
	"strings"
	"time"
)

var ErrEmptyAliasName = errors.New("empty alias name")

type Alias struct {
	ID           *int         `json:"id"`
	ExerciseID   int          `json:"exercise_id"`
	Name         string       `json:"name"`
	LanguageCode LanguageCode `json:"language_code"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

func NewAlias(exerciseID int, name string, language string) (Alias, error) {
	if exerciseID < 0 {
		return Alias{}, ErrEmptyExericiseID
	}

	name = strings.TrimSpace(name)
	if name == "" {
		return Alias{}, ErrEmptyAliasName
	}
	name = strings.ToLower(name)

	languageCode, err := NewLanguageCode(language)
	if err != nil {
		return Alias{}, err
	}

	return Alias{
		ExerciseID:   exerciseID,
		Name:         name,
		LanguageCode: languageCode,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}, nil
}

func (a *Alias) Touch() {
	a.UpdatedAt = time.Now()
}
