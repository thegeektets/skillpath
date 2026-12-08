# Work log

Decisions for skillpath. Each one landed in the same commit as the code that carries it out. Commit messages end with `Decision: Dx`.

No names, emails, or account ids in this file.

## About your build

| | |
|---|---|
| Stack you built in | Go (standard library) |
| Interface (API, CLI, UI, other) | Server-rendered UI on `net/http` |
| Coding agent(s) and model(s) | Cursor, Grok 4.7 |
| LLM used in the agent feature | Anthropic Messages API. Model from `LLM_MODEL`, default `claude-haiku-5-5`. The key stays in the environment. |
| Extensions built, if any | None |

Home stack is Python. Go is on the medium list in `STACK_TIERS.md`.

## Decisions

### D1. One standard-library HTTP server

- **When:** day 5
- **Area:** architecture, interface
- **Context:** Nothing was built yet. The demo is a screen recording of five capabilities, and the score depends on idiomatic Go. The starter kit is not a service.
- **Options considered:** a CLI; a third-party router and template stack; one `net/http` binary with `html/template`.
- **Choice:** one binary, standard library only, server-rendered pages.
- **Why:** A page is readable in a short recording. The standard library is the usual Go style for a service this size, and it avoids pretending framework habits are ours. Trade-off: no client-side app and no asset build.
- **Agent's role:** The agent was told to scaffold this module, keep the dependency list empty, and use pages rather than a JSON-only API.
- **Commits:** `27ee5d7`
- **Looking back:** Same choice with more time. A JSON API beside the pages would still be standard library.

### D2. Hand-written goals, parent links as a head start

- **When:** day 5
- **Area:** data
- **Context:** `skills.json` is a flat taxonomy of 100 skills. `parent_id` says where a skill sits (TypeScript under JavaScript, PostgreSQL under SQL). It has no prerequisite edges, so the service has to decide what a goal requires.
- **Options considered:** ask an LLM to propose required skill ids and drop any id that is not in the tree; write the goal-to-skill map by hand and use parent links only as a head start.
- **Choice:** a hand-written catalog of roles, projects, and stacks. Knowing a parent shortens the child step. It does not remove the child from the gap.
- **Why:** The gap has to stay up when the LLM call fails, and the ids are easy to test against the file. Trade-off: a goal that is not in the catalog cannot be invented yet. People can still add and remove skills once a profile exists. Letting the model invent the gap would make the failure path the whole feature.
- **Agent's role:** The agent was told the file is a tree, not a graph of requirements, and was corrected away from treating `parent_id` as "requires".
- **Commits:** `9553511`
- **Looking back:** Same split. An LLM goal parser would be an extension on top of this catalog, not a replacement.

### D3. Store one profile in a JSON file

- **When:** day 5
- **Area:** data, interface
- **Context:** The profile has to keep skills, levels, experience, and a goal. Gap analysis also has to let someone add or remove skills, and those edits have to survive a refresh.
- **Options considered:** SQLite; an in-memory map; one JSON file for a single local learner.
- **Choice:** `data/profile.json`, written atomically, and gitignored.
- **Why:** There is nothing to install, and the file holds no secrets. One learner is enough for a local demo. Trade-off: it is not a multi-user service.
- **Agent's role:** The agent wrote the store and the forms. The sample profile is fictional: a Python developer aiming at a Go service. No client data.
- **Commits:** `e4f3ae5`
- **Looking back:** Same choice at this deadline. Named accounts would be an extension.

### D4. Order steps from the taxonomy

- **When:** day 5
- **Area:** data
- **Context:** Gap analysis is a set. The learning path has to be a sequence, and the file still has no prerequisite edges.
- **Options considered:** keep the catalog's list order; sort by name only; put a parent before its child when both are missing, and use the name as the tie-break.
- **Choice:** parent before child, then name.
- **Why:** The sequence uses the tree without inventing requirements. A parent that is not in the gap does not block the child. Trade-off: the name tie-break is arbitrary, which is the thing the agent feature can argue with.
- **Agent's role:** The agent wrote the ordering and a test where Express.js follows Node.js and JavaScript. The page renders that order directly.
- **Commits:** `f1b511f`
- **Looking back:** Same rule. A hand-tuned order per goal would drift away from the tree.

