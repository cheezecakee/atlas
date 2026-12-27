package view_test

import (
	"testing"
	"time"

	"github.com/cheezecakee/atlas/internal/core/domain/view"
)

func TestNewExerciseView(t *testing.T) {
	created := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	updated := created.Add(time.Hour)
	alias := []string{"press-up", "pushup"}
	groups := []view.MuscleGroup{
		{Group: "chest", Muscle: []view.Muscle{{Name: "pectoralis major", Activation: "primary"}}},
	}

	got := view.NewExerciseView(7, "push-up", "a push-up", "prone", groups, created, updated, nil, nil, alias)

	if got.ID != 7 {
		t.Errorf("ID = %d, want 7", got.ID)
	}
	if got.Name != "push-up" || got.Description != "a push-up" || got.Position != "prone" {
		t.Errorf("fields not copied: %+v", got)
	}
	if len(got.Alias) != 2 || got.Alias[0] != "press-up" {
		t.Errorf("Alias = %v, want [press-up pushup]", got.Alias)
	}
	if len(got.MuscleGroup) != 1 || got.MuscleGroup[0].Group != "chest" {
		t.Errorf("MuscleGroup = %+v", got.MuscleGroup)
	}
	if !got.CreatedAt.Equal(created) || !got.UpdatedAt.Equal(updated) {
		t.Error("timestamps not copied")
	}
	if got.DeletedAt != nil || got.PurgeAt != nil {
		t.Error("DeletedAt and PurgeAt should stay nil")
	}
}

// An exercise without aliases is normal. This fails on purpose today:
// a nil alias pointer must not crash the builder.
func TestNewExerciseViewNoAlias(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("panicked on nil alias: %v", r)
		}
	}()

	got := view.NewExerciseView(1, "plank", "", "prone", nil, time.Now(), time.Now(), nil, nil, nil)

	if len(got.Alias) != 0 {
		t.Errorf("Alias = %v, want empty", got.Alias)
	}
}
