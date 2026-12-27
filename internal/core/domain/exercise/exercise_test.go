package exercise_test

import (
	"errors"
	"testing"
	"time"

	"github.com/cheezecakee/atlas/internal/core/domain/exercise"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name         string
		inName       string
		inPosition   string
		wantName     string
		wantPosition exercise.Position
		wantErr      error
	}{
		{"valid", "Back Squat", "standing", "back squat", exercise.STANDING, nil},
		{"trims and lowercases name", "  Pull-Up ", "hanging", "pull-up", exercise.HANGING, nil},
		{"normalizes position", "Plank", "  PRONE ", "plank", exercise.PRONE, nil},
		{"empty name", "", "standing", "", 0, exercise.ErrEmptyName},
		{"blank name", "   ", "standing", "", 0, exercise.ErrEmptyName},
		{"unknown position", "Squat", "banana", "", 0, exercise.ErrInvalidPosition},
		{"empty position", "Squat", "", "", 0, exercise.ErrInvalidPosition},
		{"hyphenated position is not valid", "Lunge", "half-kneeling", "", 0, exercise.ErrInvalidPosition},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := exercise.New(tt.inName, "", tt.inPosition)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if got.Name != tt.wantName {
				t.Errorf("Name = %q, want %q", got.Name, tt.wantName)
			}
			if got.Position != tt.wantPosition {
				t.Errorf("Position = %v, want %v", got.Position, tt.wantPosition)
			}
			if got.ID != nil {
				t.Errorf("ID = %v, want nil (not saved yet)", *got.ID)
			}
			if got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
				t.Error("timestamps should be set")
			}
		})
	}
}

func TestTouch(t *testing.T) {
	e, err := exercise.New("squat", "", "standing")
	if err != nil {
		t.Fatal(err)
	}
	before := e.UpdatedAt
	time.Sleep(2 * time.Millisecond)
	e.Touch()
	if !e.UpdatedAt.After(before) {
		t.Error("Touch should move UpdatedAt forward")
	}
	if !e.CreatedAt.Before(e.UpdatedAt) {
		t.Error("Touch must not change CreatedAt")
	}
}

func TestSoftDelete(t *testing.T) {
	e, err := exercise.New("squat", "", "standing")
	if err != nil {
		t.Fatal(err)
	}
	if e.DeletedAt != nil || e.PurgeAt != nil {
		t.Fatal("a new exercise should not be deleted")
	}

	before := time.Now()
	e.SoftDelete()
	after := time.Now()

	if e.DeletedAt == nil {
		t.Fatal("DeletedAt should be set")
	}
	if e.DeletedAt.Before(before) || e.DeletedAt.After(after) {
		t.Errorf("DeletedAt = %v, want between %v and %v", *e.DeletedAt, before, after)
	}
	if e.PurgeAt == nil {
		t.Fatal("PurgeAt should be set")
	}
	if want := e.DeletedAt.AddDate(0, 0, 30); !e.PurgeAt.Equal(want) {
		t.Errorf("PurgeAt = %v, want %v (30 days after DeletedAt)", *e.PurgeAt, want)
	}
}

func TestSoftDeleteOnCopy(t *testing.T) {
	// SoftDelete has a pointer receiver: it changes the variable it is called on,
	// not the original it was copied from.
	original, err := exercise.New("squat", "", "standing")
	if err != nil {
		t.Fatal(err)
	}
	copied := original
	copied.SoftDelete()

	if original.DeletedAt != nil || original.PurgeAt != nil {
		t.Error("the original must stay untouched when a copy is soft deleted")
	}
	if copied.DeletedAt == nil {
		t.Error("the copy should be soft deleted")
	}
}

