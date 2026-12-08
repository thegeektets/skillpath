# Agent notes

This service is Go, standard library only. Home stack for the tier table is Python. Go is a medium-distance stack. Do not switch languages.

- Format Go with `gofmt`. Run `go test ./...` from the repository root.
- Do not add module dependencies unless the design decision says so.
- `skills.json` is a taxonomy: `id`, `name`, `parent_id`. Parent links are not prerequisites. The file has no "requires" edges.
- Do not commit `.env` files, API keys, tokens, or logs that contain paths, emails, or account ids.
- Do not use client project names or client data in examples, fixtures, or copy.
- When a design choice is made, add the next `D` entry to `.worklog/README.md` in the same commit as the code, and end that commit message with `Decision: Dx`.
- Do not squash, rebase, or force-push.