### D5. Keep finished steps when the path moves

- **When:** day 5
- **Area:** data, interface
- **Context:** A learner can mark a step done and needs to see what comes next. Adding or removing a skill, or switching goals, changes the path while some steps are already done.
- **Options considered:** forget finished steps whenever the gap changes; rebuild the whole path and drop every checkmark; keep finished steps that are still in the gap and say which steps were added, removed, or dropped.
- **Choice:** keep the checkmarks that still apply, and show the diff. The first path is not called a change. The same set of skills keeps its order.
- **Why:** The useful question is "what happens to my progress", not "start over". Trade-off: a finished step that leaves the goal is cleared, so the checkmark is not a permanent skill on the profile. Adding the skill to the profile is a separate action.
- **Agent's role:** The agent implemented the reconcile function and the mark-done controls. A test marks API done, removes Docker, and checks that API stays done and Docker is reported as removed.
- **Commits:** `b12a0c1`
- **Looking back:** Same rule. I would also write the change into a short history instead of keeping only the latest one.

### D6. The agent reorders, or the page says the call failed

- **When:** day 5
- **Area:** agent setup
- **Context:** The agent has to change the experience, and a failed model call has to be visible. The gap already works with no network.
- **Options considered:** let the model invent required skills; let it only argue about the order of the current steps. On failure, log it and keep going, or show the reason and return to the taxonomy order.
- **Choice:** the model may only return a permutation of the current steps. The learner accepts that order. Empty key, timeout with one retry, HTTP errors, and an invalid order all show a reason and restore the taxonomy order. A button simulates the timeout without a network call.
- **Why:** A bad response cannot add a skill that is not on the path. The demo can show the failure without waiting for a real outage. Trade-off: the model cannot invent a goal that is not in the catalog.
- **Agent's role:** The coding agent wrote the client, the permutation check, and the fallback copy. The failure text is on the page, not only in the log.
- **Commits:** `c09f161`
- **Looking back:** Same split. A second model call that drafts a custom goal would be an extension on top of this.

### D7. Read the model key from a gitignored .env

- **When:** day 5
- **Area:** tooling, agent setup
- **Context:** The live agent call needs `LLM_API_KEY` during the recording. The key must not be committed. Setting it by hand in every new shell is easy to skip.
- **Options considered:** environment variables only; read a gitignored `.env` at startup when the variable is not already set.
- **Choice:** load `.env` from the working directory. Variables already in the environment win. A missing file is ignored.
- **Why:** `.env.example` is already in the repo and `.env` is gitignored, so the key stays out of history. Trade-off: a small parser instead of a library, so the module stays on the standard library.
- **Agent's role:** The agent added the loader and a test that an existing variable is not replaced. No key was written into the repo.
- **Commits:** `4647339`
- **Looking back:** Same choice. A dotenv library would not be worth a dependency for four variables.

### D8. Restyle the page in the existing template

- **When:** day 5
- **Area:** interface
- **Context:** The first page was a stack of plain forms. The recording is what gets judged, so the five sections need to read as separate parts of one page.
- **Options considered:** a CSS framework; leave the browser's default form look; write the layout in the template that is already embedded.
- **Choice:** custom CSS in that template. Numbered sections, cards for skills and steps, a dark next-step panel, and a banner when the model call fails.
- **Why:** A framework would add a dependency, which D1 already ruled out. Trade-off: the page is one column, which is enough for the recording.
- **Agent's role:** The agent restyled the template and checked the loaded profile, gap, path, progress, and failure banner in the browser. Forms, headings, and the hooks the tests look for stayed the same.
- **Commits:** `5ac8ee2`
- **Looking back:** Same choice. A second column on a wide screen would be polish, not a different decision.

### D9. Show the five sections as ordered pages

