# Agent notes

This service is Go, standard library only. Home stack for the tier table is Python. Go is a medium-distance stack. Do not switch languages. The same notes for Claude Code are in `.claude/rules/`.

- Format Go with `gofmt`. Run `go test ./...` from the repository root. If `go` is not on `PATH`, prepend `$env:ProgramFiles\Go\bin` and `$env:USERPROFILE\sdk\go\bin`.
- Run locally with `go run ./cmd/skillpath`. It listens on `:8080`. The page template is embedded, so restart after editing it.
- Do not add module dependencies unless the design decision says so.
- `skills.json` is a taxonomy: `id`, `name`, `parent_id`. Parent links are not prerequisites. A known parent shortens a step. It does not remove the skill from the gap.
- The gap and the taxonomy order do not call the model. The model may only permute the current steps, and the learner accepts that order. Failures stay on the page and restore the taxonomy order.
- One gitignored profile, `data/profile.json`. The sample is fictional. Load gitignored `.env`; existing environment variables win. Never log or commit `LLM_API_KEY`.
- The page shows one section at a time, in order: profile, gap, path, progress, agent. Keep every section in the HTML for the tests.
- Visual system: Plus Jakarta Sans, ink `#19343c` for type and actions, 8px corners, white cards on `#f6f7f7`. The open section is a white tab with a hairline. Do not fill buttons, badges, or the page with turquoise. Amber is only the path-change notice. Rose is only a failed model call. Do not return to a serif or a warm paper background.
- Do not commit `.env` files, API keys, tokens, or logs that contain paths, emails, or account ids.
- Do not use client project names or client data in examples, fixtures, copy, or the work log.
- When a design choice is made, add the next `D` entry to `.worklog/README.md` in the same commit as the code, and end that commit message with `Decision: Dx`. The short hash goes in a follow-up commit, also tagged `Decision: Dx`. Keep the log under 200 lines.
- On PowerShell, commit with a here-string, not a bash heredoc.
- Do not squash, rebase, force-push, or amend.
