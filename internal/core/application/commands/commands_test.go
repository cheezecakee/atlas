package commands_test

import (
	"context"
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/cheezecakee/logr"

	"github.com/cheezecakee/atlas/internal/core/application/commands"
	"github.com/cheezecakee/atlas/internal/core/application/mediator"
	"github.com/cheezecakee/atlas/internal/core/domain/exercise"
	"github.com/cheezecakee/atlas/internal/core/domain/muscle"
	"github.com/cheezecakee/atlas/internal/core/domain/view"
	"github.com/cheezecakee/atlas/internal/core/ports"
	"github.com/cheezecakee/atlas/internal/infrastructure/db/memory"
)

// The commands run against the in-memory adapter, so these tests check the
// rules of the command layer together with real storage behavior.

var bg = context.Background()

func TestMain(m *testing.M) {
	logr.Init(&logr.PlainTextFormatter{}, logr.LevelError, nil)
	os.Exit(m.Run())
}

type env struct {
	t                  *testing.T
	read               ports.Read
	bus                mediator.Bus
	quads, glutes, abs int
}

// setup gives every test an empty store with three muscles in it.
func setup(t *testing.T) *env {
	t.Helper()
	read, write := memory.NewProvider().CreatePorts()
	commands.Init(write, read)
	registry := mediator.NewRegistry()
	commands.RegisterAll(registry)

	e := &env{t: t, read: read, bus: registry}
	e.quads = e.muscle("Quads", "legs")
	e.glutes = e.muscle("Glutes", "legs")
	e.abs = e.muscle("Abs", "core")
	return e
}

func (e *env) ok(cmd mediator.Handler) any {
	e.t.Helper()
	resp, err := e.bus.Send(bg, cmd)
	if err != nil {
		e.t.Fatalf("%T: %v", cmd, err)
	}
	return resp
}

// fails sends a command that must be rejected with want.
func (e *env) fails(cmd mediator.Handler, want error) {
	e.t.Helper()
	_, err := e.bus.Send(bg, cmd)
	if err == nil {
		e.t.Fatalf("%T: got no error, want %q", cmd, want)
	}
	if !errors.Is(err, want) {
		e.t.Errorf("%T: errors.Is does not match\n got: %v\nwant: %v (wrap it with %%w)", cmd, err, want)
	}
}

func (e *env) muscle(name, group string) int {
	e.t.Helper()
	resp := e.ok(&commands.CreateMuscleCommand{Name: name, GroupType: group}).(commands.CreateMuscleResp)
	return *resp.Muscle.ID
}

func (e *env) exercise(name string, muscles []commands.MuscleReq, aliases []commands.AliasReq) int {
	e.t.Helper()
	return e.ok(&commands.CreateExerciseCommand{
		Name: name, Description: "text", Position: "standing", Muscles: muscles, Aliases: aliases,
	}).(commands.CreateExerciseResp).ID
}

// links returns muscle ID -> activation, and muscle ID -> link ID.
func (e *env) links(exerciseID int) (map[int]string, map[int]int) {
	e.t.Helper()
	all, err := e.read.Exercise.Muscle.GetByExerciseID(bg, exerciseID)
	if err != nil {
		e.t.Fatal(err)
	}
	levels, ids := map[int]string{}, map[int]int{}
	for _, l := range all {
		if _, twice := levels[l.MuscleID]; twice {
			e.t.Errorf("muscle %d is linked twice to exercise %d", l.MuscleID, exerciseID)
		}
		levels[l.MuscleID] = l.Activation.ToString()
		ids[l.MuscleID] = *l.ID
	}
	return levels, ids
}

func (e *env) aliases(exerciseID int) []string {
	e.t.Helper()
	all, err := e.read.Exercise.Alias.GetByExerciseID(bg, exerciseID)
	if err != nil {
		e.t.Fatal(err)
	}
	names := []string{}
	for _, a := range all {
		names = append(names, a.Name+" "+a.LanguageCode.ToString())
	}
	return names
}

