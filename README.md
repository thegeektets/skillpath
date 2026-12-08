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

Save a profile, or load the fictional demo profile. The page stores skills, a level, years, an experience note, and a goal. The gap lists what that goal still needs. Add or remove skills on the profile, or add or remove skills on the goal. Knowing a parent skill shortens the child step and does not hide it.

The profile is written to `data/profile.json`. That directory is gitignored.

The learning path orders the missing skills: a parent comes first when it is also missing, and the rest are ordered by name. Mark a step done to see what comes next. If you add or remove a skill, finished steps that are still on the path stay done, and the page says what was added or removed.

The agent is not in this revision yet. See `.worklog/README.md`.
