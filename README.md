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

Pick a goal on the home page. The gap lists the skills that goal needs, using `skills.json` as a taxonomy. Knowing a parent skill is a head start, not a reason to hide the child. The profile, adding and removing skills, the ordered path, progress, and the agent are not stored yet. See `.worklog/README.md`.
