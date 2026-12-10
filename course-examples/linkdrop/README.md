# Linkdrop

The example service built in the course
[Go TDD with Testcontainers](https://corentings.dev/courses/go-tdd-testcontainers/).
Each commit on this folder matches the end of one lesson.

Linkdrop saves links: `POST /links` with `{"url": "...", "note": "..."}`,
`GET /links` to list them, newest first.

Needs Go 1.26 or later. The container tests need Docker or a compatible runtime.

## Run the tests

```sh
go test -short ./...   # fast: no container starts
go test ./...          # everything, with Postgres in a container
```

## Run the service

```sh
DATABASE_URL='postgres://user:pass@localhost:5432/linkdrop?sslmode=disable' go run ./cmd/linkdrop
```
