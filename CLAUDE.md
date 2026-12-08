@AGENTS.md

# Job Hunting Dashboard

A personal, single-user job-application tracker built with **Laravel Go (0.x beta) + Inertia React + SQLite**, deployed as one binary on one VPS.

## Read first

- **`docs/DESIGN.md`** is the source of truth: scope, decisions (with whys and trade-offs), data model, routes, auth, Google Calendar flow, deployment and build order. Follow it.
- Decisions marked **Decision** in DESIGN.md were settled with the owner. Ask before changing them.
- Items marked ⚠️ **VERIFY** (DESIGN.md §19) are unconfirmed. Check each one with a small spike before building on it, and update DESIGN.md with the result.

## Working rules

- Laravel Go is a 0.x beta and its APIs change between releases. **Check the current docs at <https://laravel.com/go/docs> before using any API**, and use the agent skills that ship with the app.
- The owner is using this project to **learn Go**. Write idiomatic, explicit, readable Go; prefer clarity over cleverness, and explain non-obvious Go patterns in short comments.
- Keep handlers thin. Status changes, timeline events, Kanban ordering and the search index go through the `tracking/` package, inside one DB transaction.
- Every query is scoped to the current user. Check ownership after `model.FromRoute`.
- Sign-in uses Google basic scopes only. **Calendar access is a separate connect flow** (DESIGN.md §9.4). Never request calendar scopes during login.
- **Never clear a user's password when linking Google.** Refuse to link unverified accounts instead (DESIGN.md §6.3).
- No JWT for the web UI; sessions only.
- Store timestamps in UTC and display them in the user's timezone.
- Work milestone by milestone (DESIGN.md §18). Each milestone ends with passing tests (`go test -race ./...`).

## Commands

- Dev: `laravel dev` (server + queue worker + Vite)
- Migrate: `laravel migrate`
- Tests: `go test -race ./...`
- Prod build: `npm ci && npm run build && go build -ldflags="-s -w" -o app .`
- Prod run: `./app` and `./app queue:work` (two processes, same binary)
