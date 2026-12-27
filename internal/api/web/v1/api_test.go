package v1_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/cheezecakee/logr"

	v1 "github.com/cheezecakee/atlas/internal/api/web/v1"
	"github.com/cheezecakee/atlas/internal/api/web/v1/handlers"
	"github.com/cheezecakee/atlas/internal/core/application/commands"
	"github.com/cheezecakee/atlas/internal/core/application/mediator"
	"github.com/cheezecakee/atlas/internal/core/application/queries"
	"github.com/cheezecakee/atlas/internal/infrastructure/db/memory"
)

// These tests send real HTTP requests through the routes, handlers, commands
// and in-memory adapter, the same way main.go wires them.

func TestMain(m *testing.M) {
	logr.Init(&logr.PlainTextFormatter{}, logr.LevelError, nil)
	os.Exit(m.Run())
}

type api struct {
	t *testing.T
	h http.Handler
}

// newAPI starts empty, then adds two muscles (1 quads, 2 abs) and two
// exercises (1 back squat, 2 plank).
func newAPI(t *testing.T) *api {
	t.Helper()
	read, write := memory.NewProvider().CreatePorts()
	commands.Init(write, read)
	queries.Init(read)
	registry := mediator.NewRegistry()
	queries.RegisterAll(registry)
	commands.RegisterAll(registry)

	a := &api{t: t, h: v1.RegisterRoutes(handlers.NewHandlerRegistry(registry))}
	a.seed("/muscle", `{"name":"Quads","group_type":"legs"}`)
	a.seed("/muscle", `{"name":"Abs","group_type":"core"}`)
	a.seed("/exercise", `{"name":"Back Squat","description":"Text.","position":"standing",
		"muscles":[{"muscle_id":1,"activation":"primary"}],
		"aliases":[{"name":"Barbell Squat","language_code":"us_en"}]}`)
	a.seed("/exercise", `{"name":"Plank","position":"prone"}`)
	return a
}

func (a *api) seed(path, body string) {
	a.t.Helper()
	if code, out := a.do("POST", path, body); code != http.StatusCreated {
		a.t.Fatalf("setup: POST %s = %d %s", path, code, out)
	}
}

func (a *api) do(method, path, body string) (int, string) {
	a.t.Helper()
	w := httptest.NewRecorder()
	a.h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w.Code, strings.TrimSpace(w.Body.String())
}

func (a *api) want(method, path, body string, status int) string {
	a.t.Helper()
	code, out := a.do(method, path, body)
	if code != status {
		a.t.Errorf("%s %s = %d, want %d\nbody: %s", method, path, code, status, out)
	}
	return out
}

func (a *api) view(id string) (name string, aliases []string, groups map[string][]string) {
	a.t.Helper()
	var resp struct {
		View struct {
			Name        string   `json:"name"`
			Alias       []string `json:"alias"`
			MuscleGroup []struct {
				Group  string `json:"group"`
				Muscle []struct {
					Name       string `json:"name"`
					Activation string `json:"activation"`
				} `json:"muscle"`
			} `json:"muscle_group"`
		}
	}
	out := a.want("GET", "/view/"+id, "", http.StatusOK)
	if err := json.Unmarshal([]byte(out), &resp); err != nil {
		a.t.Fatalf("GET /view/%s is not valid JSON: %v\n%s", id, err, out)
	}
	groups = map[string][]string{}
	for _, g := range resp.View.MuscleGroup {
		for _, m := range g.Muscle {
			groups[g.Group] = append(groups[g.Group], m.Name+" "+m.Activation)
		}
	}
	return resp.View.Name, resp.View.Alias, groups
}

// ---------- success ----------

func TestReads(t *testing.T) {
	a := newAPI(t)
	for _, path := range []string{
		"/muscle", "/muscle/1", "/muscle/group/legs",
		"/exercise/1", "/exercise/name/Back%20Squat",
		"/view", "/view/1",
	} {
		a.want("GET", path, "", http.StatusOK)
	}
}

func TestCreateExerciseReturnsTheView(t *testing.T) {
	a := newAPI(t)
	out := a.want("POST", "/exercise", `{"name":"Lunge","position":"standing"}`, http.StatusCreated)
	if !strings.Contains(out, `"name":"lunge"`) {
		t.Errorf("the response should hold the new exercise, got %s", out)
	}

	name, aliases, groups := a.view("1")
	if name != "back squat" || len(aliases) != 1 || aliases[0] != "barbell squat" {
		t.Errorf("view = %q %v", name, aliases)
	}
	if len(groups["legs"]) != 1 || groups["legs"][0] != "quads primary" {
		t.Errorf("muscle groups = %v", groups)
	}
}

func TestUpdateReturns200(t *testing.T) {
	a := newAPI(t)
	a.want("PUT", "/muscle", `{"id":2,"name":"Abdominals"}`, http.StatusOK)
	a.want("PUT", "/exercise", `{"id":1,"name":"High Bar Squat","muscles":{"add":[{"muscle_id":2,"activation":"tertiary"}]}}`, http.StatusOK)

	name, _, groups := a.view("1")
	if name != "high bar squat" || len(groups["core"]) != 1 || groups["core"][0] != "abdominals tertiary" {
		t.Errorf("the view should follow the update, got %q %v", name, groups)
	}
}

func TestDeleteReturns204WithNoBody(t *testing.T) {
	a := newAPI(t)
	for _, path := range []string{"/exercise/1", "/muscle/2"} {
		if out := a.want("DELETE", path, "", http.StatusNoContent); out != "" {
			t.Errorf("DELETE %s should have no body, got %s", path, out)
		}
	}
}

