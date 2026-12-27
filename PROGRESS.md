# Atlas progress

## Parking note
Done (2026-12-27): domain, ports, in-memory adapter, all queries, all commands, and `main.go` on the memory provider. `go vet ./...` is clean. First real run worked: create a muscle, create an exercise with a muscle and an alias, read it back from `/view`. The handlers compiled without changes after the refactor. The old Postgres readers, writers and factory were deleted (still in git); only `conn.go` and `transaction.go` remain.

Also done: error codes (404, 409, 400) through `respondError` in `handlers.go`, each error sent once, success codes (201, 200, 204), soft-deleted exercises hidden in the queries, and the view removed on delete. Tests cover the commands, queries and API. Deleting a muscle that is in use is refused (409). All tests pass. The OpenAPI spec (`docs/fitrkr.yml`) matches the API and the ogen code was regenerated from it.

Next steps (yours to write):
- README, then load the sample exercises on startup (`internal/seed`, sends each entry through the bus, called from `main.go` after the commands are registered).
- Later: schema and Postgres adapter (run the same adapter tests against both), Docker compose, `RUNBOOK.md` (needs approval), real `Atlas_DB.xlsx`.

## Noted for later
- `respondError` in `handlers.go` lists every error by hand, so each new error needs a line there too. Idea: let each error carry its own kind (not found, conflict, invalid) where it is defined, so the handler only maps the kinds and never changes.
- Re-creating a soft-deleted exercise fails as a duplicate, because create checks names through the adapter, which still sees deleted ones. Before production, decide: restore the deleted one (clear its dates, rebuild its view; it keeps its ID, muscles and aliases), or make names unique only among exercises that are not deleted (a partial unique index in Postgres). Leaning towards restore.
- Typed values show as numbers in the API: `GET /muscle` returns `Group: 5` instead of `"legs"`. The same goes for position, activation and language code in the exercise and alias responses. `/view` is fine, it already uses strings, and it is the main read for clients. It only matters if a UI needs the group from `/muscle`. Preferred fix: response structs with strings at the edge, so the domain stays free of JSON.

## Decisions (in-memory adapter stretch)
- Soft delete lives in the command (read, `SoftDelete()` on the copy, `Update`). The adapter's `Delete` is a real hard delete, kept for a later purge job.
- Alias has no ID: identity is name + language code (unexported `aliasKey` in the memory package). Ports: `GetByName`, `GetByExerciseID`, `Add`, `Delete(name, language)`, `DeleteAll(exerciseID)`.
- Duplicate-alias check and name lowercasing/trimming live in the command layer (rules every adapter must obey belong to the core; database constraints are a second net).
- One `sync.RWMutex` on the shared `Store`. No in-memory transactions for the demo; the lookup/add race is accepted.
- View ID equals the exercise ID. No JSON encoding in the in-memory view store.
- Check-in confidences: alias 5, activation typed constants passed, exported-fields 4.
Refactor branch `refactor/data-model` (pushed; old version tagged `pre-refactor`). The code was stripped to exercise, alias, muscle and view (commits 9ca9f21 and 0e0e20c). Position strings are now lowercase without hyphens. `RUNBOOK.md` is not written yet (needs your approval before Stage 0 work continues).
Stage 1: Muscle domain with tests (user writes the code). Order after that: Exercise core, aliases, then the schema (one fresh first migration) and the Postgres adapter. The in-memory adapter doubles as the test fake and the later demo adapter.

## Context
- Atlas was stopped midway. Review it as unfinished work, not as a production app.
- Goal: a polished version 1 for the portfolio, with a working database and real data.
- The spreadsheet is the new database model. The old migrations are not a reference.
- `data/free-exercise-db.json`: downloaded for analysis only, not a source for Atlas data. 876 entries, 17 muscle names, 3 levels.
- Exercise features are on hold while the database is redesigned.

