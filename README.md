# Job Hunting Dashboard

A personal, single-user tracker for job applications: a Kanban board of every application, a timeline of what happened, the people involved, and interview reminders that land in Google Calendar.

Built with [Laravel for Go](https://laravel.com/go/docs) (0.x beta), Inertia + React + TypeScript + Tailwind, and SQLite. It ships as one Go binary.

## Features

- **Board:** drag cards between Saved, Applied, Screening, Interview, Offer, Rejected and Ghosted, with the keyboard or by touch too. Every move is recorded on the application's timeline.
- **Applications:** role, company, salary, source, work mode, job description; filters and sorting; archiving.
- **Timeline and notes:** an append-only history per application; notes can be back-dated.
- **Companies and contacts:** link recruiters, hiring managers and referrers to applications with a role.
- **Search:** full-text search across applications, companies, contacts and notes (SQLite FTS5), as you type.
- **Google Calendar reminders:** interviews and follow-ups go to a "Job Hunt" calendar the app creates, with a phone reminder. Calendar access is connected separately from sign-in and only reaches that one calendar.
- **Accounts:** email and password (verification, password reset, rate-limited login) or Google sign-in. Registration closes after the first account.
- **Backups:** download a consistent copy of the database from Settings.

## Running it locally

Requirements: Go 1.27, Node.js 22.18+ or 24+, and optionally the [`laravel` CLI](https://laravel.com/go/docs/installation) (otherwise use `go run .` wherever these steps say `laravel`).

```shell
cp .env.example .env
laravel key:generate
npm ci
laravel migrate
laravel dev
```

`laravel dev` runs the web server, the queue worker and Vite together. Open <http://localhost:8000> and register: the first account is yours, and registration closes after it. Emails (verification, password reset) are written to the `laravel dev` output while `MAIL_MAILER=log`.

### Google sign-in and Calendar (optional)

1. In the Google Cloud console, create an OAuth client of type **Web application** with the redirect URI `http://localhost:8000/auth/google/callback`.
2. Enable the **Google Calendar API**, and add the scope `https://www.googleapis.com/auth/calendar.app.created` under **Google Auth Platform → Data Access**.
3. While the app is in **Testing**, add your Google account under **Audience → Test users**.
4. Put the client ID and secret in `.env` as `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET`.

Then use **Continue with Google** on the login page, and **Settings → Connect Google Calendar** for reminders. In Testing mode Google ends the calendar connection after 7 days; reconnect it from Settings.

## Development

| Task | Command |
| --- | --- |
| Go tests | `go test -race ./...` |
| Go format and vet | `gofmt -l .` and `go vet ./...` |
| Frontend lint, format and types | `npm run check` and `npm run types:check` |
| Frontend build | `npm run build` |
| Routes | `laravel route:list` |
| Rebuild the search index | `laravel search:rebuild` |

The design, decisions and their reasons live in [`docs/DESIGN.md`](docs/DESIGN.md). Conventions for working in the codebase are in [`AGENTS.md`](AGENTS.md).

## Deployment

The app runs on [Railway](https://railway.com)'s Free plan: one container (see the [`Dockerfile`](Dockerfile)) runs the web server and the queue worker, with the SQLite database on a volume mounted at `/data`.

**Releasing.** `main` is the deploy branch, and only GitHub Actions may push to it. Work happens on `dev`. To release, run **Actions → Release dev to main → Run workflow**: it checks out `dev`, runs the frontend checks and build, `gofmt`, `go vet` and the race tests, builds the Docker image, then fast-forwards `main` to `dev`. Railway deploys every push to `main`.

**Railway service.** Deploy the `main` branch, add a volume mounted at `/data`, generate a domain on port `8080`, and set these variables:

| Variable | Value |
| --- | --- |
| `APP_KEY` | A new key from `go run . key:generate --show`. Keep a copy: restoring a backup needs the same key. |
| `APP_URL` | `https://<your-service>.up.railway.app` |
| `PORT` | `8080` |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | From the Google Cloud console |
| `MAIL_MAILER`, `RESEND_API_KEY`, `MAIL_FROM_ADDRESS` | `resend`, your [Resend](https://resend.com) API key, `onboarding@resend.dev` |
| `APP_NAME` (optional) | Shown in the header and in emails |

Railway's Free plan blocks SMTP, so email goes through Resend's HTTPS API. Without a domain of your own, Resend only delivers to your Resend account's address. Add `https://<your-service>.up.railway.app/auth/google/callback` to the OAuth client's redirect URIs.

**Backups.** Railway's Free plan has no volume backups. Use **Settings → Download backup** regularly and keep the files off Railway. To restore, put the file at `/data/database.sqlite` and start the app with the same `APP_KEY`.

## License

See [`LICENSE.md`](LICENSE.md).
