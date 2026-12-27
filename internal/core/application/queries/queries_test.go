package queries_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/cheezecakee/logr"

	"github.com/cheezecakee/atlas/internal/core/application/mediator"
	"github.com/cheezecakee/atlas/internal/core/application/queries"
	"github.com/cheezecakee/atlas/internal/core/domain/exercise"
	"github.com/cheezecakee/atlas/internal/core/domain/muscle"
	"github.com/cheezecakee/atlas/internal/core/domain/view"
	"github.com/cheezecakee/atlas/internal/core/ports"
	"github.com/cheezecakee/atlas/internal/infrastructure/db/memory"
)

var bg = context.Background()

func TestMain(m *testing.M) {
	logr.Init(&logr.PlainTextFormatter{}, logr.LevelError, nil)
	os.Exit(m.Run())
}

// setup stores one exercise ("push-up") with a muscle, two aliases and a view.
// Every ID is 1.
func setup(t *testing.T) {
	t.Helper()
	read, write := memory.NewProvider().CreatePorts()
	queries.Init(read)

	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	m, err := muscle.New("pecs", "chest")
	must(err)
	_, err = write.Muscle.Add(bg, m)
	must(err)

	ex, err := exercise.New("push-up", "text", "prone")
	must(err)
	_, err = write.Exercise.Add(bg, ex)
	must(err)

	link, err := exercise.NewExerciseMuscle(1, 1, "primary")
	must(err)
	_, err = write.Exercise.Muscle.Add(bg, []exercise.ExerciseMuscle{link})
	must(err)

	en, err := exercise.NewAlias(1, "press-up", "us_en")
	must(err)
	br, err := exercise.NewAlias(1, "flexao", "br_pt")
	must(err)
	_, err = write.Exercise.Alias.Add(bg, []exercise.Alias{en, br})
	must(err)

	_, err = write.View.Add(bg, view.View{ID: 1, Name: "push-up"})
	must(err)
}

func ok[T any](t *testing.T, qry mediator.Handler) T {
	t.Helper()
	resp, err := qry.Handle(bg)
	if err != nil {
		t.Fatalf("%T: %v", qry, err)
	}
	return resp.(T)
}

func TestQueriesFindWhatIsStored(t *testing.T) {
	setup(t)

	if got := ok[queries.GetMuscleByIDResp](t, &queries.GetMuscleByIDQuery{ID: 1}); got.Muscle.Name != "pecs" {
		t.Errorf("muscle by ID = %q", got.Muscle.Name)
	}
	if got := ok[queries.GetAllMusclesResp](t, &queries.GetAllMusclesQuery{}); len(got.Muscles) != 1 {
		t.Errorf("all muscles: got %d, want 1", len(got.Muscles))
	}
	if got := ok[queries.GetMusclesByGroupTypeResp](t, &queries.GetMusclesByGroupTypeQuery{GroupType: " Chest "}); len(got.Muscle) != 1 {
		t.Errorf("muscles in chest: got %d, want 1", len(got.Muscle))
	}
	if got := ok[queries.GetMusclesByGroupTypeResp](t, &queries.GetMusclesByGroupTypeQuery{GroupType: "legs"}); len(got.Muscle) != 0 {
		t.Errorf("muscles in legs: got %d, want 0", len(got.Muscle))
	}
	if got := ok[queries.GetExerciseByIDResp](t, &queries.GetExerciseByIDQuery{ID: 1}); got.Exercise.Name != "push-up" {
		t.Errorf("exercise by ID = %q", got.Exercise.Name)
	}
	if got := ok[queries.GetExerciseByNameResp](t, &queries.GetExerciseByNameQuery{Name: " PUSH-UP "}); got.Exercise.Name != "push-up" {
		t.Errorf("exercise by name = %q", got.Exercise.Name)
	}
	if got := ok[queries.GetExerciseMuscleByIDResp](t, &queries.GetExerciseMuscleByIDQuery{ID: 1}); got.Muscle.Activation != exercise.PRIMARY {
		t.Errorf("exercise muscle by ID = %v", got.Muscle.Activation)
	}
	if got := ok[queries.GetAliasByNameResp](t, &queries.GetAliasByNameQuery{Name: " Press-Up ", LanguageCode: "US_EN"}); got.Alias.ExerciseID != 1 {
		t.Errorf("alias by name belongs to exercise %d, want 1", got.Alias.ExerciseID)
	}
	if got := ok[queries.GetAliasesByIDResp](t, &queries.GetAliasesByIDQuery{ID: 1}); len(got.Aliases) != 2 {
		t.Errorf("aliases of the exercise: got %d, want 2", len(got.Aliases))
	}
	if got := ok[queries.GetViewByIDResp](t, &queries.GetViewByIDQuery{ID: 1}); got.View.Name != "push-up" {
		t.Errorf("view by ID = %q", got.View.Name)
	}
	if got := ok[queries.GetAllViewResp](t, &queries.GetAllViewQuery{}); len(got.View) != 1 {
		t.Errorf("all views: got %d, want 1", len(got.View))
	}
}

func TestSoftDeletedExerciseIsHidden(t *testing.T) {
	read, write := memory.NewProvider().CreatePorts()
	queries.Init(read)

	ex, err := exercise.New("squat", "text", "standing")
	if err != nil {
		t.Fatal(err)
	}
	ex.SoftDelete()
	if _, err := write.Exercise.Add(bg, ex); err != nil {
		t.Fatal(err)
	}

	if _, err := (&queries.GetExerciseByIDQuery{ID: 1}).Handle(bg); !errors.Is(err, ports.ErrExerciseNotFound) {
		t.Errorf("by ID: err = %v, want ErrExerciseNotFound", err)
	}
	if _, err := (&queries.GetExerciseByNameQuery{Name: "squat"}).Handle(bg); !errors.Is(err, ports.ErrExerciseNotFound) {
		t.Errorf("by name: err = %v, want ErrExerciseNotFound", err)
	}
}

func TestQueriesKeepTheOriginalError(t *testing.T) {
	setup(t)
	tests := []struct {
		name string
		qry  mediator.Handler
		want error
	}{
		{"muscle by ID", &queries.GetMuscleByIDQuery{ID: 99}, ports.ErrMuscleNotFound},
		{"bad muscle group", &queries.GetMusclesByGroupTypeQuery{GroupType: "banana"}, muscle.ErrInvalidMuscleGroup},
		{"exercise by ID", &queries.GetExerciseByIDQuery{ID: 99}, ports.ErrExerciseNotFound},
		{"exercise by name", &queries.GetExerciseByNameQuery{Name: "nope"}, ports.ErrExerciseNotFound},
		{"exercise muscle by ID", &queries.GetExerciseMuscleByIDQuery{ID: 99}, ports.ErrExerciseMuscleNotFound},
		{"alias by name", &queries.GetAliasByNameQuery{Name: "nope", LanguageCode: "us_en"}, ports.ErrExerciseAliasNotFound},
		{"alias in another language", &queries.GetAliasByNameQuery{Name: "press-up", LanguageCode: "br_pt"}, ports.ErrExerciseAliasNotFound},
		{"bad language", &queries.GetAliasByNameQuery{Name: "press-up", LanguageCode: "xx"}, exercise.ErrInvalidLanguageCode},
		{"view by ID", &queries.GetViewByIDQuery{ID: 99}, ports.ErrExerciseNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := tt.qry.Handle(bg); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
}