func same(t *testing.T, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func en(name string) commands.AliasReq {
	return commands.AliasReq{Name: name, LanguageCode: "us_en"}
}

func br(name string) commands.AliasReq {
	return commands.AliasReq{Name: name, LanguageCode: "br_pt"}
}

// ---------- muscle ----------

func TestCreateMuscle(t *testing.T) {
	e := setup(t)
	got := e.ok(&commands.CreateMuscleCommand{Name: "  Lats ", GroupType: " BACK "}).(commands.CreateMuscleResp).Muscle

	same(t, "Name", got.Name, "lats")
	same(t, "Group", got.Group, muscle.BACK)
	if got.ID == nil {
		t.Error("the response should carry the new ID")
	}

	e.fails(&commands.CreateMuscleCommand{Name: "x", GroupType: "banana"}, muscle.ErrInvalidMuscleGroup)
	e.fails(&commands.CreateMuscleCommand{Name: "  ", GroupType: "legs"}, muscle.ErrEmptyMuscle)
}

func TestUpdateMuscle(t *testing.T) {
	e := setup(t)

	got := e.ok(&commands.UpdateMuscleCommand{ID: e.abs, Name: " Abdominals "}).(commands.UpdateMuscleResp).Muscle
	same(t, "Name", got.Name, "abdominals")
	same(t, "Group", got.Group, muscle.CORE)

	e.fails(&commands.UpdateMuscleCommand{ID: e.abs, Name: "new", GroupType: "banana"}, muscle.ErrInvalidMuscleGroup)
	stored, err := e.read.Muscle.GetByID(bg, e.abs)
	if err != nil {
		t.Fatal(err)
	}
	same(t, "Name after a rejected update", stored.Name, "abdominals")

	e.fails(&commands.UpdateMuscleCommand{ID: 999, Name: "x"}, ports.ErrMuscleNotFound)
}

func TestDeleteMuscle(t *testing.T) {
	e := setup(t)
	e.ok(&commands.DeleteMuscleCommand{ID: e.abs})
	if _, err := e.read.Muscle.GetByID(bg, e.abs); !errors.Is(err, ports.ErrMuscleNotFound) {
		t.Errorf("after delete: err = %v, want ErrMuscleNotFound", err)
	}
	e.fails(&commands.DeleteMuscleCommand{ID: e.abs}, ports.ErrMuscleNotFound)
}

func TestDeleteMuscleInUseIsRefused(t *testing.T) {
	e := setup(t)
	id := e.exercise("squat", []commands.MuscleReq{{MuscleID: e.quads, Activation: "primary"}}, nil)

	if _, err := e.bus.Send(bg, &commands.DeleteMuscleCommand{ID: e.quads}); err == nil {
		t.Error("deleting a muscle that an exercise uses should fail")
	}
	if _, err := e.read.Muscle.GetByID(bg, e.quads); err != nil {
		t.Errorf("the muscle should still be there: %v", err)
	}

	// once nothing uses it, it can go
	_, linkIDs := e.links(id)
	e.ok(&commands.UpdateExerciseMuscleCommand{ExerciseID: id, Remove: []int{linkIDs[e.quads]}})
	if _, err := e.bus.Send(bg, &commands.DeleteMuscleCommand{ID: e.quads}); err != nil && !t.Failed() {
		t.Errorf("deleting an unused muscle: %v", err)
	}
}

// ---------- create exercise ----------

func TestCreateExercise(t *testing.T) {
	e := setup(t)
	id := e.ok(&commands.CreateExerciseCommand{
		Name: "  Back Squat ", Description: "Keep your Back straight.", Position: "standing",
		Muscles: []commands.MuscleReq{{MuscleID: e.quads, Activation: "primary"}, {MuscleID: e.abs, Activation: "tertiary"}},
		Aliases: []commands.AliasReq{en("Barbell Squat"), br("Agachamento")},
	}).(commands.CreateExerciseResp).ID

	got, err := e.read.Exercise.GetByID(bg, id)
	if err != nil {
		t.Fatal(err)
	}
	same(t, "Name", got.Name, "back squat")
	same(t, "Description", *got.Description, "Keep your Back straight.")
	same(t, "Position", got.Position, exercise.STANDING)

	levels, _ := e.links(id)
	same(t, "muscles", levels, map[int]string{e.quads: "primary", e.abs: "tertiary"})
	same(t, "aliases", e.aliases(id), []string{"agachamento br_pt", "barbell squat us_en"})
}

func TestCreateExerciseRejectsTakenNames(t *testing.T) {
	e := setup(t)
	e.exercise("back squat", nil, []commands.AliasReq{en("barbell squat")})

	e.fails(&commands.CreateExerciseCommand{Name: " Back SQUAT", Position: "standing"}, ports.ErrDuplicateExercise)
	e.fails(&commands.CreateExerciseCommand{Name: "Barbell Squat", Position: "standing"}, ports.ErrDuplicateExerciseAlias)
	e.fails(&commands.CreateExerciseCommand{Name: "  ", Position: "standing"}, exercise.ErrEmptyName)
	e.fails(&commands.CreateExerciseCommand{Name: "lunge", Position: "banana"}, exercise.ErrInvalidPosition)
}

func TestCreateExerciseLeavesNothingBehindOnFailure(t *testing.T) {
	quads := func(e *env) commands.MuscleReq { return commands.MuscleReq{MuscleID: e.quads, Activation: "primary"} }
	tests := []struct {
		name    string
		muscles func(e *env) []commands.MuscleReq
		aliases []commands.AliasReq
		want    error
	}{
		{"bad activation", func(e *env) []commands.MuscleReq {
			return []commands.MuscleReq{quads(e), {MuscleID: e.abs, Activation: "banana"}}
		}, nil, exercise.ErrInvalidActivationLevel},
		{"unknown muscle", func(e *env) []commands.MuscleReq {
			return []commands.MuscleReq{{MuscleID: 999, Activation: "primary"}}
		}, nil, ports.ErrMuscleNotFound},
		{"same muscle twice", func(e *env) []commands.MuscleReq {
			return []commands.MuscleReq{quads(e), quads(e)}
		}, nil, ports.ErrDuplicateExerciseMuscle},
		{"alias of another exercise", func(e *env) []commands.MuscleReq {
			return []commands.MuscleReq{quads(e)}
		}, []commands.AliasReq{en("barbell squat")}, ports.ErrDuplicateExerciseAlias},
		{"same alias twice", func(e *env) []commands.MuscleReq { return nil },
			[]commands.AliasReq{en("split squat"), en("Split Squat")}, ports.ErrDuplicateExerciseAlias},
		{"bad language", func(e *env) []commands.MuscleReq { return nil },
			[]commands.AliasReq{{Name: "split squat", LanguageCode: "xx"}}, exercise.ErrInvalidLanguageCode},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := setup(t)
			owner := e.exercise("back squat", nil, []commands.AliasReq{en("barbell squat")})

			e.fails(&commands.CreateExerciseCommand{
				Name: "lunge", Position: "standing", Muscles: tt.muscles(e), Aliases: tt.aliases,
			}, tt.want)

			if _, err := e.read.Exercise.GetByName(bg, "lunge"); !errors.Is(err, ports.ErrExerciseNotFound) {
				t.Errorf("the half-made exercise is still there (err = %v)", err)
			}
			same(t, "aliases of the other exercise", e.aliases(owner), []string{"barbell squat us_en"})
			e.exercise("lunge", nil, nil) // the name must be free again
		})
	}
}