// ---------- deleting ----------

func TestDeletedExerciseIsGoneEverywhere(t *testing.T) {
	a := newAPI(t)
	a.do("DELETE", "/exercise/1", "")

	a.want("GET", "/exercise/1", "", http.StatusNotFound)
	a.want("GET", "/exercise/name/back%20squat", "", http.StatusNotFound)
	a.want("GET", "/view/1", "", http.StatusNotFound)
	// deleting it again is the caller's mistake, so 404 or 409 but never a 500
	if code, out := a.do("DELETE", "/exercise/1", ""); code != http.StatusNotFound && code != http.StatusConflict {
		t.Errorf("second DELETE /exercise/1 = %d, want 404 or 409\nbody: %s", code, out)
	}

	out := a.want("GET", "/view", "", http.StatusOK)
	if strings.Contains(out, "back squat") {
		t.Errorf("GET /view still lists the deleted exercise: %s", out)
	}
	if !strings.Contains(out, "plank") {
		t.Errorf("GET /view lost the other exercise: %s", out)
	}
}

func TestDeleteMuscleInUse(t *testing.T) {
	a := newAPI(t)
	a.want("DELETE", "/muscle/1", "", http.StatusConflict)
	a.want("GET", "/muscle/1", "", http.StatusOK)
	a.want("PUT", "/exercise", `{"id":1,"description":"still works"}`, http.StatusOK)
}

// ---------- errors ----------

func TestErrors(t *testing.T) {
	const (
		bad      = http.StatusBadRequest
		notFound = http.StatusNotFound
		conflict = http.StatusConflict
	)
	tests := []struct {
		name, method, path, body string
		status                   int
	}{
		{"muscle by ID", "GET", "/muscle/99", "", notFound},
		{"update muscle", "PUT", "/muscle", `{"id":99,"name":"x"}`, notFound},
		{"delete muscle", "DELETE", "/muscle/99", "", notFound},
		{"exercise by ID", "GET", "/exercise/99", "", notFound},
		{"exercise by name", "GET", "/exercise/name/nope", "", notFound},
		{"update exercise", "PUT", "/exercise", `{"id":99,"name":"x"}`, notFound},
		{"delete exercise", "DELETE", "/exercise/99", "", notFound},
		{"view by ID", "GET", "/view/99", "", notFound},
		{"add a muscle that does not exist", "PUT", "/exercise", `{"id":1,"muscles":{"add":[{"muscle_id":99,"activation":"primary"}]}}`, notFound},
		{"remove a link it does not have", "PUT", "/exercise", `{"id":2,"muscles":{"remove":[1]}}`, notFound},
		{"remove an alias it does not have", "PUT", "/exercise", `{"id":1,"aliases":{"remove":[{"name":"nope","language_code":"us_en"}]}}`, notFound},

		{"name taken", "POST", "/exercise", `{"name":"back squat","position":"standing"}`, conflict},
		{"name taken by an alias", "POST", "/exercise", `{"name":"barbell squat","position":"standing"}`, conflict},
		{"rename to a taken name", "PUT", "/exercise", `{"id":1,"name":"plank"}`, conflict},
		{"muscle already linked", "PUT", "/exercise", `{"id":1,"muscles":{"add":[{"muscle_id":1,"activation":"primary"}]}}`, conflict},
		{"alias of another exercise", "PUT", "/exercise", `{"id":2,"aliases":{"add":[{"name":"barbell squat","language_code":"us_en"}]}}`, conflict},

		{"broken JSON, muscle", "POST", "/muscle", `{nope`, bad},
		{"broken JSON, exercise", "POST", "/exercise", `{nope`, bad},
		{"ID is not a number", "GET", "/muscle/abc", "", bad},
		{"unknown muscle group", "POST", "/muscle", `{"name":"x","group_type":"banana"}`, bad},
		{"unknown muscle group in the path", "GET", "/muscle/group/banana", "", bad},
		{"empty muscle name", "POST", "/muscle", `{"name":" ","group_type":"legs"}`, bad},
		{"empty exercise name", "POST", "/exercise", `{"name":" ","position":"standing"}`, bad},
		{"unknown position", "POST", "/exercise", `{"name":"x","position":"banana"}`, bad},
		{"unknown activation", "POST", "/exercise", `{"name":"x","position":"standing","muscles":[{"muscle_id":1,"activation":"banana"}]}`, bad},
		{"unknown language", "POST", "/exercise", `{"name":"x","position":"standing","aliases":[{"name":"y","language_code":"xx"}]}`, bad},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := newAPI(t)
			a.want(tt.method, tt.path, tt.body, tt.status)
		})
	}
}

func TestErrorIsSentOnce(t *testing.T) {
	a := newAPI(t)
	for _, tt := range [][3]string{
		{"POST", "/exercise", `{"name":"back squat","position":"standing"}`},
		{"POST", "/exercise", `{nope`},
		{"PUT", "/exercise", `{"id":99,"name":"x"}`},
		{"PUT", "/exercise", `{nope`},
	} {
		_, out := a.do(tt[0], tt[1], tt[2])
		if lines := strings.Count(out, "\n") + 1; out == "" || lines != 1 {
			t.Errorf("%s %s %s: want one error in the body, got %d:\n%s", tt[0], tt[1], tt[2], lines, out)
		}
	}
}
