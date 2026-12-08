# Decisions and commits

Read `.worklog/README.md` before changing behavior. Use the next `D` id after the last entry in that file.

- Put the new entry in `.worklog/README.md` in the same commit as the code that carries it out.
- End that commit message with `Decision: Dx` on its own line. A hook may add a co-author line after it. Do not amend to move the trailer.
- The short hash does not exist until the commit does. Leave the entry's commit line as `recorded when the next entry is written`, then make a second commit that writes the short hash. That commit also ends with `Decision: Dx`.
- Keep the work log under 200 lines. No names, emails, account ids, or client project names.
- Do not squash, rebase, force-push, or amend.
- On PowerShell, pass the message as a here-string. A bash heredoc does not run in this shell.

```powershell
git commit -m @"
Why this change exists.

Decision: D11
"@
```