// ---------- update exercise ----------

func TestUpdateExerciseChangesOnlyWhatWasSent(t *testing.T) {
	e := setup(t)
	id := e.exercise("squat", []commands.MuscleReq{{MuscleID: e.quads, Activation: "primary"}}, []commands.AliasReq{en("air squat")})

	e.ok(&commands.UpdateExerciseCommand{ID: id, Description: " New Text "})
	got, err := e.read.Exercise.GetByID(bg, id)
	if err != nil {
		t.Fatal(err)
	}
	same(t, "Name", got.Name, "squat")
	same(t, "Description", *got.Description, "New Text")
	same(t, "Position", got.Position, exercise.STANDING)
	levels, _ := e.links(id)
	same(t, "muscles", levels, map[int]string{e.quads: "primary"})
	same(t, "aliases", e.aliases(id), []string{"air squat us_en"})

	resp := e.ok(&commands.UpdateExerciseCommand{ID: id, Name: " High Bar Squat ", Position: "sitting"}).(commands.UpdateExerciseResp)
	same(t, "Name", resp.Exercise.Name, "high bar squat")
	same(t, "Position", resp.Exercise.Position, exercise.SITTING)
}

func TestUpdateExerciseNames(t *testing.T) {
	e := setup(t)
	id := e.exercise("squat", nil, nil)
	e.exercise("plank", nil, []commands.AliasReq{en("front hold")})

	e.ok(&commands.UpdateExerciseCommand{ID: id, Name: " SQUAT "}) // its own name is fine
	e.fails(&commands.UpdateExerciseCommand{ID: id, Name: "Plank"}, ports.ErrDuplicateExercise)
	e.fails(&commands.UpdateExerciseCommand{ID: id, Name: "Front Hold"}, ports.ErrDuplicateExerciseAlias)
	e.fails(&commands.UpdateExerciseCommand{ID: id, Position: "banana"}, exercise.ErrInvalidPosition)
	e.fails(&commands.UpdateExerciseCommand{ID: 999, Name: "x"}, ports.ErrExerciseNotFound)

	e.ok(&commands.UpdateExerciseCommand{ID: id, Name: "   "}) // blank means not sent
	got, err := e.read.Exercise.GetByID(bg, id)
	if err != nil {
		t.Fatal(err)
	}
	same(t, "Name", got.Name, "squat")
}

