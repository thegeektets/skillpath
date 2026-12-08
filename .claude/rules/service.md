# Service

Go, standard library only. Module `skillpath`. The home stack is Python, and Go is the medium-distance stack in `STACK_TIERS.md`. Do not switch languages. Do not add a module dependency unless a decision says so.

- Format touched Go with `gofmt`. Run `go test ./...` from the repository root.
- If `go` is not on `PATH`, prefix the command with `$env:Path = "$env:ProgramFiles\Go\bin;$env:USERPROFILE\sdk\go\bin;" + $env:Path`.
- Run it with `go run ./cmd/skillpath` from the repository root. It listens on `:8080`.
- `skills.json` is a taxonomy: `id`, `name`, `parent_id`. A parent is not a prerequisite. Knowing a parent shortens the child step. It does not remove the child from the gap.
- The gap and the taxonomy order never call the model. The model may only return a permutation of the current steps, and the learner accepts it with "Use this order". Do not apply an agent order automatically.
- A missing key, a timeout with one retry, an HTTP error, or an invalid order stays visible on the page, and the taxonomy order comes back.
- One local learner. The profile is the gitignored file `data/profile.json`. The sample profile is fictional.
- Startup reads a gitignored `.env`. Variables already in the environment win. A missing file is ignored. Never log or commit `LLM_API_KEY`.
