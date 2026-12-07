# Hello, Visitor — Go + MongoDB

The Go and MongoDB implementation of [Hello, Visitor](https://github.com/danielsemmens/hello-visitor-spec): a small app built repeatedly on different tech stacks, with a shared contract and test suite proving every version behaves the same. What it must do is defined in the spec repo's [`SPEC.md`](https://github.com/danielsemmens/hello-visitor-spec/blob/main/SPEC.md) and [`openapi.yaml`](https://github.com/danielsemmens/hello-visitor-spec/blob/main/openapi.yaml).

## Run it

Requires Go 1.27.4 or later.

```
PORT=8080 go run ./cmd/server
```

```
curl -i localhost:8080/health
```

`PORT` is required; the server exits at start if it is missing.

## Test it

```
go test ./...
```

## How it's built

Every commit starts as a written plan with acceptance criteria. The plan is reviewed and approved before any code is written, the code is reviewed before it is committed, and the plan is checked in alongside the code under [`docs/plans/`](docs/plans/). Each step in each cycle includes significant conversation between developer (me) and AI (Claude) for the purpose of 1) understanding; 2) quality; 3) validation.

The code is written with AI assistance (Claude). The design decisions, reviews and acceptance criteria are mine, and the plans show how each decision was reached.

The full working agreement is in the spec repo's [`WORKFLOW.md`](https://github.com/danielsemmens/hello-visitor-spec/blob/main/docs/WORKFLOW.md). Work happens directly on `main` until the Phase 3 plan that deploys on every merge to `main`; from then on, each plan is implemented on its own branch and merged by pull request.

## Status

Phase 2: building the backend. Only `GET /health` exists so far. Nothing is deployed yet.

## License

[MIT](LICENSE)
