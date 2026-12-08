# skillpath

A local service that stores a developer's skills and a goal, then shows the gap and a learning path.

**Stack:** Go (standard library `net/http` and `html/template`).

Picked from the medium tier for a Python home stack. See `STACK_TIERS.md`.

## Run locally

Install Go 1.22 or newer. From this directory:

```
go run ./cmd/skillpath
```

Open http://localhost:8080

The process reads `skills.json` from the working directory. Run it from the repository root.

## What works so far

The server starts and serves the page shell. Profile storage, gap analysis, the learning path, progress, and the agent feature are not in this revision yet. See `.worklog/README.md` for the decisions so far.