func TestUpdateExerciseKeepsTheNameWhenARelationIsRejected(t *testing.T) {
	e := setup(t)
	id := e.exercise("squat", nil, nil)

	e.fails(&commands.UpdateExerciseCommand{
		ID: id, Name: "new name",
		Muscles: commands.UpdateMuscle{Add: []commands.MuscleReq{{MuscleID: 999, Activation: "primary"}}},
	}, ports.ErrMuscleNotFound)

	got, err := e.read.Exercise.GetByID(bg, id)
	if err != nil {
		t.Fatal(err)
	}
	same(t, "Name", got.Name, "squat")
}

// ---------- delete exercise ----------

func TestDeleteExercise(t *testing.T) {
	e := setup(t)
	id := e.exercise("squat", nil, nil)

	e.ok(&commands.DeleteExerciseCommand{ID: id})
	if _, err := e.bus.Send(bg, &commands.DeleteExerciseCommand{ID: id}); err == nil {
		t.Error("deleting twice should fail, or the purge date moves")
	}
	e.fails(&commands.DeleteExerciseCommand{ID: 999}, ports.ErrExerciseNotFound)
}

// ---------- update exercise muscle ----------

func TestUpdateExerciseMuscle(t *testing.T) {
	e := setup(t)
	id := e.exercise("squat", []commands.MuscleReq{{MuscleID: e.quads, Activation: "primary"}, {MuscleID: e.abs, Activation: "tertiary"}}, nil)
	_, linkIDs := e.links(id)

	// remove abs, and change quads by removing it and adding it back
	resp := e.ok(&commands.UpdateExerciseMuscleCommand{
		ExerciseID: id,
		Remove:     []int{linkIDs[e.quads], linkIDs[e.abs]},
		Add:        []commands.MuscleReq{{MuscleID: e.quads, Activation: "secondary"}, {MuscleID: e.glutes, Activation: "primary"}},
	}).(commands.UpdateExerciseMuscleResp)

	levels, _ := e.links(id)
	same(t, "muscles", levels, map[int]string{e.quads: "secondary", e.glutes: "primary"})
	if len(resp.Muscles) != 2 || resp.Muscles[0].ID == nil || resp.Muscles[1].ID == nil {
		t.Errorf("the response should hold the 2 saved links with their IDs, got %+v", resp.Muscles)
	}
}