- **When:** day 5
- **Area:** interface
- **Context:** After the restyle, the five sections were still one long scroll. The recording walks them in order: profile, gap, path, progress, then the agent.
- **Options considered:** leave the scroll; switch sections with client script; give each section its own address and keep the others in the document.
- **Choice:** `/?page=` selects the visible section. A tab bar and a Next button follow that order. A form comes back to the section that submitted it. The introduction is only on the first page.
- **Why:** One section fills the screen, and the page still works with no script. The other sections stay in the HTML, so the checks that read the whole document still see every heading. Trade-off: the gap and the path are not on screen together.
- **Agent's role:** The agent added the page query, the tabs, and the pager, then opened profile, gap, and progress in the browser. A save from the gap returns to the gap.
- **Commits:** `4198ff2`
- **Looking back:** Same split. Two sections side by side would need a wider layout than the recording uses.

### D10. Use the same teal and turquoise as the other screens

- **When:** day 5
- **Area:** interface
- **Context:** The first restyle was warm paper and a serif. The other interfaces use deep teal type, turquoise for the action, aqua for the selected state, and a sans-serif.
- **Options considered:** keep the paper layout; pull in a component library; retint this template to that palette and those shapes.
- **Choice:** the same template. Plus Jakarta Sans, turquoise buttons with 8px corners, an aqua tab for the open section, and a white bar. The five pages stay in the same order.
- **Why:** The recording should look like the rest of the work. A library would add a dependency, which D1 ruled out. Trade-off: the typeface is requested from the network, and Segoe UI is the fallback.
- **Agent's role:** The agent compared the other stylesheets and restyled this page, then checked the profile and progress pages in the browser.
- **Commits:** `fcfd3a9`
- **Looking back:** Same palette. A shared stylesheet would only matter if this service grew a second page.

### D11. Keep the page quiet

- **When:** day 5
- **Area:** interface
- **Context:** The teal and turquoise restyle put the accent on the buttons, the section numbers, the open tab, the badges, and the page wash. The screen read as one bright green.
- **Options considered:** leave the accent on every control; keep turquoise for the primary action only; drop the accent fill and use the ink for actions.
- **Choice:** ink for buttons, the next control, and a finished step. The page background is a flat neutral. Amber stays on a path change. Rose stays on a failed model call.
- **Why:** The sections should be readable in a recording without the accent competing with the text. Trade-off: a primary button no longer pops the way a bright accent does.
- **Agent's role:** The agent removed the turquoise fills and checked the profile and progress pages.
- **Commits:** `e3b79eb`
- **Looking back:** Same restraint. A single accent on the next-step label would be enough if the page ever feels too flat.

### D12. Call Anthropic for the reorder

- **When:** day 5
- **Area:** agent setup
- **Context:** The agent called an OpenAI-compatible chat endpoint. The key on hand is an Anthropic key, and Haiku 5.5 is the small model for a short reorder.
- **Options considered:** keep the OpenAI request shape; send the Anthropic key to that endpoint; call the Messages API directly.
- **Choice:** `POST /v1/messages` with `x-api-key` and `anthropic-version: 2026-10-21`. Default base `https://api.anthropic.com`, default model `claude-haiku-5-5`. The same timeout, one retry, and visible fallback stay.
- **Why:** The key and the request have to match, and a short path does not need a larger model. Trade-off: an OpenAI-compatible proxy no longer works without changing the base URL and the client.
- **Agent's role:** The agent changed the request and the tests, then made one live call. The key stays in gitignored `.env`.
- **Commits:** `08082fa`
- **Looking back:** Same call. A second provider behind the same interface would be an extension.

### D13. Start with an empty form

- **When:** day 5
- **Area:** interface
- **Context:** Opening the page showed the last saved demo profile, so every field and section was already filled.
- **Options considered:** keep loading that profile; start from the demo automatically; start empty and let the demo be a button.
- **Choice:** no stored profile means empty inputs with placeholders, and no goal selected. The demo profile is still a button. A saved profile still fills the form.
- **Why:** The recording starts from a blank page, then loads the demo on purpose. Trade-off: the first screen does not show a gap until someone saves or loads the demo.
- **Agent's role:** The agent cleared the local profile and added the placeholders. The empty page was checked in the browser.
- **Commits:** recorded when the next entry is written
- **Looking back:** Same start. Remembering the last profile is still right after the first save.

## Anything else

Built on the last day, so the log does not span earlier days. No extensions. One local learner. The non-LLM path is the taxonomy order from D4. The model key, if you use one, belongs in `.env` and nowhere else.
