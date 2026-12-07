# 0001 — Go skeleton with a health endpoint

- **Repo:** hello-visitor-go-mongo
- **Status:** Approved
- **Date:** 2026-12-06
- **Commit message:** `0001-skeleton: feat(skeleton): add Go module, /health endpoint, README and license`

## Context

`hello-visitor-spec` is at spec `0.4.0`: `SPEC.md`, `openapi.yaml`, `i18n/` and `moderation/` are done (Phase 1, except the conformance suite, which is built alongside this stack's endpoints). Phase 2 of the roadmap is the first backend: Go with MongoDB, in this repo. The repo exists on GitHub (public, topics `hello-visitor`, `go`, `mongodb`) with no commits other than the plan-only commit that adds this plan and the template.

## Goal

The repo holds a Go module that builds, tests and runs with no third-party dependencies, serving `GET /health` as the spec describes it, plus the README, license and ignore file every later plan builds on.

## Concepts

- **Go modules.** `go.mod` names the module (its import path, `github.com/danielsemmens/hello-visitor-go-mongo`) and the minimum Go version (`go 1.27.4`, which is what `go mod init` writes with the installed toolchain). `go.sum` records a cryptographic hash of every dependency's source, checked against Go's public checksum database the first time a dependency is downloaded, so a later build can't silently get different code. With no dependencies there is nothing to record, so this commit has no `go.sum`; it appears with the first dependency (the MongoDB driver). Alternative: add the driver now so `go.sum` exists from the start. Rejected because an unused dependency would be pinned before anything uses it, and Go removes unused requirements on the next `go mod tidy` anyway.
- **Standard library only.** Since Go 1.22, `net/http`'s `ServeMux` matches method and path patterns (`"GET /health"`, `"PATCH /api/v1/visits/{id}"`) and returns `405 Method Not Allowed` with an `Allow` header for a known path with the wrong method. That covers everything the spec's seven endpoints need, so no router (chi, gorilla/mux, gin, echo) is needed. Fewer dependencies mean less to audit and update, and the code shows the standard library is enough. Trade-off: middleware chaining (logging, request IDs, CORS) is written by hand in later plans; it is a few lines each.
- **Layout: `cmd/server/` for the program, `internal/` for the rest.** `cmd/server/main.go` only reads config and starts the server; handlers live in `internal/httpapi/`. Go refuses to let another module import anything under `internal/`, so the package's API can change freely. Later plans add `internal/` packages (greeting, store, moderation) beside it. Alternative: a single `main.go` at the root, which is simpler now but has to be split as soon as there's a second concern, and that move would then be its own commit.
- **`/health` without a database.** The spec's `Health` schema is `{"status": "ok" | "unavailable", "checks": {<dependency>: "ok" | "unavailable"}}`. With no dependencies yet, the honest answer is `{"status":"ok","checks":{}}`, which matches the schema. The `mongodb` check is added in the plan that connects to the database, and from then on `/health` can return `503`.
- **An `http.Server` with timeouts, not `http.ListenAndServe`.** `http.ListenAndServe` has no timeouts, so a client that opens a connection and sends headers very slowly holds it open indefinitely (a "slowloris" attack). Building an `http.Server` with `ReadHeaderTimeout` (and read, write and idle timeouts) closes that from the first commit. Graceful shutdown on SIGTERM (spec 6) is left for a later plan.
- **`PORT` is required.** The spec lists `PORT` as a required environment variable, and Cloud Run sets it. The server exits with an error naming the variable if it is unset or not a number, rather than guessing a default, so a misconfigured deploy fails at start instead of listening on the wrong port. Running locally therefore means `PORT=8080 go run ./cmd/server`.
- **`httptest`.** The standard library's `net/http/httptest` calls a handler in memory, without opening a port, so the handler test is fast and needs nothing running.

## Scope

- `go.mod` from `go mod init github.com/danielsemmens/hello-visitor-go-mongo`.
- `cmd/server/main.go`: reads `PORT`, builds an `http.Server` with timeouts around the `internal/httpapi` handler, listens, and exits non-zero on error.
- `internal/httpapi/httpapi.go`: a `New()` function returning an `http.Handler` (a `ServeMux`) with `GET /health` returning `200`, `Content-Type: application/json` and `{"status":"ok","checks":{}}`.
- `internal/httpapi/httpapi_test.go`: tests that `GET /health` returns that status, content type and body, and that `POST /health` returns `405`.
- `.gitignore`: built binaries (`/bin/`, `/server`), test and coverage output, `.env` and `*.env` except `example.env`, `.idea/`, `.DS_Store`.
- `LICENSE`: MIT, the same text as `hello-visitor-spec`.
- `README.md`: what the repo is, a link to the spec repo and its `WORKFLOW.md`, how to run and test it, status (Phase 2, nothing deployed), the AI-assistance statement (the same wording as the spec repo's README), a note that work happens on `main` until the Phase 3 plan that deploys on merge, and the license.
- This plan set to Done.

## Out of scope

- The MongoDB driver, `DATABASE_URL`, and the `mongodb` health check.
- Every other endpoint, and whether to generate code from `openapi.yaml` (oapi-codegen): decided in the first plan that adds API endpoints.
- Request IDs, `X-Content-Type-Options`, JSON logging, CORS, `404` problem responses for unknown paths, and graceful shutdown: each in a later plan.
- Dockerfile, CI and deployment (Phases 2–3).
- The outline plans for the rest of Phases 2–3: a separate plan-only commit after this one.

## Acceptance criteria

1. `go build ./...`, `go vet ./...` and `go test ./...` succeed, and `gofmt -l .` prints nothing.
2. `go.mod` has no `require` lines and there is no `go.sum`.
3. With `PORT=8080 go run ./cmd/server` running, `curl -i localhost:8080/health` returns `200`, `Content-Type: application/json`, and a body that parses as `{"status":"ok","checks":{}}`.
4. `curl -i -X POST localhost:8080/health` returns `405` with an `Allow` header that includes `GET`.
5. With `PORT` unset, `go run ./cmd/server` exits non-zero with a message naming `PORT`.
6. The README contains the AI-assistance statement and links to `hello-visitor-spec` and its `WORKFLOW.md`.
7. The implementation commit's message is exactly the one in this plan's header, has no `Co-Authored-By` line, and marks this plan Done.
8. After the push, `main` on GitHub has two commits: the plan-only commit and the implementation commit.

Criteria 1–5 are checked locally before the commit; 6–8 after the push, against GitHub.

## Steps

1. Daniel creates the GitHub repo and clones it to `~/Code/hello-visitor-go-mongo` (done).
2. Claude writes this plan and the template; Daniel commits and pushes them as `plan(skeleton): add 0001-skeleton`.
3. Daniel reviews the plan and sets it to Approved.
4. Claude runs `go mod init`, writes the files above, and runs criteria 1–5, reporting the output.
5. Daniel reviews the diff and sets the plan to Done.
6. Daniel commits and pushes with the commands Claude gives.
7. Claude checks criteria 6–8 against GitHub and reports each one.

## Open questions

None. Decisions (Daniel, 2026-12-06):

1. **Standard library only, no router?** Decided: standard library only (`net/http`'s `ServeMux`), no router.
2. **`cmd/server/` + `internal/` layout, or one `main.go` at the root?** Decided: `cmd/server/` + `internal/`.
3. **`PORT` required, or default to `8080` locally?** Decided: required; the server exits at start if it is unset or invalid.
