# Tech Writer — Commit Check

Check for new commits and update documentation if needed. This is the recurring check triggered by `/loop 2m /tech-writer-check`.

## Steps

1. Compare current HEAD against the hash in `/tmp/h24-doc-watcher-last-commit`. If unchanged, report "No new commits detected" and stop.

2. For each new commit, read the diff (`git show <hash> -p`) and classify:
   - **New capability or architectural change** → update `docs/decisions.md` and/or `docs/improvements.md`
   - **Config/build change** → update `docs/quickstart.md`
   - **Scope/structure change** → update `README.md`
   - **Docs-only, linter fix, merge of already-documented work** → skip, just advance baseline

3. Write updates following these rules:
   - Business mindset: explain WHY, not HOW
   - Compact — one heading + one paragraph per decision, bullet lists for improvements
   - Update existing entries rather than appending new ones when possible
   - Keep `decisions.md` under 60 lines, `improvements.md` under 40 lines
   - No Co-Authored-By or Claude mentions anywhere

4. Update `/tmp/h24-doc-watcher-last-commit` with the new HEAD hash.
