# skillpath

A local service that turns a developer's skills and a goal into a learning path.

**Stack:** Go. Standard library only (`net/http`, `html/template`, `encoding/json`).

Picked from the medium tier for a Python home stack. See `STACK_TIERS.md`.

## Run locally

Install Go 1.22 or newer. From this directory:

```
go run ./cmd/skillpath
```

Open http://localhost:8080. The first page is the skill profile.

The process reads `skills.json` from the working directory. The profile is stored in `data/profile.json`, which is gitignored. Override the listen address with `ADDR` (default `:8080`).

The five sections are separate pages, in this order: Profile, Gap, Path, Progress, Agent. The tab bar jumps to any page. Next and Back move one step. Saving a form brings you back to the page you submitted.

```
go test ./...
```

## What the page does

1. **Skill profile.** A display name, an experience note, years building software, and skills with a level (beginner, intermediate, or advanced) and years. Load the fictional demo profile to start from a Python developer aiming at a Go service.
2. **Gap analysis.** Each goal is a hand-written list of skill ids from `skills.json`. That file is a taxonomy: `parent_id` is not a prerequisite. Knowing a parent shortens the child step and does not remove the child. Add or remove skills on the profile, or add or remove skills on the goal.
3. **Learning path.** Missing skills are ordered parent-before-child, then by name.
4. **Progress check.** Mark a step done and the page names the next pending step. If the gap changes, finished steps that are still required stay done. The page lists what was added, removed, kept, or dropped.
5. **Agent feature.** An LLM can disagree with that order. It must return exactly the same skill ids, and nothing is reordered until you accept it.

## When the LLM call fails

The live call uses the Anthropic Messages API. Put these in the environment. Do not commit them.

| Variable | Default |
|---|---|
| `LLM_API_KEY` | empty |
| `LLM_BASE_URL` | `https://api.anthropic.com` |
| `LLM_MODEL` | `claude-haiku-5-5` |
| `LLM_TIMEOUT` | `12s` |

`.env.example` lists the same names with an empty key. Copy it to `.env`, put the key there, and run from this directory. The process loads `.env` at startup and does not override variables that are already set. `.env` is gitignored. Do not commit a real key.

## Recording the demo

About three minutes, in this order:

1. On Profile, delete any saved profile, then load the demo profile. Show the skills, levels, years, experience, and the Go service goal. Use Next to open Gap.
2. On Gap, point at PostgreSQL. SQL is already known, and the step is still required. Remove one skill from the goal, or add one. Use Next to open Path.
3. On Path, API comes before REST API because it is the parent. Use Next to open Progress.
4. On Progress, mark API done. The page names the next step. Go back to Gap, remove Docker, return to Progress, and show the notice: Docker left, and API stays done. Use Next to open Agent.
5. On Agent, ask the agent to challenge the order, then use its order. Path shows the new order.
6. On Agent, click **Show what a failed call looks like**. The reason stays on the page and the path returns to the taxonomy order.

The client retries once. These all render a reason on the page and put the path back on the taxonomy order:

- no API key
- timeout, once per attempt, using `LLM_TIMEOUT`
- an HTTP error, including a rejected key
- a response that is not a permutation of the current steps

**Show what a failed call looks like** skips the network and shows the timeout fallback, so the failure does not depend on a real outage.

## Notes

One learner, no accounts. The demo profile is fictional. Decisions are in `.worklog/README.md`. A scrubbed coding-agent transcript is in `session-log.md`.
