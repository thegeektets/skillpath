# Interface

The page is server-rendered from `internal/web/templates/page.html` and embedded at compile time. Restart `go run` after editing that file, or the browser keeps the previous page.

Five sections, one on screen at a time, in this order: profile, gap, path, progress, agent. `/?page=` selects the visible section. Each form posts a hidden `page` field so the redirect returns to that section. Leave every section in the HTML. The tests search the whole document for the five headings and for `data-missing`, `data-known`, `data-step`, `data-done`, `data-next`, `data-change`, and `data-agent`.

The visual system is already chosen, and it stays quiet:

- Type is Plus Jakarta Sans, then Segoe UI. Ink is `#19343c`. Muted text is `#6e8790`.
- An action is ink with white text and 8px corners. A quiet control is a hairline outline.
- The open section is a white tab with a hairline. A finished step uses an ink number.
- The page background is `#f6f7f7`. Cards are white, with a hairline `rgba(25, 52, 60, 0.12)`.
- The bar is white, sticky, and blurred.
- Amber is only the path-change notice. Rose is only a failed model call.

Do not fill buttons, badges, numbers, or the page with turquoise. Do not bring back a serif, a warm paper background, or pill-shaped primary buttons. Do not put client names or client data in the page, fixtures, or copy.
