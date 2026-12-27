package memory_test

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/cheezecakee/logr"
	"github.com/cheezecakee/atlas/internal/core/domain/exercise"
	"github.com/cheezecakee/atlas/internal/core/domain/muscle"
	"github.com/cheezecakee/atlas/internal/core/domain/view"
	"github.com/cheezecakee/atlas/internal/core/ports"
	"github.com/cheezecakee/atlas/internal/infrastructure/db/memory"
)

// These tests describe what any adapter must do behind the ports, so the same
// scenarios can later run against the Postgres adapter.

var bg = context.Background()

// The writers log through logr, which panics until Init has been called
// (cmd/web/main.go does it at startup). LevelError keeps the test output quiet.
func TestMain(m *testing.M) {
	logr.Init(&logr.PlainTextFormatter{}, logr.LevelError, nil)
	os.Exit(m.Run())
}

func newPorts() (ports.Read, ports.Write) {
	return memory.NewProvider().CreatePorts()
}

func addMuscle(t *testing.T, w ports.Write, name, group string) muscle.Muscle {
	t.Helper()
	m, err := muscle.New(name, group)
	if err != nil {
		t.Fatalf("muscle.New(%q, %q): %v", name, group, err)
	}
	saved, err := w.Muscle.Add(bg, m)
	if err != nil {
		t.Fatalf("Muscle.Add: %v", err)
	}
	if saved.ID == nil {
		t.Fatal("Muscle.Add returned a muscle with a nil ID")
	}
	return saved
}

func addExercise(t *testing.T, w ports.Write, name string) exercise.Exercise {
	t.Helper()
	e, err := exercise.New(name, "description", "standing")
	if err != nil {
		t.Fatalf("exercise.New(%q): %v", name, err)
	}
	saved, err := w.Exercise.Add(bg, e)
	if err != nil {
		t.Fatalf("Exercise.Add: %v", err)
	}
	if saved.ID == nil {
		t.Fatal("Exercise.Add returned an exercise with a nil ID")
	}
	return saved
}

func newAlias(t *testing.T, exerciseID int, name, language string) exercise.Alias {
	t.Helper()
	a, err := exercise.NewAlias(exerciseID, name, language)
	if err != nil {
		t.Fatalf("exercise.NewAlias(%d, %q, %q): %v", exerciseID, name, language, err)
	}
	return a
}

func newLink(t *testing.T, exerciseID, muscleID int, level string) exercise.ExerciseMuscle {
	t.Helper()
	l, err := exercise.NewExerciseMuscle(exerciseID, muscleID, level)
	if err != nil {
		t.Fatalf("exercise.NewExerciseMuscle(%d, %d, %q): %v", exerciseID, muscleID, level, err)
	}
	return l
}

// ---------- muscle ----------

func TestMuscleAddGivesEachMuscleItsOwnID(t *testing.T) {
	_, w := newPorts()

	first := addMuscle(t, w, "biceps", "arms")
	firstID := *first.ID
	second := addMuscle(t, w, "triceps", "arms")

	if *second.ID == firstID {
		t.Fatalf("both muscles got ID %d", firstID)
	}
	if *first.ID != firstID {
		t.Errorf("first muscle's ID changed from %d to %d after the second Add", firstID, *first.ID)
	}
}