## Decisions
- Keep both a normalized model and a denormalized view.
- `init()` self-registration stays: each command and query registers itself, with no central list.
- Package-level `read` / `write` stays: the benefits are judged to outweigh the testing cost.
- Only add to the spreadsheet what has been explicitly chosen.
- Scope: Atlas is a standalone exercise database, not a workout app and not Fit Tracker. Sessions, goals and workout methods (HIIT, circuit, steady-state, hypertrophy) are out of scope and were removed, not parked.
- The denormalized table may have derived columns the normalized tables do not have (e.g. body region computed from the exercise's muscles).
- Build order (decided 2026-12-22): design the backend first (domain rules, then the in-memory adapter so everything runs), then write the schema from what the code actually uses. The database adapts to the domain, not the other way round. The spreadsheet is a sketch, not a contract. Reason: perfecting the schema up front is where past projects stalled.
- Domain fields stay exported (Stage 1 choice, confidence 4): unexported fields were tried before and cost too much boilerplate. Convention: build a `Muscle` through `New`; the Postgres reader must go through `New` or build from trusted rows.

### Exercise model
- Has: name, description, mechanics, laterality, body position, aliases, muscles, requirements. (Difficulty and alternatives are deferred.)
- `Mechanics` (enum `MechanicsType`: compound or isolation) and `Laterality` (enum `LateralityType`: unilateral or bilateral) are columns on `Exercise`, added 2026-12-06. Exactly one value each. Alternating exercises (alternating lunge, alternating curl) are unilateral. Rule for compound vs isolation still to be written: compound means more than one joint moves; the exact metric for borderline cases is open.
- No `type` on exercise. Category type (strength, cardio, flexibility) lives on the category.
- Alias: another name for the same exercise. Not an alternative.
- Alternative: a different exercise with the same difficulty and the same primary muscles (muscles, not muscle groups).
- Alternatives are symmetric and transitive, all members equal, assigned by hand.
- Position: how the body is placed. Seated and lying versions are different exercises. Column `BodyPosition` on `Exercise` (one value, dropdown of the 10 values in enum `BodyPositionType`), added 2026-12-06 and mirrored in the denormalized table. Values kept as they are, reordered by group: standing, sitting, kneeling, halfkneeling, quadruped (upright and on knees), prone, supine, sidelying (on the floor), hanging, inverted (suspended). Spellings stay without hyphens so the stored value is identical in the database and Go (the old code used `side-lying` in Go and `sidelying` in the database, a bug); display text comes from translations later. The mixed forms (`standing` vs `prone`) are the standard terms and stay.
- `Exercise`, `Exercise_Alias` now have `CreatedAt` and `UpdatedAt` like the other tabs. Enum names keep the `Type` suffix (`BodyPosition` enum renamed `BodyPositionType`).
- Naming fixes applied 2026-12-06 without asking (rule: keep names consistent and report): `Muscle` timestamps now `CreatedAt`/`UpdatedAt`; trailing space removed from `Exercise_Muscle.CreatedAt`.
- `Exercise_Alias.Result` removed from the working copy (header only; nobody remembers its meaning; can be added back).
- Denormalized table renamed `ExerciseView` (a read-only copy built from the other tables). `Exercise` stays the normalized table.
- `data/` added to `.gitignore`.
- Requirements: zero or more. None means body only. Cable attachments can be a choice between several. Design after difficulty.
- Machines will be added later; the model must allow for them.

### Progressions (discussed, parked)
- Separate from alternatives. Built by hand. Level 1 needs no prerequisite.
- Never progress into a lower difficulty. Same alternative set cannot sit at different levels.
- Column name idea: `ProgressionLevel` (not `Order`). Headers proposed, not yet approved.

### Level (formerly difficulty)
- Renamed from difficulty to level. Exercises have a level; the idea is that you can level up.
- Minimum 1, or possibly 0; maximum not chosen.
- Alternative sets: considering a shared set ID instead of pairs (not yet confirmed).
- Purpose: suggest a harder version of the same type of exercise (an alternative is a swap at the same difficulty). Goes hand in hand with progression.
- Plans to consult a gym coach or specialist when refining injury risk, balance and similar ratings.
- A numeric level instead of `beginner`/`advanced` labels. Labels, if any, are worked out in the front end or backend.
- Needs only a number and an order, no description.
- Wall, knee and regular push-ups have different levels.
- Later: an algorithm from strength, balance (especially core), injury risk and skill, once there is enough data (body position matters here).
- Need real exercise data (estimate of about 2,000 unique exercises, unverified) in the spreadsheet before the database.

### Progression roadmap (latest direction, supersedes the linear points above where they differ)
- No maximum level. Level is the skill needed for an exercise.
- Progressions form a roadmap: branches can split (more than two ways) and merge.
- An exercise cannot appear twice in the same progression. Ordering inside a progression is separate from level.
- Selecting an exercise shows only the paths leading to it; later, a whole family view (e.g. all push-ups).
- Harder and easier suggestions are examples of queries and filters an API client could use.

- Chosen: store links as (exercise, prerequisite exercise). Roadmap nodes are exercises, not alternative sets.
- Alternative sets (swaps) are separate from progression. Preparation can differ between two alternatives.
- "Either A or B" in a roadmap means two separate nodes that both lead to the same node.

## Muscle review
- Naming: timestamp names on `Muscle` and `Exercise_Muscle` fixed 2026-12-06. Still open: `Category.Type` vs `Muscle.MuscleGroup` follow different patterns (with the categories backlog).
- Added to the working copy on 2026-12-06 (found in muscle directories such as ExRx; not verified against Hevy or Strong): MU54 Serratus Anterior (chest), MU55 Iliopsoas, MU56 Piriformis, MU57 Popliteus (legs), MU58 Multifidus (back). Total 58.
- Cross-check done 2026-12-06 with GPT and Grok output, plus my own fetch of the Hevy and JEFIT library pages (Fitbod page showed no labels when fetched; Strong unverified by both). Hevy library filter: Chest, Shoulders, Biceps, Triceps, Upper Back, Lower Back, Lats, Forearms, Abdominals, Neck, Olympic, Quadriceps, Hamstrings, Glutes, Traps, Calves (Grok's extra Abductors/Adductors/Cardio were not on that page). JEFIT: 10 groups, 35 listed labels though its page says 38 muscles (Chest, Back, Shoulders, Biceps, Triceps, Forearms, Abs, Glutes, Thighs, Calves; regional labels such as upper/lower chest, triceps heads, inner/outer biceps, upper/lower abs, hip flexors, front shin).
- Result: no anatomical muscle missing from the list. The apps use broad groups (Hevy, Fitbod) or regions (JEFIT). The list splits deltoid heads but not triceps heads, biceps heads, upper/lower pec or upper/lower abs: open question whether to keep that granularity.
- Levator scapulae is under back (ExRx lists it there), arguably neck.

## Categories (moved to backlog, full redesign later)
Reason: categories are a separate layer on top of the exercise core and do not affect it.
- Findings: activity guidelines list aerobic, muscle-strengthening, flexibility and balance; ACSM fitness components (5 health-related, 6 skill-related). Type `cardio` was renamed `aerobic`. One source says ACSM revised the components list (not read; check).
- Current list (about 61 entries) mixes dimensions: movement patterns, body region, equipment, single-valued traits, goals. A category should fit one type.
- Proposed design: `CategoryType` table plus `Category` with a required FK to its type; exercise to category stays many-to-many. The denormalized table would merge an exercise's categories per type.
- Removed from the working copy on 2026-12-06 (workout methods or goals, out of scope): Hypertrophy, High-Intensity Interval Training, Steady-State, Circuit Training. `Interval Training` and `Conditioning` may belong with them (not decided).
- The `Category` and `Exercise_Category` tabs are still in the working copy until removal is confirmed.
- Body region (upper, lower, core, full body) is not a category: derived from muscle groups in the denormalized table. Equipment (bodyweight, free weight, machine) belongs to requirements.
- Possible exercise attributes, decide one by one later: compound or isolation, unilateral or bilateral, open or closed chain, impact. Each is single-valued only if variations are separate exercises. Tempo, focus and similar are set-level, not exercise attributes.

## Requirements (deferred feature)
Replaces the old equipment and attachment tables, whose fixed types (band, cable, plate) were too limiting. Design is a puzzle to work out later, like the skill tree; nothing is added to the sheet yet. The `Equipment` and `Exercise_Requirement` tabs are empty placeholders and the names may change.
Cases it must cover: bodyweight only; bodyweight with optional load (weighted vest, plates); cable exercise with a choice of attachment (short bar or rope); band; barbell with plates; machines (different machine types).
Direction under discussion (not decided):
- An exercise has zero or more requirement slots. A slot is required or optional and has one or more acceptable options (any one fills it; all required slots must be filled). Bodyweight only means zero slots.
- No quantities or weights: Atlas is not a tracker.
- Open: attachments and handles in the same `Equipment` table (with an extensible type lookup, not an enum) or separate tables; which attachment fits which machine (compatibility, tree-like); machines as generic machine types, not brands; naming of the tables.
- Machine exercises usually have "machine" in their name, so a slot could point at the machine types that allow the exercise.

## Movement patterns (backlog feature)
Squat, hinge, lunge, carry, push, pull (vertical and horizontal), anti-extension, anti-rotation, anti-lateral flexion. Usually one primary pattern per exercise; design later as its own feature, possibly a column or lookup.

## Denormalized read model (started in working copy)
Tab `ExerciseView` (64 formula rows, covering the 45 sample exercises; language comes later). Columns: ExerciseID, Name, Description, Mechanics, Laterality, BodyPosition, Aliases, PrimaryMuscles, SecondaryMuscles, TertiaryMuscles, UpperBody, LowerBody, Core, FullBody.
- Body flags use primary and secondary muscles (tertiary ignored). Risk: stabilizers marked secondary (e.g. erector spinae in a squat) can make an exercise count as full body. Upper = chest, back, shoulders, arms, neck; lower = legs; core = core; FullBody = upper and lower.
- Formulas read ranges up to 200 muscles and 1000 exercise and exercise-muscle rows; they only simulate what the Go read model will do. Tested with a temporary row, then cleared.

## Open questions
- Naming: difficulty level vs progression level. Are both kept?
- Alternative rule: exact difficulty number, or a threshold?
- Progression order: stored level column, or derived from difficulty?
- Later: do range of motion, tension or intent need to be considered at all? (Not added now; movement stays with category.)
- Can difficulty stay equal between two progression steps, or must it rise?
- Should two exercises be able to share a level in one progression?
- Category redesign is in the backlog (see Categories).
- Body flags: decide the rule once real exercises exist (do stabilizers count as secondary? FullBody from primary only?). Revisit after the first real exercises are entered.
- Mechanics: write the rule for borderline compound vs isolation cases.
- Static holds (plank, wall sit, dead hang) have no moving joints, so the compound rule (more than one joint moves) does not classify them. They were left out of the sample data. Decide how to treat them.
- Body flags seen in the sample data: Romanian Deadlift counts as upper and full body because erector spinae is secondary. Review when checking the data.

## Core first (decided)
Start small: a table of exercises and their own properties. The denormalized view is on hold until the core tables are solid. Difficulty column removed from the `Exercise` tab.
Build the exercise database as self-contained exercises with no relations between exercises. Core pieces: name, description, mechanics, laterality, aliases, muscles, body position. Requirements, categories and movement patterns are in the backlog.
No level/difficulty for now. Alternatives are deferred together with the skill tree.

## Later feature: levels, alternatives and progression roadmap (deferred)
Removed from the working copy of the sheet (nothing was lost): `Exercise_Alternative` tab (empty) and the `DifficultyLevel` enum column (beginner, intermediate, advanced, elite). Also cleared the stray "E" in `Exercise_Requirement`.
Decided to build the exercise database without level or progression first. Design notes above and below stay as the starting point.
- Level: numeric, no maximum; may become its own table (earlier idea was a column on exercise).
- Progression: edge table (exercise, previous exercise), UNIQUE pair, CHECK they differ, loop check in Go, recursive query to walk it. Merging branches mean either one is enough. Nodes are exercises, not alternative sets.
- Alternatives (deferred): possible rule is same primary muscles; add same level when levels exist. Alternative set design (shared set ID) is in the notes above.
- Level storage open: column on exercise, or a table (ExerciseID, Level) added later.
- Possible view: skill-tree roadmap (whole family, or only the path to one exercise).

## Later feature: multiple languages (deferred)
- Main tables hold the base language text; it is always the fallback for a missing translation.
- Translations: one translation table per table with visible text (exercise, muscle, category, equipment), key (parent ID, language code). Not one copy of every table; join tables have no text.
- Denormalized table later keyed by exercise and language code, built from the translations; the translations themselves live in the normalized side.
- Language and region are separate user settings: language picks the text, region picks units and formats.
- Aliases keep their own language code (the one exception to translation tables). Unique per language and name, case-insensitive. Not returned by the API, used for search.
- Denormalized rows: one per exercise and language, same table; missing translations copy the base text.
- Alias is an extension of exercise (cannot exist without one), so it has no ID column of its own; identified by language and name, owned by one exercise. Link tables between two standalone things (muscle, category) keep their own ID.
- Reading with fallback: one query for the exercise in the requested language and in English.
- Requirements will be designed as a self-contained feature (easy to test and edit).

## Workflow
Edit the working copy in Claude first. Once the design is solid, apply it to `Atlas_DB.xlsx` in atlas (with formulas and dropdowns tied to `Enums`). The file in atlas is the master until then.
Tab order (standing rule): `ExerciseView` first, `Enums` always last.
Next: enter real data in the working copy, then apply to the real file for review. Then redo the schema and domain layer on a refactor branch, keeping only the APIs in use now and moving the rest to the backlog.

## Sample data (working copy)
45 exercises, 245 muscle activations and 41 English aliases entered in the Claude Sheets copy on 2026-12-06 (placeholder IDs EX001 and EXMU001 formats). The muscle assignments are a compilation from general kinesiology knowledge, not verified per exercise; stabilizers are in tertiary. Names carry the equipment because requirements are deferred. To review, then apply to the real `Atlas_DB.xlsx`.

## Git state
Old version committed and tagged `pre-refactor` (commit 3857697 on `main`), pushed to GitHub over HTTPS (the SSH remote is for the NixOS machine). Work continues on branch `refactor/data-model`; remove the APIs not in use now.

## Concepts to revisit
- `CHECK` constraints
- JSONB vs `ENUM` types
- Terms: many-to-many, symmetric, transitive

## Deferred review items (backlog)
Found by reading the code. Nothing was run.

### Bugs
- [ ] `CategoryType.ToString` swaps strength and flexibility.
- [ ] Position spelling differs: Go `side-lying`, `half-kneeling`; database `sidelying`, `halfkneeling`.
- [ ] Updating an exercise without `equipment_id` clears its equipment.
- [ ] `conn.go` logs the full connection string, including any password.

### Unfinished work
- [ ] Complete the exercise feature and its components.
- [ ] Make exercise creation atomic (exercise, relations, view).
- [ ] Complete the denormalized view.
- [ ] Add domain validation and update business rules.
- [ ] Add tests.
- [ ] Add write-route authentication, or do not expose writes, before hosting.

### Design and naming
- [ ] Mediator: `Send` does not use the map that `Register` fills.
- [ ] `Registry` and `Handler` each name two different things.
- [ ] Misleading messages: `GetExerciseByIDQuery` says "equipment"; `ErrEmptyAttachmentID` says "equipment id".

## Idea inbox
- Link exercises as ordered progressions (wall, incline, knee, full push-up); these are different levels, so not alternatives.
- Integrate your own logger (update it first).
- Possibly sell access to the data later (not a version 1 goal).
- Possible switch (2026-12-22, undecided): hold an exercise's muscle activations as one map keyed by muscle with the activation level as the value, instead of separate rows. A muscle can then appear only once per exercise by construction. Several primaries per exercise stay allowed. Adding a muscle that is already in the map returns an error (e.g. muscle already added) and the caller decides; a UI could ask "switch it?" and call again. Revisit at the Exercise core stage.

- Report button or edit request for wrong exercise data.
- Backend showcase (backlog, after version 1 and a working API): a guided-scenario page next to the code, like the frontend showcase. Each scenario runs a short script (search by alias, fetch an exercise, add and remove data) and shows the request, the JSON response, the status and a short explanation, with a link to the handler and use case. Better than Swagger's try-it-out. It runs the real Go domain and handlers with a demo adapter (in-memory, seeded from the sample data) instead of Postgres; the same in-memory adapter is the test fake. Writes only touch that local in-memory data, never a real backend, so nothing public can be polluted. Rate-limit the run button. Source is open, so the schema is visible. Keep it lightweight: just a portfolio presentation, no hosted server. Likely Go compiled to WebAssembly in the visitor's browser (decide later). The domain and demo adapter must not import anything that cannot compile to WASM. Running the full thing with Postgres is explained in the README.
- Exercise demonstrations (backlog): animated GIFs made in Blender with a human figure, motion and equipment models, with the working muscles highlighted. Not real people. Stored as a media reference per exercise later. Check licences of any reused motion data or models.

## Underconfident but right
- 2026-12-24: Soft delete belongs in the command via `Update`, with the adapter `Delete` staying a hard delete. You had it right from the start.
- 2026-12-24: Duplicate-alias checks and name lowercasing belong in the command layer, not the adapter.
- 2026-12-24: `muscle_writer` did not need `WithTransaction` in the in-memory adapter.
