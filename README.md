# Atlas

An exercise database and REST API in Go, with muscles, activation levels and aliases. Built to explore clean architecture.

## Features

- Exercises with a description, a body position and the muscles they train
- An activation level for each muscle: primary, secondary or tertiary
- Aliases per language, so "barbell squat" and "back squat" can be the same exercise
- A combined view that returns everything about an exercise in one response
- Soft delete for exercises
- OpenAPI spec with a docs page

## Getting started

You need Go 1.26 or newer. There is no database to set up: data is kept in memory, so it starts empty and is gone when the server stops.

```bash
git clone https://github.com/cheezecakee/atlas.git
cd atlas
go run ./cmd/web
```

The API runs at `http://localhost:8080/api/v1` and the docs page is at `http://localhost:8080/api/v1/docs/`. The message about a missing `.env` file can be ignored.

### Example

Create a muscle, then an exercise that uses it:

```bash
curl -X POST http://localhost:8080/api/v1/muscle \
  -H "Content-Type: application/json" \
  -d '{"name": "quadriceps", "group_type": "legs"}'

curl -X POST http://localhost:8080/api/v1/exercise \
  -H "Content-Type: application/json" \
  -d '{
    "name": "back squat",
    "description": "Squat with the bar across your upper back.",
    "position": "standing",
    "muscles": [{"muscle_id": 1, "activation": "primary"}],
    "aliases": [{"name": "barbell squat", "language_code": "us_en"}]
  }'
```

Then read it back:

```bash
curl http://localhost:8080/api/v1/view/1
```

```json
{
  "View": {
    "id": 1,
    "name": "back squat",
    "description": "Squat with the bar across your upper back.",
    "position": "standing",
    "alias": ["barbell squat"],
    "muscle_group": [
      {
        "group": "legs",
        "muscle": [{"name": "quadriceps", "activation": "primary"}]
      }
    ],
    "created_at": "2026-12-27T17:05:10.976977-03:00",
    "updated_at": "2026-12-27T17:05:10.976977-03:00",
    "deleted_at": null,
    "purge_at": null
  }
}
```

## Architecture

Atlas uses ports and adapters, with commands and queries kept separate (CQRS).

| Layer | Folder | What it does |
| --- | --- | --- |
| Domain | `internal/core/domain` | Exercises, muscles and views, and the rules for valid values |
| Ports | `internal/core/ports` | The read and write interfaces the application depends on |
| Application | `internal/core/application` | Commands change data, queries read it, and a mediator sends each one to its handler |
| Infrastructure | `internal/infrastructure/db` | Storage adapters that implement the ports |
| API | `internal/api/web` | HTTP routes and handlers, using chi |

The application only knows the interfaces in `ports`, never the storage behind them. The in-memory adapter in `internal/infrastructure/db/memory` is the working example. Another store needs the same interfaces, and is swapped in from `cmd/web/main.go`.

## Status

Version 1 runs on the in-memory adapter. Next is a PostgreSQL adapter, so data is kept between runs.

Run the tests with:

```bash
go test ./...
```

## Contributing

This is a personal project, but bug reports and suggestions are welcome as GitHub issues.

## License

[MIT](LICENSE)

## Use of AI

I designed Atlas and wrote the application code myself. The architecture, the patterns, the naming and every design decision are mine.

I used Claude as a reviewer and assistant. It wrote the test files, the OpenAPI spec and this README.
