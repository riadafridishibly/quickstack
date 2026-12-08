# CLAUDE.md

A template for server-rendered Go web apps: templ, htmx 4, Preact islands, PostgreSQL 18 with row-level security per workspace, River jobs. Projects copy it or parts of it. Design notes live in the issue tracker. There is no CI.

## Workflow

- Work is done when `make check` passes. Also run `make e2e` when anything a browser does changes, and `make check-resvg` when SVG handling changes.
- Run `make gen` after editing `.templ` or `.sql` files. Commit the generated files and never edit them by hand.
- After changing roles or routes, run `go test ./internal/app -update` and read the diff of the golden files.
- `make dev` serves on http://localhost:7360, not :8360. Building needs libvips 8.16+.

## Rules

- Workspace data goes through `tdb.Tx`, and every query still filters by `workspace_id`; RLS is the backstop. A workspace table needs forced RLS and the `workspace_isolation` policy. A row from another workspace is a 404, not a 403.
- Code asks `auth` about actions, never role names. Every workspace and `/admin` route names its action.
- Write audit records and enqueue mail inside the transaction that makes the change.
- Every form works without JavaScript and uses POST. Prefer plain HTML, then htmx, then an island.
- The CSP blocks inline `<script>`, `style="..."`, `on*=` handlers and `hx-on:*`. JavaScript goes in `frontend/src/`.
- htmx is version 4: attributes don't inherit unless marked `:inherited`, and event names use colons (`htmx:after:swap`).
- Write Tailwind class names as complete literal strings.
- `internal/projects/` is the reference feature to copy.

## Tests

Tests run against real Postgres; don't use mocks. Handler tests go through `apptest`, and tests that use the database call `t.Parallel()`. Test behavior that can break: handler paths, security boundaries, tricky logic. Don't add tests that restate the code, a constant table or a template, or that repeat what the golden files or another test already cover.

## Comments and prose

Keep a comment only when it says what the code can't: why, an invariant, an outside constraint. Write plain sentences in comments, commits, issues and PRs.