func TestUpdateExerciseMuscleRejectsAndChangesNothing(t *testing.T) {
	type cmd = commands.UpdateExerciseMuscleCommand
	tests := []struct {
		name string
		cmd  func(e *env, id, link, otherLink int) *cmd
		want error
	}{
		{"unknown exercise", func(e *env, id, link, other int) *cmd {
			return &cmd{ExerciseID: 999}
		}, ports.ErrExerciseNotFound},
		{"muscle already linked", func(e *env, id, link, other int) *cmd {
			return &cmd{ExerciseID: id, Add: []commands.MuscleReq{{MuscleID: e.quads, Activation: "secondary"}}}
		}, ports.ErrDuplicateExerciseMuscle},
		{"unknown muscle after a valid remove", func(e *env, id, link, other int) *cmd {
			return &cmd{ExerciseID: id, Remove: []int{link}, Add: []commands.MuscleReq{{MuscleID: 999, Activation: "primary"}}}
		}, ports.ErrMuscleNotFound},
		{"bad activation after a valid remove", func(e *env, id, link, other int) *cmd {
			return &cmd{ExerciseID: id, Remove: []int{link}, Add: []commands.MuscleReq{{MuscleID: e.abs, Activation: "banana"}}}
		}, exercise.ErrInvalidActivationLevel},
		{"link of another exercise", func(e *env, id, link, other int) *cmd {
			return &cmd{ExerciseID: id, Remove: []int{other}}
		}, ports.ErrExerciseMuscleNotFound},
		{"same link removed twice", func(e *env, id, link, other int) *cmd {
			return &cmd{ExerciseID: id, Remove: []int{link, link}}
		}, ports.ErrExerciseMuscleNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := setup(t)
			req := []commands.MuscleReq{{MuscleID: e.quads, Activation: "primary"}}
			id, other := e.exercise("squat", req, nil), e.exercise("lunge", req, nil)
			_, mine := e.links(id)
			_, theirs := e.links(other)

			e.fails(tt.cmd(e, id, mine[e.quads], theirs[e.quads]), tt.want)

			for _, ex := range []int{id, other} {
				levels, _ := e.links(ex)
				same(t, "muscles after a rejected update", levels, map[int]string{e.quads: "primary"})
			}
		})
	}
}

// ---------- update alias ----------

func TestUpdateAlias(t *testing.T) {
	e := setup(t)
	id := e.exercise("squat", nil, []commands.AliasReq{en("air squat"), en("barbell squat")})

	e.ok(&commands.UpdateAliasCommand{
		ExerciseID: id,
		Remove:     []commands.AliasReq{en(" Air Squat "), en("barbell squat")},
		Add:        []commands.AliasReq{br(" Agachamento "), en("barbell squat")}, // removed and added back
	})
	same(t, "aliases", e.aliases(id), []string{"agachamento br_pt", "barbell squat us_en"})
}