func TestMuscleGetByID(t *testing.T) {
	r, w := newPorts()
	saved := addMuscle(t, w, "biceps", "arms")

	got, err := r.Muscle.GetByID(bg, *saved.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Name != "biceps" {
		t.Errorf("Name = %q, want biceps", got.Name)
	}

	if _, err := r.Muscle.GetByID(bg, 9999); !errors.Is(err, ports.ErrMuscleNotFound) {
		t.Errorf("err = %v, want ErrMuscleNotFound", err)
	}
}

func TestMuscleUpdate(t *testing.T) {
	r, w := newPorts()
	saved := addMuscle(t, w, "biceps", "arms")

	saved.Name = "biceps brachii"
	if _, err := w.Muscle.Update(bg, saved); err != nil {
		t.Fatalf("Update: %v", err)
	}
	got, err := r.Muscle.GetByID(bg, *saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "biceps brachii" {
		t.Errorf("Name = %q, want the updated name", got.Name)
	}
}

func TestMuscleUpdateNotFound(t *testing.T) {
	_, w := newPorts()
	m, err := muscle.New("biceps", "arms")
	if err != nil {
		t.Fatal(err)
	}

	// nil ID: must be an error, not a panic
	if _, err := w.Muscle.Update(bg, m); !errors.Is(err, ports.ErrMuscleNotFound) {
		t.Errorf("nil ID: err = %v, want ErrMuscleNotFound", err)
	}

	missing := 9999
	m.ID = &missing
	if _, err := w.Muscle.Update(bg, m); !errors.Is(err, ports.ErrMuscleNotFound) {
		t.Errorf("unknown ID: err = %v, want ErrMuscleNotFound", err)
	}
}

func TestMuscleDelete(t *testing.T) {
	r, w := newPorts()
	saved := addMuscle(t, w, "biceps", "arms")

	if err := w.Muscle.Delete(bg, *saved.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := r.Muscle.GetByID(bg, *saved.ID); !errors.Is(err, ports.ErrMuscleNotFound) {
		t.Errorf("after Delete: err = %v, want ErrMuscleNotFound", err)
	}
	if err := w.Muscle.Delete(bg, *saved.ID); !errors.Is(err, ports.ErrMuscleNotFound) {
		t.Errorf("second Delete: err = %v, want ErrMuscleNotFound", err)
	}
}

func TestMuscleIDsAreNotReusedAfterDelete(t *testing.T) {
	_, w := newPorts()
	first := addMuscle(t, w, "biceps", "arms")
	if err := w.Muscle.Delete(bg, *first.ID); err != nil {
		t.Fatal(err)
	}
	second := addMuscle(t, w, "triceps", "arms")

	if *second.ID <= *first.ID {
		t.Errorf("new ID %d should be higher than the deleted ID %d", *second.ID, *first.ID)
	}
}

func TestMuscleGetAllIsSortedByID(t *testing.T) {
	r, w := newPorts()
	for i := 0; i < 30; i++ {
		addMuscle(t, w, "muscle", "arms")
	}

	all, err := r.Muscle.GetAll(bg)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 30 {
		t.Fatalf("len = %d, want 30", len(all))
	}
	for i := 1; i < len(all); i++ {
		if *all[i-1].ID >= *all[i].ID {
			t.Fatalf("not sorted by ID at position %d: %d then %d", i, *all[i-1].ID, *all[i].ID)
		}
	}
}

func TestMuscleGetByGroupType(t *testing.T) {
	r, w := newPorts()
	for i := 0; i < 10; i++ {
		addMuscle(t, w, "arm muscle", "arms")
		addMuscle(t, w, "leg muscle", "legs")
	}

	arms, err := r.Muscle.GetByGroupType(bg, muscle.ARMS)
	if err != nil {
		t.Fatal(err)
	}
	if len(arms) != 10 {
		t.Fatalf("len = %d, want 10", len(arms))
	}
	for i, m := range arms {
		if m.Group != muscle.ARMS {
			t.Errorf("muscle %d has group %v, want arms", i, m.Group)
		}
		if i > 0 && *arms[i-1].ID >= *m.ID {
			t.Errorf("not sorted by ID at position %d", i)
		}
	}

	// nothing in the group is an empty answer, not an error
	chest, err := r.Muscle.GetByGroupType(bg, muscle.CHEST)
	if err != nil {
		t.Fatalf("empty group: err = %v, want nil", err)
	}
	if len(chest) != 0 {
		t.Errorf("len = %d, want 0", len(chest))
	}
}

// ---------- exercise ----------

func TestExerciseAddAndGet(t *testing.T) {
	r, w := newPorts()
	saved := addExercise(t, w, "Push-Up")

	got, err := r.Exercise.GetByID(bg, *saved.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Name != "push-up" {
		t.Errorf("Name = %q, want push-up", got.Name)
	}

	if _, err := r.Exercise.GetByID(bg, 9999); !errors.Is(err, ports.ErrExerciseNotFound) {
		t.Errorf("err = %v, want ErrExerciseNotFound", err)
	}
}

func TestExerciseGetByNameIgnoresCaseAndSpaces(t *testing.T) {
	r, w := newPorts()
	saved := addExercise(t, w, "Push-Up")

	got, err := r.Exercise.GetByName(bg, "  PUSH-UP ")
	if err != nil {
		t.Fatalf("GetByName: %v", err)
	}
	if *got.ID != *saved.ID {
		t.Errorf("found ID %d, want %d", *got.ID, *saved.ID)
	}

	if _, err := r.Exercise.GetByName(bg, "squat"); !errors.Is(err, ports.ErrExerciseNotFound) {
		t.Errorf("err = %v, want ErrExerciseNotFound", err)
	}
}

func TestExerciseGetAllIsSortedByID(t *testing.T) {
	r, w := newPorts()
	for i := 0; i < 30; i++ {
		addExercise(t, w, "exercise")
	}

	all, err := r.Exercise.GetAll(bg)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i < len(all); i++ {
		if *all[i-1].ID >= *all[i].ID {
			t.Fatalf("not sorted by ID at position %d", i)
		}
	}
}

func TestExerciseUpdateNotFound(t *testing.T) {
	_, w := newPorts()
	e, err := exercise.New("squat", "", "standing")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := w.Exercise.Update(bg, e); !errors.Is(err, ports.ErrExerciseNotFound) {
		t.Errorf("nil ID: err = %v, want ErrExerciseNotFound", err)
	}

	missing := 9999
	e.ID = &missing
	got, err := w.Exercise.Update(bg, e)
	if !errors.Is(err, ports.ErrExerciseNotFound) {
		t.Errorf("unknown ID: err = %v, want ErrExerciseNotFound", err)
	}
	if got.Name != "" {
		t.Errorf("on error the returned exercise should be empty, got %q", got.Name)
	}
}

func TestExerciseSoftDeleteGoesThroughUpdate(t *testing.T) {
	r, w := newPorts()
	saved := addExercise(t, w, "squat")

	// the command reads, soft deletes the copy and stores it with Update
	saved.SoftDelete()
	if _, err := w.Exercise.Update(bg, saved); err != nil {
		t.Fatalf("Update: %v", err)
	}

	// the adapter still returns it; hiding it is the queries' job
	got, err := r.Exercise.GetByID(bg, *saved.ID)
	if err != nil {
		t.Fatalf("a soft deleted exercise must still be readable: %v", err)
	}
	if got.DeletedAt == nil || got.PurgeAt == nil {
		t.Error("DeletedAt and PurgeAt should be stored")
	}
}

func TestExerciseDeleteRemovesForGood(t *testing.T) {
	r, w := newPorts()
	saved := addExercise(t, w, "squat")

	if err := w.Exercise.Delete(bg, *saved.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := r.Exercise.GetByID(bg, *saved.ID); !errors.Is(err, ports.ErrExerciseNotFound) {
		t.Errorf("after Delete: err = %v, want ErrExerciseNotFound", err)
	}
	if err := w.Exercise.Delete(bg, *saved.ID); !errors.Is(err, ports.ErrExerciseNotFound) {
		t.Errorf("second Delete: err = %v, want ErrExerciseNotFound", err)
	}
}

// ---------- exercise muscle ----------

func TestExerciseMuscleAddGivesEachLinkItsOwnID(t *testing.T) {
	r, w := newPorts()
	links := []exercise.ExerciseMuscle{
		newLink(t, 1, 10, "primary"),
		newLink(t, 1, 11, "secondary"),
		newLink(t, 1, 12, "tertiary"),
	}

	saved, err := w.Exercise.Muscle.Add(bg, links)
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if len(saved) != 3 {
		t.Fatalf("returned %d links, want 3", len(saved))
	}

	seen := map[int]bool{}
	for i, l := range saved {
		if l.ID == nil {
			t.Fatalf("link %d came back without an ID", i)
		}
		if seen[*l.ID] {
			t.Fatalf("ID %d was given to more than one link", *l.ID)
		}
		seen[*l.ID] = true
	}

	// a second Add must not change the IDs of the first batch
	firstID := *saved[0].ID
	if _, err := w.Exercise.Muscle.Add(bg, []exercise.ExerciseMuscle{newLink(t, 2, 10, "primary")}); err != nil {
		t.Fatal(err)
	}
	if *saved[0].ID != firstID {
		t.Errorf("first link's ID changed from %d to %d", firstID, *saved[0].ID)
	}

	got, err := r.Exercise.Muscle.GetByID(bg, *saved[1].ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.MuscleID != 11 || got.Activation != exercise.SECONDARY {
		t.Errorf("stored link = %+v, want muscle 11 and secondary", got)
	}
}

func TestExerciseMuscleAddReturnsOnlyWhatWasAdded(t *testing.T) {
	_, w := newPorts()
	if _, err := w.Exercise.Muscle.Add(bg, []exercise.ExerciseMuscle{
		newLink(t, 1, 10, "primary"),
		newLink(t, 1, 11, "secondary"),
	}); err != nil {
		t.Fatal(err)
	}

	saved, err := w.Exercise.Muscle.Add(bg, []exercise.ExerciseMuscle{newLink(t, 2, 10, "primary")})
	if err != nil {
		t.Fatal(err)
	}
	if len(saved) != 1 {
		t.Errorf("returned %d links, want only the 1 just added", len(saved))
	}
}

func TestExerciseMuscleGetByID(t *testing.T) {
	r, _ := newPorts()
	if _, err := r.Exercise.Muscle.GetByID(bg, 9999); !errors.Is(err, ports.ErrExerciseMuscleNotFound) {
		t.Errorf("err = %v, want ErrExerciseMuscleNotFound", err)
	}
}

func TestExerciseMuscleGetByExerciseID(t *testing.T) {
	r, w := newPorts()
	if _, err := w.Exercise.Muscle.Add(bg, []exercise.ExerciseMuscle{
		newLink(t, 1, 10, "primary"),
		newLink(t, 2, 10, "primary"),
		newLink(t, 1, 11, "secondary"),
		newLink(t, 1, 12, "tertiary"),
	}); err != nil {
		t.Fatal(err)
	}

	got, err := r.Exercise.Muscle.GetByExerciseID(bg, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
	for i, l := range got {
		if l.ExerciseID != 1 {
			t.Errorf("link %d belongs to exercise %d, want 1", i, l.ExerciseID)
		}
		if i > 0 && *got[i-1].ID >= *l.ID {
			t.Errorf("not sorted by ID at position %d", i)
		}
	}

	none, err := r.Exercise.Muscle.GetByExerciseID(bg, 99)
	if err != nil {
		t.Fatalf("exercise without links: err = %v, want nil", err)
	}
	if len(none) != 0 {
		t.Errorf("len = %d, want 0", len(none))
	}
}

func TestExerciseMuscleDeleteSeveral(t *testing.T) {
	r, w := newPorts()
	saved, err := w.Exercise.Muscle.Add(bg, []exercise.ExerciseMuscle{
		newLink(t, 1, 10, "primary"),
		newLink(t, 1, 11, "secondary"),
		newLink(t, 1, 12, "tertiary"),
	})
	if err != nil {
		t.Fatal(err)
	}

	// delete the first two; the third must stay
	if err := w.Exercise.Muscle.Delete(bg, []int{*saved[0].ID, *saved[1].ID}); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	for _, l := range saved[:2] {
		if _, err := r.Exercise.Muscle.GetByID(bg, *l.ID); !errors.Is(err, ports.ErrExerciseMuscleNotFound) {
			t.Errorf("link %d should be gone, err = %v", *l.ID, err)
		}
	}
	if _, err := r.Exercise.Muscle.GetByID(bg, *saved[2].ID); err != nil {
		t.Errorf("third link should still exist: %v", err)
	}

	if err := w.Exercise.Muscle.Delete(bg, nil); err != nil {
		t.Errorf("deleting nothing: err = %v, want nil", err)
	}
}

// ---------- alias ----------

func TestAliasAddAndGetByName(t *testing.T) {
	r, w := newPorts()
	if _, err := w.Exercise.Alias.Add(bg, []exercise.Alias{
		newAlias(t, 1, "Press-Up", "us_en"),
		newAlias(t, 1, "Flexao", "br_pt"),
	}); err != nil {
		t.Fatal(err)
	}

	got, err := r.Exercise.Alias.GetByName(bg, "press-up", exercise.US_EN)
	if err != nil {
		t.Fatalf("GetByName: %v", err)
	}
	if got.ExerciseID != 1 {
		t.Errorf("ExerciseID = %d, want 1", got.ExerciseID)
	}

	// the same name in another language is a different alias
	if _, err := r.Exercise.Alias.GetByName(bg, "press-up", exercise.BR_PT); !errors.Is(err, ports.ErrExerciseAliasNotFound) {
		t.Errorf("other language: err = %v, want ErrExerciseAliasNotFound", err)
	}
}

func TestAliasGetByExerciseID(t *testing.T) {
	r, w := newPorts()
	if _, err := w.Exercise.Alias.Add(bg, []exercise.Alias{
		newAlias(t, 1, "press-up", "us_en"),
		newAlias(t, 2, "chin-up", "us_en"),
		newAlias(t, 1, "floor press", "us_en"),
		newAlias(t, 1, "flexao", "br_pt"),
	}); err != nil {
		t.Fatal(err)
	}

	got, err := r.Exercise.Alias.GetByExerciseID(bg, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
	for i, a := range got {
		if a.ExerciseID != 1 {
			t.Errorf("alias %q belongs to exercise %d, want 1", a.Name, a.ExerciseID)
		}
		if i > 0 && got[i-1].Name > a.Name {
			t.Errorf("not sorted by name: %q before %q", got[i-1].Name, a.Name)
		}
	}

	none, err := r.Exercise.Alias.GetByExerciseID(bg, 99)
	if err != nil {
		t.Fatalf("exercise without aliases: err = %v, want nil", err)
	}
	if len(none) != 0 {
		t.Errorf("len = %d, want 0", len(none))
	}
}

func TestAliasDelete(t *testing.T) {
	r, w := newPorts()
	if _, err := w.Exercise.Alias.Add(bg, []exercise.Alias{
		newAlias(t, 1, "press-up", "us_en"),
		newAlias(t, 1, "flexao", "br_pt"),
	}); err != nil {
		t.Fatal(err)
	}

	if err := w.Exercise.Alias.Delete(bg, "press-up", exercise.US_EN); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := r.Exercise.Alias.GetByName(bg, "press-up", exercise.US_EN); !errors.Is(err, ports.ErrExerciseAliasNotFound) {
		t.Errorf("after Delete: err = %v, want ErrExerciseAliasNotFound", err)
	}
	if _, err := r.Exercise.Alias.GetByName(bg, "flexao", exercise.BR_PT); err != nil {
		t.Errorf("the other alias must stay: %v", err)
	}
	if err := w.Exercise.Alias.Delete(bg, "press-up", exercise.US_EN); !errors.Is(err, ports.ErrExerciseAliasNotFound) {
		t.Errorf("second Delete: err = %v, want ErrExerciseAliasNotFound", err)
	}
}

func TestAliasDeleteAllOnlyTouchesOneExercise(t *testing.T) {
	r, w := newPorts()
	if _, err := w.Exercise.Alias.Add(bg, []exercise.Alias{
		newAlias(t, 1, "press-up", "us_en"),
		newAlias(t, 1, "flexao", "br_pt"),
		newAlias(t, 2, "chin-up", "us_en"),
	}); err != nil {
		t.Fatal(err)
	}

	if err := w.Exercise.Alias.DeleteAll(bg, 1); err != nil {
		t.Fatalf("DeleteAll: %v", err)
	}

	gone, err := r.Exercise.Alias.GetByExerciseID(bg, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(gone) != 0 {
		t.Errorf("exercise 1 still has %d aliases", len(gone))
	}
	kept, err := r.Exercise.Alias.GetByExerciseID(bg, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) != 1 {
		t.Errorf("exercise 2 has %d aliases, want 1", len(kept))
	}
}

// ---------- view ----------

func newView(id int, name string) view.View {
	now := time.Now()
	return view.NewExerciseView(id, name, "description", "standing", nil, now, now, nil, nil, []string{"alias"})
}

func TestViewAddAndGet(t *testing.T) {
	r, w := newPorts()
	if _, err := w.View.Add(bg, newView(5, "squat")); err != nil {
		t.Fatalf("Add: %v", err)
	}

	got, err := r.View.GetByID(bg, 5)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Name != "squat" {
		t.Errorf("Name = %q, want squat", got.Name)
	}

	if _, err := r.View.GetByID(bg, 9999); !errors.Is(err, ports.ErrExerciseNotFound) {
		t.Errorf("err = %v, want ErrExerciseNotFound", err)
	}
}

func TestViewUpdateAndDelete(t *testing.T) {
	r, w := newPorts()
	if _, err := w.View.Update(bg, newView(5, "squat")); !errors.Is(err, ports.ErrExerciseNotFound) {
		t.Errorf("Update before Add: err = %v, want ErrExerciseNotFound", err)
	}

	if _, err := w.View.Add(bg, newView(5, "squat")); err != nil {
		t.Fatal(err)
	}
	if _, err := w.View.Update(bg, newView(5, "back squat")); err != nil {
		t.Fatalf("Update: %v", err)
	}
	got, err := r.View.GetByID(bg, 5)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "back squat" {
		t.Errorf("Name = %q, want the updated name", got.Name)
	}

	if err := w.View.Delete(bg, 5); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := w.View.Delete(bg, 5); !errors.Is(err, ports.ErrExerciseNotFound) {
		t.Errorf("second Delete: err = %v, want ErrExerciseNotFound", err)
	}
}

func TestViewGetAllIsSortedByID(t *testing.T) {
	r, w := newPorts()
	for _, id := range []int{9, 3, 7, 1, 5, 8, 2, 6, 4, 10} {
		if _, err := w.View.Add(bg, newView(id, "exercise")); err != nil {
			t.Fatal(err)
		}
	}

	all, err := r.View.GetAll(bg)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 10 {
		t.Fatalf("len = %d, want 10", len(all))
	}
	for i := 1; i < len(all); i++ {
		if all[i-1].ID >= all[i].ID {
			t.Fatalf("not sorted by ID at position %d", i)
		}
	}
}

// ---------- concurrency (run with -race) ----------

func TestConcurrentWritesAndReads(t *testing.T) {
	r, w := newPorts()
	const n = 50

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(3)
		go func() {
			defer wg.Done()
			m, err := muscle.New("muscle", "arms")
			if err != nil {
				t.Error(err)
				return
			}
			if _, err := w.Muscle.Add(bg, m); err != nil {
				t.Error(err)
			}
		}()
		go func() {
			defer wg.Done()
			if _, err := r.Muscle.GetAll(bg); err != nil {
				t.Error(err)
			}
		}()
		go func() {
			defer wg.Done()
			if _, err := r.Muscle.GetByGroupType(bg, muscle.ARMS); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()

	all, err := r.Muscle.GetAll(bg)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != n {
		t.Fatalf("len = %d, want %d", len(all), n)
	}
	seen := map[int]bool{}
	for _, m := range all {
		if seen[*m.ID] {
			t.Fatalf("ID %d was given twice", *m.ID)
		}
		seen[*m.ID] = true
	}
}