func TestNewAlias(t *testing.T) {
	tests := []struct {
		name     string
		exID     int
		inName   string
		inLang   string
		wantName string
		wantLang exercise.LanguageCode
		wantErr  error
	}{
		{"valid", 1, "Press-Up", "us_en", "press-up", exercise.US_EN, nil},
		{"trims and lowercases", 1, "  Flexao ", " BR_PT ", "flexao", exercise.BR_PT, nil},
		{"empty name", 1, "", "us_en", "", 0, exercise.ErrEmptyAliasName},
		{"blank name", 1, "   ", "us_en", "", 0, exercise.ErrEmptyAliasName},
		{"unknown language", 1, "press-up", "xx_xx", "", 0, exercise.ErrInvalidLanguageCode},
		{"empty language", 1, "press-up", "", "", 0, exercise.ErrInvalidLanguageCode},
		{"negative exercise id", -1, "press-up", "us_en", "", 0, exercise.ErrEmptyExericiseID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := exercise.NewAlias(tt.exID, tt.inName, tt.inLang)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if got.Name != tt.wantName {
				t.Errorf("Name = %q, want %q", got.Name, tt.wantName)
			}
			if got.LanguageCode != tt.wantLang {
				t.Errorf("LanguageCode = %v, want %v", got.LanguageCode, tt.wantLang)
			}
			if got.ExerciseID != tt.exID {
				t.Errorf("ExerciseID = %d, want %d", got.ExerciseID, tt.exID)
			}
		})
	}
}

func TestAliasCaseInsensitive(t *testing.T) {
	a, _ := exercise.NewAlias(1, "Press-up", "us_en")
	b, _ := exercise.NewAlias(1, "press-up", "us_en")
	if a.Name != b.Name {
		t.Errorf("%q and %q should normalize to the same name", a.Name, b.Name)
	}
}

func TestNewExerciseMuscle(t *testing.T) {
	tests := []struct {
		name           string
		exID, muscleID int
		inLevel        string
		wantActivation exercise.Activation
		wantErr        error
	}{
		{"primary", 1, 2, "primary", exercise.PRIMARY, nil},
		{"normalizes level", 1, 2, "  Tertiary ", exercise.TERTIARY, nil},
		{"unknown level", 1, 2, "quaternary", 0, exercise.ErrInvalidActivationLevel},
		{"empty level", 1, 2, "", 0, exercise.ErrInvalidActivationLevel},
		{"negative exercise id", -1, 2, "primary", 0, exercise.ErrEmptyExericiseID},
		{"negative muscle id", 1, -1, "primary", 0, exercise.ErrEmptyMuscleID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := exercise.NewExerciseMuscle(tt.exID, tt.muscleID, tt.inLevel)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if got.Activation != tt.wantActivation {
				t.Errorf("Activation = %v, want %v", got.Activation, tt.wantActivation)
			}
		})
	}
}

// ToString and the constructor must agree: this is the edge format
// shared with the database and the spreadsheet.
func TestRoundTrips(t *testing.T) {
	positions := []string{"standing", "sitting", "kneeling", "halfkneeling", "quadruped", "prone", "supine", "sidelying", "hanging", "inverted"}
	for _, s := range positions {
		p, err := exercise.NewBodyPosition(s)
		if err != nil {
			t.Errorf("position %q: %v", s, err)
			continue
		}
		if p.ToString() != s {
			t.Errorf("position %q round-trips to %q", s, p.ToString())
		}
	}

	for _, s := range []string{"primary", "secondary", "tertiary"} {
		a, err := exercise.NewActivationLevel(s)
		if err != nil {
			t.Errorf("activation %q: %v", s, err)
			continue
		}
		if a.ToString() != s {
			t.Errorf("activation %q round-trips to %q", s, a.ToString())
		}
	}

	for _, s := range []string{"us_en", "br_pt"} {
		l, err := exercise.NewLanguageCode(s)
		if err != nil {
			t.Errorf("language %q: %v", s, err)
			continue
		}
		if l.ToString() != s {
			t.Errorf("language %q round-trips to %q", s, l.ToString())
		}
	}
}

func TestZeroValuesAreInvalid(t *testing.T) {
	if got := exercise.Position(0).ToString(); got != "" {
		t.Errorf("zero Position ToString = %q, want empty", got)
	}
	if got := exercise.Activation(0).ToString(); got != "" {
		t.Errorf("zero Activation ToString = %q, want empty", got)
	}
	if got := exercise.LanguageCode(0).ToString(); got != "" {
		t.Errorf("zero LanguageCode ToString = %q, want empty", got)
	}
}