func TestUpdateAliasRejectsAndChangesNothing(t *testing.T) {
	remove := []commands.AliasReq{en("air squat")}
	tests := []struct {
		name string
		cmd  commands.UpdateAliasCommand
		want error
	}{
		{"already on this exercise", commands.UpdateAliasCommand{Add: []commands.AliasReq{en("AIR squat")}}, ports.ErrDuplicateExerciseAlias},
		{"belongs to another exercise", commands.UpdateAliasCommand{Remove: remove, Add: []commands.AliasReq{en("Front Hold")}}, ports.ErrDuplicateExerciseAlias},
		{"twice in one request", commands.UpdateAliasCommand{Remove: remove, Add: []commands.AliasReq{en("x"), en("X ")}}, ports.ErrDuplicateExerciseAlias},
		{"bad language after a valid remove", commands.UpdateAliasCommand{Remove: remove, Add: []commands.AliasReq{{Name: "x", LanguageCode: "xx"}}}, exercise.ErrInvalidLanguageCode},
		{"empty name after a valid remove", commands.UpdateAliasCommand{Remove: remove, Add: []commands.AliasReq{en(" ")}}, exercise.ErrEmptyAliasName},
		{"remove something it does not have", commands.UpdateAliasCommand{Remove: []commands.AliasReq{en("nope")}}, ports.ErrExerciseAliasNotFound},
		{"remove another exercise's alias", commands.UpdateAliasCommand{Remove: []commands.AliasReq{en("front hold")}}, ports.ErrExerciseAliasNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := setup(t)
			id := e.exercise("squat", nil, []commands.AliasReq{en("air squat")})
			other := e.exercise("plank", nil, []commands.AliasReq{en("front hold")})

			cmd := tt.cmd
			cmd.ExerciseID = id
			e.fails(&cmd, tt.want)

			same(t, "aliases after a rejected update", e.aliases(id), []string{"air squat us_en"})
			same(t, "aliases of the other exercise", e.aliases(other), []string{"front hold us_en"})
		})
	}

	e := setup(t)
	e.fails(&commands.UpdateAliasCommand{ExerciseID: 999}, ports.ErrExerciseNotFound)
}

// ---------- build view ----------

func TestBuildView(t *testing.T) {
	e := setup(t)
	lats := e.muscle("lats", "back")
	id := e.exercise("squat", []commands.MuscleReq{
		{MuscleID: e.quads, Activation: "primary"},
		{MuscleID: e.abs, Activation: "tertiary"},
		{MuscleID: lats, Activation: "tertiary"},
		{MuscleID: e.glutes, Activation: "secondary"},
	}, []commands.AliasReq{en("b squat"), en("a squat")})

	want := []view.MuscleGroup{
		{Group: "back", Muscle: []view.Muscle{{Name: "lats", Activation: "tertiary"}}},
		{Group: "core", Muscle: []view.Muscle{{Name: "abs", Activation: "tertiary"}}},
		{Group: "legs", Muscle: []view.Muscle{{Name: "quads", Activation: "primary"}, {Name: "glutes", Activation: "secondary"}}},
	}

	// Go loops over maps in random order, so build it many times
	for i := 0; i < 30; i++ {
		got := e.ok(&commands.BuildViewCommand{ExerciseID: id, Create: i == 0}).(commands.BuildViewResp).Exercise
		same(t, "ID", got.ID, id)
		same(t, "Name", got.Name, "squat")
		same(t, "Position", got.Position, "standing")
		same(t, "Alias", got.Alias, []string{"a squat", "b squat"})
		same(t, "MuscleGroup", got.MuscleGroup, want)
		if t.Failed() {
			return
		}
	}

	e.ok(&commands.UpdateExerciseCommand{ID: id, Name: "front squat"})
	e.ok(&commands.BuildViewCommand{ExerciseID: id})
	stored, err := e.read.View.GetByID(bg, id)
	if err != nil {
		t.Fatal(err)
	}
	same(t, "stored Name", stored.Name, "front squat")

	e.fails(&commands.BuildViewCommand{ExerciseID: 999, Create: true}, ports.ErrExerciseNotFound)
}
