# Job Hunting Dashboard: Design Document

> **Status:** Brainstorm complete, ready for implementation
> **Owner:** Ahmed (single user, personal use)
> **Implementer:** Claude Code
> **Last updated:** 2026-12-08

---

## 0. How to read this document

This is the single source of truth for what to build, why each decision was made, and how to build it.

**Conventions**

- **Decision** = what was chosen, settled with the owner during the brainstorm. Don't change it without asking.
- **Why** = the reasoning behind the decision.
- **Pros / Cons** = the trade-offs considered.
- **How** = implementation guidance.
- **[S#]** = a fact taken from a source in §21 (References). Statements without a tag are design reasoning from the brainstorm, not external facts.
- ⚠️ **VERIFY** = something we could *not* confirm from documentation. Check it with a small spike before building on it. The full list is in §19.

**Important context for the implementer**

- Laravel Go is a brand-new **0.x beta**. It was released on Dec 2, 2026, one day after Laravel Rust [S4]. Its APIs change between releases: v0.2.0 already broke auth callbacks, cache selectors, storage naming and proxy trust [S2]. **Always check the current docs at `laravel.com/go/docs` before using an API from this document.** Code here is illustrative and follows the docs as of 2026-12-08.
- Every new Laravel Go app ships with built-in agent skills that guide coding agents in writing and testing idiomatic Laravel Go code [S1]. **Use them.**
- A goal of the project is **learning Go and Laravel Go**. Prefer idiomatic, explicit code over clever abstractions, and keep things readable.

---

## 1. Product overview

### 1.1 What it is

A personal web dashboard for tracking a job search: the jobs I'm interested in, the applications I've sent, where each one stands, who I've talked to, and upcoming interviews and follow-ups. Reminders can be pushed to my Google Calendar.

### 1.2 Why build it

1. **I need it.** Spreadsheets get messy, and commercial trackers paywall features. For example, Huntr's free plan caps tracking at 100 jobs [S23-b].
2. **It's a learning vehicle** for Go web development with Laravel Go: routing, models, migrations, auth, validation, queues, mail, testing, deployment.

### 1.3 Who uses it

One user (me). Registration closes after the first account is created. All data entry is **manual** in v1.

### 1.4 Inspiration (what existing trackers do)

- **Huntr** records notes, dates, tasks, job descriptions, salaries, locations and company data for each application [S25]. It runs the search like a sales pipeline, with a Kanban board, contact and interview trackers, and metrics [S23].
- **Teal** tracks applications by stage to monitor progress and deadlines, and links contacts (recruiters, hiring managers, referrals) to each job [S24]. Each saved job keeps the resume version that was sent [S23-b].
- **Search matters at volume.** One Huntr user with more than 700 applications asked for quick search [S26].

---

## 2. Scope

### 2.1 v1 (build this)

| # | Feature | Summary |
| --- | --------- | --------- |
| F1 | **Applications** | Create, read, update, delete and archive a tracked job/application (company, role, link, salary range, location, work mode, source, applied date, resume version, job description). |
| F2 | **Status pipeline** | Saved → Applied → Screening → Interview → Offer / Rejected / Ghosted. Shown as a **Kanban board** (drag and drop) and a **filterable table**. |
| F3 | **Timeline** | An append-only history per application: status changes, notes, interviews, reminders, linked contacts. |
| F4 | **Contacts** | Recruiters, hiring managers, referrers and interviewers, linked to applications with a role. |
| F5 | **Companies** | Reusable company records shared by applications and contacts. |
| F6 | **Search** | Full-text search across applications, companies, contacts and notes (SQLite FTS5). |
| F7 | **Auth** | Email and password login plus Google sign-in, with session-based auth, email verification, password reset and login rate limiting. |
| F8 | **Google Calendar reminders** | Create a reminder or interview event in the app; it syncs to a dedicated "Job Hunt" Google Calendar. Calendar access is connected **separately** from sign-in. |

### 2.2 Deferred: v2 (not now; the owner fills data manually)

- Automatic follow-up reminders (durable workflow: sleep N days, nudge if no status change)
- Analytics page (response rate by source, time to first reply, funnel)
- Weekly digest email

### 2.3 Later: Stretch candidates (the owner will pick "a couple" after v1)

- Gmail ingestion (match recruiter replies to applications, suggest status changes)
- Import a job from a URL (Greenhouse / Lever / Ashby public JSON boards)
- A browser bookmarklet or extension to save a job in one click (a good place for an API with token auth)
- LLM classification of incoming emails (rejection / interview invite / other)

### 2.4 Explicitly out of scope

- Multiple users or tenants, teams, sharing
- Any Google service other than Calendar (no Gmail and no Drive in v1)
- A separate SPA or a separate API server
- JWT for the web UI (see §6.4)

---

## 3. Use cases

| ID | As the owner, I want to… | So that… | Features |
| ---- | -------------------------- | ---------- | ---------- |
| UC1 | save a job posting I found, before applying | I keep a shortlist in one place | F1, F2 (status *Saved*) |
| UC2 | mark a job as applied, with the date and the resume version I sent | I know exactly what each company received | F1, F2, F3 |
| UC3 | drag a card from *Applied* to *Screening* after a recruiter call | the board reflects reality in one gesture, and the timeline records the change | F2, F3 |
| UC4 | add a note after an interview ("asked about system design, went well") | I can prepare for the next round | F3 |
| UC5 | attach the recruiter who contacted me to the application | I know who to follow up with | F4, F5 |
| UC6 | schedule "Interview with Foodics, Tue 2pm" and see it on my phone's calendar | I never miss an interview | F8 |
| UC7 | search "payments backend" or a recruiter's name | I find the right application among dozens | F6 |
| UC8 | view a table filtered by status = Interview, sorted by date | I see what's active this week | F2 |
| UC9 | mark an application as *Ghosted* or *Rejected* | the board stays focused on live opportunities | F2 |
| UC10 | archive old applications | the board stays clean but history is kept | F1 |
| UC11 | log in with Google **or** my password | I'm never locked out if one method fails | F7 |
| UC12 | connect my Google Calendar once from Settings | reminders sync without re-authorising every week | F8 |

---

## 4. Technology decisions

### 4.1 Framework: Laravel Go

**Decision:** Use Laravel Go (Go 1.27+) for both the backend and the page serving.

**Why:** The goal is to learn Go web development, and Laravel Go provides a full, conventional structure, so the learning goes into Go rather than into wiring libraries together. Laravel describes it as Laravel rebuilt in idiomatic Go, offering the same capabilities while following Go's preference for simplicity [S1]. It ships with routing, middleware, sessions, authentication, database models, queues, mail, workflows and testing helpers [S3].

**Pros**

- Batteries included: auth, social login, validation, queues, mail and migrations all exist already.
- Idiomatic Go: plain structs, `net/http`, goroutines [S2].
- Compiles to a single binary. Cross-compiling for Linux takes one `GOOS=linux GOARCH=amd64 go build` with no Docker [S2].
- Testing is built in. `tests.New(t)` boots an isolated app with a refreshed database, and tests support `t.Parallel()` and `go test -race` [S2].

**Cons / risks**

- **Beta (0.x):** APIs will change [S2]. *Mitigation:* pin the version in `go.mod` and upgrade on purpose.
- Small community and few examples yet.
- No `Down()` migrations. Route names and column names are strings checked at runtime, not compile time [S2].
- PHP-only packages (Filament, Nova, Livewire, Cashier) don't exist here [S2], so the UI is hand-built. That's fine, because building the UI is part of the plan.
- Requires Go 1.27 or later [S2-md].

### 4.2 Database: SQLite

**Decision:** SQLite, a single file in `storage/`.

**Why:** It's a single-user app, and the owner wants the simplest possible deployment. SQLite needs no database server.

**How**

- Laravel Go's SQLite driver is `modernc.org/sqlite`, which is pure Go. Laravel creates the file on the first query and turns on foreign key constraints. The installed docs use `DATABASE_URL=sqlite:storage/database.sqlite` (v0.2.0 `installation.md`, `database.md`).
- Production settings: WAL mode, `busy_timeout`, `synchronous=NORMAL` (typical set: `journal_mode=WAL`, `busy_timeout=5000`, `synchronous=NORMAL`) [S22]. ✅ **Verified (M0):** the v0.2.0 SQLite driver already sets `journal_mode(wal)` (file databases only), `busy_timeout(5000)`, `foreign_keys(1)` and `_txlock=immediate` on every connection. `synchronous=NORMAL` is added through the documented `cfg.Database.Init` hook in `bootstrap/app.go`'s `configure` function. Checked on the app's pool: `journal_mode=wal`, `busy_timeout=5000`, `synchronous=1` (NORMAL).
- Migrations run inside transactions on PostgreSQL and SQLite [S2].

**Pros**

- Zero operations: no server, no credentials, one file to back up.
- Fast reads, and plenty for one user.
- Full-text search is built in (FTS5; see §10).

**Cons / risks**

- Single writer. That's fine for one user, but writes must take turns [S20].
- SQLite fails on network filesystems, across more than one app server, and under heavy write traffic that can't take turns [S20]. So it must run on **one server with local disk**; a multi-instance or scale-to-zero platform is a poor match.
- Backups are your own job (see §17.5).
- ✅ **Verified (M0):** the `database` queue driver works on SQLite. A job dispatched with `queue.Dispatch` was stored in the `jobs` table, and `queue:work` (`database:default`) ran it with no failed jobs.

### 4.3 Frontend: Inertia.js + React + TypeScript

**Decision:** Inertia v3 with React and TypeScript, Tailwind CSS, built by Vite. **Same app, same server.**

**Why:** The board needs interactivity (Kanban drag and drop, live filters), and Inertia gives you React **without** a separate API or SPA deployment. Inertia takes over only the view layer: your app returns JavaScript page components instead of Go templates [S10]. When you navigate, the server recognises an Inertia request and replies with JSON holding the page component's name and its props [S10]. New Laravel Go apps come with Vite already set up for React, TypeScript, Tailwind CSS and Inertia [S9].

**How it bundles (it does not need another server in production)**

- **Development:** `laravel dev` starts Vite's development server alongside the app, which watches `resources/` [S9]. You still open the Go app's URL.
- **Production:** `npm run build` writes the assets to `public/build` [S9], and the Go binary serves them. One process, one port.
- Laravel reads what Vite builds, so views load the right files in development and in production without changes [S9-b].
- Handlers render pages with `inertia.Render` and typed props. Deferred and live props are supported [S2].
- Inertia sends real `PUT`, `PATCH` and `DELETE` requests, so no `_method` spoofing is needed [S8].

**Pros**

- A rich UI (drag and drop, optimistic updates) with React's ecosystem.
- No CORS and no token plumbing: data comes from your own handlers on the same domain [S11].
- Go handlers stay the single source of truth for data and auth.

**Cons**

- Two toolchains (Go + Node) at build time.
- More to learn than server templates + htmx.
- Prop types must be kept in sync between Go structs and TS types by hand.

**Alternative considered:** server-side Go templates (embedded with `//go:embed`) + htmx/Alpine.js [S2]. They're simpler and "more pure Go", but a Kanban board with drag and drop is more work. Rejected for v1.

### 4.4 Authentication: sessions (email/password + Google sign-in)

**Decision:** Session-based authentication for **both** login methods. No JWT for the web UI.

**Why:** Inertia's docs say one of its benefits is that you don't need a special auth system such as OAuth to reach your data: your controllers provide it from the same domain as your JavaScript components [S11]. They recommend the framework's own auth, typically session-based [S11]. Laravel Go's built-in auth is session-based, and the docs don't mention JWT at all [S5].

**Pros**

- HttpOnly session cookies; no tokens in `localStorage`.
- Both login methods end in the same session (`auth.Login` / `auth.Attempt`).
- Built-in "remember me", session ID regeneration and CSRF handling (details in §6).

**Cons**

- Not usable by non-browser clients. *Mitigation:* if a bookmarklet or extension is added later, add a **request guard** on `/api/*` routes (§6.4).

### 4.5 Google integration: Calendar only, connected separately from sign-in

**Decision:** Google sign-in requests only the basic profile and email. Calendar access is a **separate** "Connect Google Calendar" action in Settings, using the narrowest scope that works.

**Why**

- **Token lifetime:** while an OAuth app is in Testing status, authorisations expire seven days after consent, refresh tokens included. The only exception is apps that request just name, email and profile, or use Sign in with Google [S17]. Keeping sign-in basic means **sign-in never expires**.
- **Least privilege:** a calendar scope is requested only when the feature is used.
- **Independence:** disconnecting the calendar never affects login.

**Trade-offs**

- Two OAuth flows to build and test.
- The social-login package's callback assumes a login flow, so the callback has to branch (see §9.4).

### 4.6 Deployment shape: one deployable, one container

**Decision (changed in M9 by the owner):** Everything ships together in one Docker image (Go binary + `public/`), deployed to **Railway's Free plan**, with the SQLite file on a Railway volume. The original plan was a VPS; the owner wants a free deployment, and free VPS options were rejected (Oracle Always Free: card-checked sign-up, idle reclamation of a one-user app, account-ban risk; Google Cloud e2-micro: paid IPv4; Render Free: no persistent disk).

**Why Railway Free:** $5 of usage per month with no card (the app idles at ~12 MB of RAM), a 0.5 GB volume for SQLite, automatic HTTPS on a `*.up.railway.app` address, and deploys from GitHub. The owner already used it.

**Trade-offs:** the service sleeps after 5–10 idle minutes and wakes on the next request; one volume, and no Railway backups on Free (§17.5); outbound SMTP is blocked (email must use an HTTPS API, §17.4); no custom domain, so the Google app stays in Testing (calendar reconnect every 7 days, §19 V7).

**Processes (both from the same binary, in the same container, §17.3)**

1. `./app`: the web server
2. `./app queue:work`: the queue worker (sends emails and syncs Calendar events)

The compiled binary itself provides `route:list`, `queue:work` and `schedule:run` [S2]. The scheduler isn't needed in v1.

---

## 5. Architecture

```
                         ┌──────────────── Server (one deployable) ────────────────┐
 ┌──────────┐  HTTPS     │  ┌──────────────────────┐                               │
 │ Browser  │──────────► │  │ Web process (./app)  │  Inertia pages, handlers,     │
 │ (React)  │ ◄──────────│  │ routes, auth, CSRF   │  validation, session          │
 └──────────┘            │  └──────────┬───────────┘                               │
                         │             │ read/write   ┌─────────────────────────┐  │
                         │             ▼              │ Queue worker            │  │
                         │  ┌──────────────────────┐  │ (./app queue:work)      │──┼──► Google Calendar API
                         │  │ SQLite (WAL)         │◄─┤ SyncReminder, mail jobs │  │    (app-created calendar)
                         │  │ storage/*.sqlite     │  └─────────────────────────┘  │
                         │  └──────────┬───────────┘                               │
                         └─────────────┼───────────────────────────────────────────┘
                                       └──► backups (Litestream → object storage, or .backup)
```

### 5.1 Request lifecycle (example: dragging a card on the Kanban board)

1. React calls `router.patch('/applications/42/status', { status: 'screening', position: 3 })`.
2. Middleware runs: session → `auth.Authenticate` → `auth.RequireVerifiedEmail` → CSRF.
3. The handler validates the input with `r.Validate[T]()` (rules bound to struct pointers, so a renamed field fails at compile time) [S2].
4. `tracking.MoveApplication(ctx, app, newStatus, position)` runs in **one DB transaction**: it updates `applications.status`, `status_changed_at` and `position`, then inserts an `application_events` row of type `status_change`.
5. The handler redirects back. Inertia reloads only the props that changed.

---

## 6. Authentication design (F7)

### 6.1 Email + password

**How**

- Passwords are hashed with **bcrypt** via `hash.Make(r, form.Password)`. The `hash.Password` validation rule rejects passwords too long to hash [S5].
- `auth.Attempt(r, email, password, remember)` checks the credentials, regenerates the session ID and logs the user in. On failure it returns a validation error [S5].
- `auth.Logout(r)` clears the session, regenerates the session ID and CSRF token, and invalidates remember-me cookies on all devices [S5].
- **Remember me:** an encrypted `remember_web` cookie that lasts 400 days. It needs a nullable `remember_token` column [S5].
- **Login rate limiting:** count only failed attempts. Call `rate.Check` before `auth.Attempt`, `rate.Hit` on failure and `rate.Clear` on success, for example 5 per minute keyed by email + IP [S5]:

```go
limit := rate.PerMinute(5)
key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()
if _, err := rate.Check(r, key, limit); err != nil { /* return "Too many login attempts" */ }
if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
    _ = rate.Hit(r, key, limit)
    return web.Fail(err)
}
_ = rate.Clear(r, key)
```

> In v0.2.0, `rate.Hit` returns only `error`. The authentication docs' example (`_, _ = rate.Hit(...)`) doesn't compile (checked in M0).

- **Registration closes after the first user.** `POST /register` returns 404 or 403 once a user exists. *Why:* it's a single-user app, and this also removes the account pre-registration attack described in §6.3.
- **Password reset:** follow the passwords guide at `laravel.com/go/docs/passwords` (it's linked from the social-login docs [S6-b]). This is also how a Google-only account can add a password later.

### 6.2 Email verification

**Why:** Verification is what makes it safe to link Google sign-in to an existing account without clearing its password (§6.3).

**How** [S7]

- `User` needs `Email` and `EmailVerifiedAt *time.Time`, plus a `MailAddress()` method.
- Routes: `GET /email/verify` (notice, named `verification.notice`); `POST /email/verification-notification` (resend, throttled); `GET /email/verify/{id}/{hash}` (named `verification.verify`, throttled).
- `auth.SendVerificationLink(r, &user)` queues an email with a signed link valid for 60 minutes. Call it at registration and on resend.
- `auth.VerifyEmail[models.User](r)` checks the signature and expiry and that the link was sent to the logged-in user, then sets `email_verified_at`.
- `auth.RequireVerifiedEmail{}` (placed after `auth.Authenticate{}`) protects the app's routes.
- **Dependency:** verification emails are queued, so a configured mailer **and a running queue worker** are required [S7]. In development, use the local log mailer [S1-b].

### 6.3 Google sign-in, with the "password cleared" behaviour fixed

**How** (based on [S6])

- Create a **Web application** OAuth client in Google Cloud. Add `/auth/google/callback` (and `http://localhost:8000/auth/google/callback` for development) as redirect URIs. Set `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET`.
- `GET /auth/google/redirect` → `social.Redirect(r, social.Google)`.
- The package is `go.laravel.com/auth/social` (checked in M0).
- `GET /auth/google/callback` → `social.User(r, social.Google)` returns a `*social.Profile`. Handle `social.ErrDenied` by redirecting to `/login`.
- `findOrCreateUser(profile)`:
  1. Look up by `(provider, provider_id)`, never by email alone [S6].
  2. If there's no match, require `profile.VerifiedEmail()`. If it's empty, redirect to `/login` with a message [S6].
  3. Look up by that verified email:
     - **No user:** create one with `email_verified_at = now`, `provider` and `provider_id` (`password` stays NULL) [S6]. *(Only possible while registration is still open.)*
     - **User exists and is verified:** link it by storing `provider` and `provider_id`. **Keep the password.**
     - **User exists but is NOT verified:** **refuse to link.** Redirect to `/login` with: *"Log in with your password and verify your email before using Google sign-in."*
- Then `auth.Login(r, user, true)` → `auth.RedirectIntendedRoute("dashboard")`.
- ✅ **Built (M2):** `handlers/sociallogin`. The verified Google email is lowercased before the lookup, to match the stored emails. While M2–M7 have no calendar flow, the callback stays in the guest group; M8 moves it out (§9.4). Tests use `client.FakeSocial` / `FakeSocialDenied`. A Google-only account (NULL password) is rejected by the password form, not a crash. The users migration added `provider`, `provider_id` and a nullable `password` (SQLite rebuilds the table; indexes are kept). `timezone` (§7.1) comes with the first page that displays dates.

**Why we changed the docs' example:** the docs' code clears the password (`password = nil`) and marks the email verified whenever it links an **unverified** account [S6-b]. It does this to block a real attack: someone registers with another person's address and their own password, then keeps using that password after the real owner links their Google account [S6-b]. Clearing the password also logs out every session and remember cookie made with it [S6-b].
For the owner, that behaviour would **silently delete the password login**. The fix keeps the security property (an unverified account's password never survives a Google link) without deleting a password the owner set. Requirement: verify the email at registration (§6.2).

**Migration for social login** [S6-b]: `password` nullable, plus `provider` and `provider_id` (both nullable), with a unique index on `(provider, provider_id)`.

### 6.4 JWT and API tokens (deferred)

**Decision:** no JWT in v1.
**If needed later** (for example for the bookmarklet stretch feature): add a **request guard**, a function `func(r *web.Request) (*models.User, error)` attached with `auth.Via(guard)` to routes in the `api` group. The docs' example reads `r.BearerToken()`, hashes it with SHA-256 and looks it up [S5]. Unauthenticated requests get a 401, and session functions (`Attempt`, `Login`, ...) return errors in the `api` group [S5]. Laravel Go has no JWT helper; if you want JWT specifically, sign and verify inside the guard with a Go JWT library.

---

## 7. Data model

All timestamps are stored in **UTC**. The UI displays them in the user's timezone (setting, default `Africa/Cairo`). Every row belongs to `user_id` even though there's one user: authorisation checks stay simple and correct.

### 7.1 Tables

**`users`**

| column | type | notes |
| --- | --- | --- |
| id | int PK | |
| name | string | |
| email | string unique | |
| email_verified_at | timestamp null | |
| password | string **null** | NULL for a Google-only account |
| remember_token | string null | |
| provider | string null | e.g. `google` |
| provider_id | string null | unique together with `provider` |
| timezone | string | default `Africa/Cairo` |
| timestamps | | |

Keep the password hash and remember token out of JSON and page props with `json:"-"` tags [S5-b].

**`companies`**

| column | type | notes |
| --- | --- | --- |
| id, user_id (FK) | | |
| name | string | unique per user |
| website, location | string null | |
| notes | text null | |
| timestamps | | |

**`applications`** (one row per tracked job; a job and its application are the same record)

| column | type | notes |
| --- | --- | --- |
| id, user_id (FK), company_id (FK) | | |
| title | string | role title |
| job_url | string null | |
| source | enum | `linkedin`, `wuzzuf`, `forasna`, `bayt`, `indeed`, `glassdoor`, `gulftalent`, `naukrigulf`, `tanqeeb`, `facebook`, `referral`, `recruiter`, `company_site`, `job_fair`, `job_board`, `other` |
| location | string null | |
| work_mode | enum null | `onsite`, `hybrid`, `remote` |
| employment_type | enum null | `full_time`, `part_time`, `contract`, `internship` |
| salary_min, salary_max | int null | whole units |
| salary_currency | string(3) null | e.g. `EGP`, `USD`, `EUR` |
| salary_period | enum null | `month`, `year` |
| status | enum | see §8 |
| status_changed_at | timestamp | |
| position | int | order within its Kanban column |
| applied_at | date null | |
| resume_version | string null | label/filename of the CV sent |
| job_description | text null | pasted JD (postings disappear) |
| archived_at | timestamp null | soft archive |
| timestamps | | |
| *indexes* | | `(user_id, status, position)`, `(company_id)`, `(archived_at)` |

**`application_events`** (append-only timeline)

| column | type | notes |
| --- | --- | --- |
| id, application_id (FK, cascade) | | |
| type | enum | `created`, `status_change`, `note`, `interview`, `reminder`, `contact_linked` |
| from_status, to_status | string null | for `status_change` |
| title | string null | |
| body | text null | note content |
| occurred_at | timestamp | when it happened (editable for back-dating) |
| created_at | timestamp | |

*Why append-only:* the timeline can't drift from reality, and it's the data the future analytics feature (v2) needs. Only events of type `note` can be edited or deleted.

**`contacts`**

| column | type | notes |
| --- | --- | --- |
| id, user_id (FK), company_id (FK null) | | |
| name | string | |
| job_title | string null | |
| email, phone, linkedin_url | string null | |
| notes | text null | |
| timestamps | | |

**`application_contacts`** (pivot table)

| column | type | notes |
| --- | --- | --- |
| application_id (FK), contact_id (FK) | | composite PK |
| role | enum | `recruiter`, `hiring_manager`, `referrer`, `interviewer`, `other` |

✅ **Built (M6):** `models.Contact.Applications` and `models.Application.Contacts` read this table through join-row types (`LinkedApplication`, `LinkedContact`, each with `Join.Role`). Linking goes through `tracking.LinkContact`, which refuses a second link (`tracking.ErrAlreadyLinked`, shown as a form error) and writes a `contact_linked` event whose title keeps the contact's name ("Linked Jane Doe as hiring manager"), so the history survives deleting the contact. Unlinking writes no event (there is no event type for it). Deleting either side removes the link. Contact forms pick or create a company the same way the application form does (`models.FirstOrCreateCompany`, shared).

**`reminders`**

| column | type | notes |
| --- | --- | --- |
| id, application_id (FK) | | |
| kind | enum | `interview`, `follow_up`, `deadline`, `other` |
| title | string | |
| notes | text null | |
| starts_at, ends_at | timestamp | |
| remind_minutes_before | int | popup reminder offset |
| google_event_id | string null | |
| sync_status | enum | `local_only`, `pending`, `synced`, `failed`, `deleting` |
| last_error | text null | |
| synced_at | timestamp null | |
| timestamps | | |

**`google_connections`** (Calendar access only, separate from sign-in)

| column | type | notes |
| --- | --- | --- |
| id, user_id (FK unique) | | |
| google_email | string | which Google account granted access |
| token | **text, `crypt.Encrypted[social.Token]`** | access + refresh token, encrypted at rest |
| calendar_id | string null | ID of the app-created "Job Hunt" calendar |
| scopes | string | |
| connected_at | timestamp | |

*Why encrypted:* `crypt.Encrypted[T]` is a built-in rich model type [S2]. The social-login docs store provider tokens in an encrypted `text` column [S6-c]. `social.Token` holds `Access`, `Refresh`, `ExpiresAt` and `Scopes` [S6-c].

**`search_documents`** (FTS5 virtual table; see §10)

### 7.2 Model notes (Laravel Go)

- Models are plain Go structs with `json`, `db` and `model` tags. Relationships never lazy-load; eager-load them with `.With("...")` [S2].
- Route model binding: `model.FromRoute[T](r, "param")` returns a 404 when the row is missing [S8]. **Always check `row.UserID == currentUser.ID`** (or use a policy).
- Policies are plain functions that return `auth.Ability[User]` [S2].
- Migrations are forward-only Go files compiled into the binary [S2]. To "undo" a migration, write a new one.
- ✅ **Built (M3):** tables `companies`, `applications`, `application_events` and `contacts`, with their models and factories. `application_contacts` arrives with M6; `reminders` and `google_connections` with M8. Choices made while building:
  - **Ownership:** each model has one policy (`models.ManageCompany`, `models.ManageApplication`) that answers `auth.DenyAsNotFound()` for anyone but the owner. Handlers call it right after `model.FromRoute`.
  - **Company picker:** the application form has one "Company" text field with a `<datalist>` of the user's companies. The handler finds that company by name, ignoring case, or creates it in the same transaction as the application. Company names are unique per user, ignoring case.
  - **Deleting a company** that still has applications is refused with a message; the foreign key is `RESTRICT` as a backstop. Contacts' `company_id` is set to NULL instead.
  - **Status:** chosen once, on the create form (starting at `applied` fills `applied_at` with today). The edit form has no status field; status changes belong to M4's `tracking/` package.
  - **Since M4:** creation goes through `tracking.CreateApplication` (a `created` event, top of its column). `users.timezone` exists (default `Africa/Cairo`); the UI formats every timestamp in it, and "today" for `applied_at` is the user's today.
  - ⚠️ **Gotcha (checked in M4):** `model.Update(ctx, &m, values)` writes only the values that differ from `m`'s current fields, then copies them onto `m`. Never assign the new values to `m` before calling it, or nothing is written.

---

## 8. Status pipeline (F2)

### 8.1 Statuses

| status | meaning | column on board |
| --- | --- | --- |
| `saved` | Interested, not applied yet | Saved |
| `applied` | Application submitted | Applied |
| `screening` | Recruiter / HR stage | Screening |
| `interview` | Technical / onsite rounds | Interview |
| `offer` | Offer received | Offer |
| `rejected` | Closed by company | Closed (collapsed) |
| `ghosted` | No reply for a long time | Closed (collapsed) |

### 8.2 Transition rules

**Decision:** allow **any** move between statuses, but **always record it** as a `status_change` event in the same transaction.

**Why:** real hiring processes go backwards and skip steps (e.g. Rejected → Interview when a company re-opens a role). A strict state machine would fight the owner.
**Pros:** flexible, and the history stays complete.
**Cons:** there are no guardrails against mistakes. *Mitigation:* editing the status from the table asks for confirmation, and the timeline makes any mistake visible and reversible.

**Side effects**

- Moving to `applied` sets `applied_at = today` if it's empty.
- `status_changed_at` is updated on every move.

### 8.3 Ordering

`position` orders cards within a column. On drop, the handler sets the moved card's position and re-numbers that column inside the same transaction. That's simple and fine at personal scale.

✅ **Built (M4):** position 0 is the top. New, moved-in and unarchived cards go to the top unless a position is given. Archived cards are left out of the numbering, so positions match what the board shows. Renumbering writes through `db.Table`, not `model.Query`, because the model query would bump every card's `updated_at`, which the list shows as "last activity".

**Decision (M5):** drag and drop uses `@dnd-kit/core` + `@dnd-kit/sortable` (chosen by the owner over native HTML5 drag and drop) for mouse, touch (long press) and keyboard (Space, arrows, Space) dragging with screen-reader announcements.
✅ **Built (M5):** the board moves cards on screen while dragging and sends `{status, position}` on drop; the server's response then replaces the local state. A drop targets the column under the pointer (`pointerWithin`), falling back to `closestCorners` for keyboard drags: with `closestCorners` alone, a card grabbed near its edge landed in the neighbouring column. Rejected and Ghosted start collapsed and open while a card is dragged. The Saved column has a quick-add form (title, company, source) that stays on the board. The card's "next reminder" waits for reminders (M8).

### 8.4 Where the logic lives

A small `tracking/` package (e.g. `tracking.MoveApplication`, `tracking.AddNote`) owns "update the status + write the event + re-order". Handlers stay thin, and the rule exists in exactly one place.

✅ **Built (M4):** `CreateApplication`, `MoveApplication(ctx, app, status, position)`, `Archive`, `Unarchive`, `AddNote`, `UpdateNote` and `DeleteNote`, each in one transaction. Moving within the same column writes no event. Notes touch the application's `updated_at`. `UpdateNote`/`DeleteNote` refuse other event types (`tracking.ErrNotANote`), and the notes handler 404s for them too. Unit tests live in `tracking/tracking_test.go`.

---

## 9. Google Calendar integration (F8)

### 9.1 Scope choice

**Decision:** request `https://www.googleapis.com/auth/calendar.app.created` and have the app create its own **"Job Hunt"** secondary calendar.

**Why:** this scope lets an app create secondary calendars and see, create, change and delete events on them [S12]. The app never touches the main calendar, and the owner can hide or delete the "Job Hunt" calendar in one click. When `calendars.insert` creates a secondary calendar, the authenticated user becomes its owner [S15].

**Fallback:** `calendar.events.owned` covers events on any calendar the user owns [S12].

⚠️ **VERIFY (do this first):** the `events.insert` reference lists `calendar` and `calendar.events` among accepted scopes [S16], and I couldn't confirm from the retrieved docs that `calendar.app.created` is accepted there. Spike: connect with `calendar.app.created`, call `calendars.insert`, then `events.insert` on the new calendar. If it fails, switch to `calendar.events.owned`.

### 9.2 OAuth publishing mode

- **Testing** status: authorisations expire seven days after consent, refresh tokens included (unless only basic scopes are requested) [S17].
- **In production** status: when an app requests sensitive or restricted scopes before verification, users see an "Unverified apps" warning [S17]. The 100-user lifetime cap applies to apps that show the unverified screen [S17]. That's irrelevant for one user.
- **Plan:** publish the OAuth app to **In production** and click past the unverified warning once, so the Calendar connection doesn't expire weekly.
- Calendar scopes may count as **sensitive**: Google gives "reading events stored in Google Calendar" as an example of a sensitive scope [S18]. ⚠️ **VERIFY** how `calendar.app.created` is classified, and that publishing without verification works for one user.

### 9.3 Event creation

- `events.insert` requires only the `start` and `end` times [S13].
- For a phone notification, set `reminders.useDefault = false` and fill `reminders.overrides`, e.g. a popup N minutes before [S14].
- Event fields: `summary` = reminder title (e.g. "Interview: Backend Engineer @ Foodics"), `description` = notes + a link back to `/applications/{id}`, start/end with the user's timezone.

### 9.4 Connect flow (separate from sign-in)

**Problem:** the social-login docs have no flow for linking a provider to an already logged-in user. `RedirectWith` only accepts `Scopes` and `Params`, `Callback` always runs `findOrCreateUser` then `auth.Login`, and the routes sit in a guest-only (`RedirectIfAuthenticated`) group [S6-d].

**Solution**

1. `GET /settings/calendar/connect` (logged-in group) stores `oauth_intent=calendar` in the session, then calls:

   ```go
   social.RedirectWith(r, social.Google, social.Options{
       Scopes: []string{"https://www.googleapis.com/auth/calendar.app.created"},
       Params: url.Values{"access_type": {"offline"}, "prompt": {"consent"}},
   })
   ```

   `RedirectWith` adds the scopes to the default profile/email ones [S6-c]. Extra redirect parameters go in `social.Options{Params: ...}`; the docs' example is `prompt=select_account` [S6-c].
2. Move `GET /auth/google/callback` **outside** the guest group and branch on the session flag:
   - `oauth_intent == "calendar"`: require a logged-in user. Save `profile.Token` to `google_connections` (encrypted). Create the "Job Hunt" calendar if `calendar_id` is empty. Clear the flag. Redirect to `/settings` with a success message. **Never call `auth.Login`, and never touch `users`.**
   - otherwise: the login flow from §6.3.
3. `DELETE /settings/calendar` deletes the `google_connections` row (and optionally revokes the token).

⚠️ **VERIFY:** that `access_type=offline` passed through `Params` actually returns a refresh token. The docs only say `Refresh` and `ExpiresAt` are set when the provider sends them [S6-c]. ✅ Verified in M8 (V6).

✅ **Built (M8):** `calendarconnections.Create` (the connect route), `calendarconnections.Finish` (called by the shared callback when `oauth_intent == "calendar"` and someone is logged in) and `calendarconnections.Destroy`. The logic is in the `calendarsync` package: `Connect` refuses a grant without the calendar scope (Google's consent screen lets the user untick it) or without a refresh token, saves the token encrypted, creates the "Job Hunt" calendar **outside** any DB transaction (SQLite would hold its write lock during the HTTP call), then queues every upcoming reminder. Reconnecting starts a fresh calendar. `Disconnect` deletes the row, marks reminders `local_only` and revokes the token at Google (best effort). A signed-in user who lands on the callback without the calendar flag is sent to the board.
**Fallback:** if the `social` package gets in the way, implement this one flow with `golang.org/x/oauth2` directly and its own callback URL (`/settings/calendar/callback`). It's also a good plain-Go learning exercise.

### 9.5 Sync flow

```
Save reminder ──► reminders row (sync_status = pending, or local_only if not connected)
              └─► dispatch SyncReminder{ReminderID}
Queue worker  ──► load reminder + connection ─► refresh access token if expired
              ──► events.insert / events.patch on calendar_id
              ──► success: google_event_id, sync_status=synced, synced_at
              ──► failure: sync_status=failed, last_error  (job retries)
Delete reminder ─► sync_status=deleting ─► DeleteReminderEvent job ─► events.delete ─► delete row
```

- Queues support retries, job middleware, chains and batches [S1-b]. A job is a struct with `Handle(ctx) error`, registered in `jobs.All`. Fields tagged `queue:"model"` serialise only the ID and reload the row before running [S2].
- **Why a queue rather than calling inline:** the UI stays fast, and temporary Google errors are retried automatically.
- The UI shows the sync state on each reminder (synced ✓ / pending / failed + retry button).
- If the calendar isn't connected, reminders still work inside the app (`local_only`).

✅ **Built (M8):** `calendarsync.SyncReminder` and `calendarsync.DeleteReminderEvent`, listed in `jobs.All`, retry 5 times with backoff (30 s, 2 min, 10 min, 30 min). Writes go through `tracking.CreateReminder/UpdateReminder/DeleteReminder/RetrySync`, which queue the jobs inside the write's transaction (so a job is pushed only on commit); creating a reminder also adds an `interview` or `reminder` timeline event. The job refreshes an expiring token and saves it, creates the calendar if missing, patches an existing event, and re-inserts when Google answers 404/410 (event deleted by the user), recreating the calendar too if that is gone. Failures set `failed` + `last_error` for the badge and the Retry button. Times go to Google with the user's timezone; the description links back to the application via `APP_URL`. Token refresh and the REST calls live in `services.GoogleCalendar` (`services/calendar.go`).

---

## 10. Search (F6)

**Decision:** SQLite **FTS5**.
**Why:** FTS5 is an SQLite virtual table module that provides full-text search [S19], and it has been part of the SQLite amalgamation since 3.9.0 (2015) [S19]. No extra service is needed, which fits the single-deployable goal.

**How**

- One FTS5 table, `search_documents(kind UNINDEXED, ref_id UNINDEXED, title, body)`, holding one row per application, company, contact and note event.
- Keep it in sync **from application code in the same transaction** as each write. An FTS index can be kept up to date either with triggers or by having the app update both tables together [S19-b]. App code is chosen because it's easier to debug and test in Go than SQL triggers.
- Query with `MATCH`, `bm25()` ranking and prefix search (`term*`) for search-as-you-type.
- ✅ **Verified (M0):** FTS5 is enabled in the bundled `modernc.org/sqlite`. In a test, `CREATE VIRTUAL TABLE ... USING fts5`, an insert, and a prefix `MATCH 'paym*'` with `bm25()` all worked.
- Laravel Go's built-in `search` package was not chosen. Its `database` engine uses only `LIKE` matching on SQLite (its full-text ranking covers PostgreSQL, MySQL and MariaDB), so FTS5 stays the plan.

**Pros:** fast and ranked, no extra infrastructure. **Cons:** a second write per change, and the index must be rebuilt if it ever gets out of sync. Add a `search:rebuild` console command (custom commands implement `Name`, `Description`, `Run` [S2]).

✅ **Built (M7):** `search_documents(kind, ref_id, user_id, parent_id UNINDEXED; title, body)`. `user_id` was added so every search is scoped to its user, and `parent_id` so a note result links to its application. All index code is in `tracking/search_index.go`:
- `Search` turns the input into quoted prefix terms (`"word"*`, all required). Anything that isn't a letter or digit is dropped, so quotes and FTS5 operators can't break the query. Results are ranked with `bm25` (title weighted 10×, body 1×), capped at 50, with a body `snippet` whose match markers are control characters rendered by React as `<mark>`, never as HTML.
- Every write that changes searchable text updates the index in the same transaction: application create/update/delete (deleting also drops its notes), company create/update/delete (a rename re-indexes its applications and contacts, which include the company name), contact create/update/delete, and notes. `FirstOrCreateCompany` moved to `tracking` because the companies it creates must be indexed.
- `laravel search:rebuild` empties and refills the index.
- The page is `/search?q=`, with search-as-you-type (250 ms debounce) and a search box in the top bar.

---

## 11. Routes

Shown in Laravel Go routing style [S8].

**Decision (M3):** handlers use only the standard resource verbs (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`), as AGENTS.md requires. An action that doesn't fit those verbs gets its own small sub-resource package (moving a card updates the application's *status*; archiving creates or destroys an *archive*).

```go
func Web(route *routing.Router, cfg *config.Config) {
    // Guests only
    route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
        route.Get("/login", sessions.Create).Name("login")
        route.Post("/login", sessions.Store)                     // rate-limited (§6.1)
        route.Get("/register", registrations.Create).Name("register") // 404 once a user exists
        route.Post("/register", registrations.Store)
        route.Get("/forgot-password", passwordresetlinks.Create).Name("password.request")
        route.Post("/forgot-password", passwordresetlinks.Store)  // throttled
        route.Get("/reset-password/{token}", passwordresets.Create).Name("password.reset")
        route.Post("/reset-password", passwordresets.Store)       // throttled
        route.Get("/auth/google/redirect", sociallogin.Redirect)
    })
    route.Get("/auth/google/callback", sociallogin.Callback) // branches: login vs calendar (§9.4)

    // Logged in
    route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
        route.Post("/logout", sessions.Destroy).Name("logout")
        route.Get("/email/verify", emailverification.Show).Name("verification.notice")
        route.Post("/email/verification-notification", verificationlinks.Store) // throttled
        route.Get("/email/verify/{id}/{hash}", verificationlinks.Show).Name("verification.verify") // throttled

        // Logged in + verified
        route.Middleware(auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
            route.Get("/", dashboard.Show).Name("dashboard")                       // Kanban
            route.Resource("applications", routing.Resource{
                Index: applications.Index, Create: applications.Create, Store: applications.Store,
                Show: applications.Show, Edit: applications.Edit, Update: applications.Update,
                Destroy: applications.Destroy,
            })
            route.Patch("/applications/{application}/status", applicationstatus.Update) // drag & drop
            route.Post("/applications/{application}/archive", archives.Store)           // archive
            route.Delete("/applications/{application}/archive", archives.Destroy)       // unarchive
            route.Post("/applications/{application}/notes", notes.Store)
            route.Patch("/applications/{application}/notes/{event}", notes.Update)
            route.Delete("/applications/{application}/notes/{event}", notes.Destroy)
            route.Post("/applications/{application}/contacts", appcontacts.Store)   // attach
            route.Delete("/applications/{application}/contacts/{contact}", appcontacts.Destroy) // detach
            route.Prefix("/applications/{application}").Name("applications.").
                Resource("reminders", routing.Resource{Store: reminders.Store, Update: reminders.Update, Destroy: reminders.Destroy})
            route.Post("/reminders/{reminder}/retry", reminderretries.Store)
            route.Resource("companies", /* full resource */)
            route.Resource("contacts", /* full resource */)
            route.Get("/search", search.Index)
            route.Singleton("settings", routing.Singleton{Show: settings.Show, Update: settings.Update})
            route.Get("/settings/calendar/connect", calendarconnections.Create) // redirects to Google
            route.Delete("/settings/calendar", calendarconnections.Destroy)
        })
    })
    route.Fallback(pages.NotFound)
}
```

Notes

- `route.Resource` registers the full CRUD set; `route.Singleton` covers a one-of-a-kind resource such as settings [S8].
- Middleware can be applied to a whole group, and a single route can opt out with `.Without(...)` [S8].
- Named routes plus `urls.Route` / `web.RedirectRoute` for redirects [S8].
- ✅ **Verified (M0):** `auth.RedirectIfAuthenticated{}`, `auth.Authenticate{}` and `auth.RequireVerifiedEmail{}` are structs in `go.laravel.com/auth`. `routing.Resource` and `routing.Singleton` have the handler fields used above.

---

## 12. Project layout

The top level follows Laravel Go's conventions: no `app/` folder, and the module is named `app`, so imports look like `app/models` [S2-b].

```
bootstrap/                app.go (drivers, middleware: StartSession → auth.Session[models.User])
commands/                 schedule.go (unused in v1), search_rebuild.go
database/
  migrations/             users, companies, applications, application_events, contacts,
                          application_contacts, reminders, google_connections, search_documents (FTS5)
  seeders/                owner user (verified), demo data for development
  factories/
handlers/
  sessions/ registrations/ passwordresetlinks/ passwordresets/ emailverification/ verificationlinks/
  sociallogin/ dashboard/ applications/ notes/
  applicationstatus/ archives/ appcontacts/ reminders/ reminderretries/
  companies/ contacts/ search/ settings/ calendarconnections/
jobs/                     jobs.go: lists every job type (the calendar jobs live in calendarsync/)
calendarsync/             connect/disconnect, queueing, SyncReminder + DeleteReminderEvent jobs
models/                   user.go company.go application.go application_event.go
                          contact.go reminder.go google_connection.go
tracking/                 status.go (transitions + events + ordering in one tx), notes.go, search_index.go
services/                 services.go: shared deps built once at startup (Calendar client)
resources/
  css/app.css             Tailwind v4 entry
  js/pages/               Auth/{Login,Register,VerifyEmail,ForgotPassword,ResetPassword}
                          Dashboard (Kanban)  Applications/{Index,Show,Form}
                          Companies/{Index,Show,Form}  Contacts/{Index,Show,Form}
                          Search  Settings
  js/components/          KanbanBoard KanbanColumn ApplicationCard StatusBadge Timeline
                          NoteForm ReminderForm ContactPicker FilterBar SyncBadge
  views/app.html          Inertia root (embedded into the binary)
routes/                   web.go (api.go unused in v1)
tests/                    feature tests per handler group, unit tests for tracking/
public/                   build output (public/build) + static files
storage/                  SQLite file, logs
```

- Shared dependencies are built once at startup in `services/services.go`, not inside a dynamic container [S4].
- Tailwind v4's entry point is `resources/css/app.css`, and Inertia React pages live in `resources/js/pages/` [S2-b].
- Views are compiled into the binary with `//go:embed`, through `resources/resources.go` [S2-b].

---

## 13. UI pages

| Page | Route | Contents |
| --- | --- | --- |
| Dashboard (Kanban) | `/` | Columns per status. Draggable cards showing company, title, days since last update and the next reminder. "Closed" columns collapsed. Quick-add card in Saved. |
| Applications table | `/applications` | Filters: status, source, work mode, archived. Sort by applied date or last update. Columns: company, title, status, applied, last activity. |
| Application detail | `/applications/{id}` | Header (title, company, status dropdown, salary, links). Tabs: Overview (JD, resume version) · Timeline · Contacts · Reminders. |
| Application form | `create` / `edit` | All F1 fields. Company picker with "create new" inline. |
| Companies / Contacts | `/companies`, `/contacts` | List + detail with linked applications. |
| Search | `/search?q=` | Ranked results grouped by kind. Also a global search box in the top bar. |
| Settings | `/settings` | Profile, timezone, password (set or change), Google sign-in linked?, Calendar connection (connect/disconnect, account email, calendar name). ✅ M8 built timezone, Google sign-in status and the Calendar connection; profile and password change are not built yet (a password can be set with "Forgot your password?"). |
| Auth pages | `/login` etc. | Email/password form + "Continue with Google" button. |

---

## 14. Background jobs

| Job | Trigger | Retries | Notes |
| --- | --- | --- | --- |
| `auth.VerificationEmail` (built in) | registration / resend | yes | needs a mailer [S7] |
| `SyncReminder` | reminder created or updated | yes, with backoff | insert or patch the event |
| `DeleteReminderEvent` | reminder deleted | yes | delete the event, then the row |

- Use the database queue driver; it needs no extra infrastructure (✅ verified on SQLite in M0; see §4.2).
- During development, `laravel dev` runs the server, the queue worker and Vite together [S2].

---

## 15. Configuration (`.env`)

```
APP_ENV=local|production
APP_KEY=...                       # required in production [S2]
SERVER_HOST=...                   # required in production [S2]
DATABASE_URL=sqlite:storage/database.sqlite
GOOGLE_CLIENT_ID=...
GOOGLE_CLIENT_SECRET=...
# GOOGLE_REDIRECT_URI=/auth/google/callback   # only if customised [S6]
MAIL_*                            # Resend or SES in prod; log mailer locally
BCRYPT_ROUNDS=...                 # optional; auth.Attempt rehashes when raised [S5]
```

---

## 16. Testing strategy

- **Feature tests** for every handler group using `tests.New(t)` (an isolated app with a refreshed database), `client.ActingAs`, and assertions such as `AssertCreated` [S2].
- **Queue tests** with `queuetest`: assert that `SyncReminder` is dispatched on create, update and delete [S2].
- **Mail tests** with `mailtest.New(client)` and `emails.Queued[auth.VerificationEmail]()`. Factories: `factories.User` (verified) and `factories.Unverified` [S7].
- **Unit tests** for `tracking/` (every transition writes exactly one event; ordering after a move).
- **Auth tests:** a Google link to a verified user keeps the password; a link to an unverified user is refused; registration closes after the first user; rate limiting triggers after 5 failures.
- **Calendar:** put the client behind an interface in `services/` and use a fake in tests. Test the real API manually after the §9.1 spike. ✅ *Changed in M8:* the client stays a concrete `*services.GoogleCalendar`; tests fake Google at the HTTP level with `httpclienttest` (the framework's fake for its HTTP client), which also checks the exact requests sent (URLs, bearer token, event body).
- Run `go test -race ./...` in CI [S2].

---

## 17. Deployment

### 17.1 Target

Railway Free plan (§4.6): one service built from the repo's `Dockerfile`, one volume mounted at `/data` holding `database.sqlite`, and Railway's `*.up.railway.app` HTTPS address.

### 17.2 Build (`Dockerfile`, multi-stage)

1. `node:24-alpine`: `npm ci && npm run build` → `public/build`.
2. `golang:1.27-alpine`: `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"`. The SQLite driver is pure Go, so the binary is static.
3. `alpine:3.22` runtime with `ca-certificates`: the binary, `public/`, an empty `storage/`. Image ≈ 68 MB. Production defaults are set as `ENV` (`APP_ENV=production`, `APP_DEBUG=false`, `SERVER_HOST=0.0.0.0`, `DATABASE_URL=sqlite:/data/database.sqlite`, `LOG_CHANNEL=stderr`, `INERTIA_SSR=false`, `SERVER_MAX_CONNECTIONS=512`). No server-side rendering in production, so no Node at runtime.

### 17.3 Run (`docker-entrypoint.sh`, `railway.json`)

- Maps Railway's `PORT` to `SERVER_PORT`, runs `./app migrate --force`, then starts `./app queue:work` and `./app` side by side (a Railway volume attaches to one service, so both processes share the container).
- Forwards SIGTERM to both, so requests drain and the worker finishes its job (exit 0). If either process dies, it stops the other and exits non-zero; `railway.json` restarts on failure (10 retries) and health-checks `/up`.
- `bootstrap/app.go` trusts the calling proxy (`m.Proxies = ["*"]`) **only in production**: Railway's edge is the only hop, so `r.IP()` is the visitor's (login rate limiting) and cookies get `Secure` from `X-Forwarded-Proto`. Production answers only the `APP_URL` host (forged `Host` → 400); `/up` answers any host, so Railway's health checker works.
- Verified locally with Docker (M9): migrations, both processes, register → verify (link from the log mailer) → create → search, `Secure`/`HttpOnly` cookies behind a simulated HTTPS proxy, 12.5 MB RAM, graceful stop.

### 17.4 Configuration on Railway

Variables: `APP_KEY` (a new one: `go run . key:generate --show`; **keep a copy**, it decrypts the stored Calendar token), `APP_URL=https://<service>.up.railway.app`, `PORT=8080`, `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, optionally `APP_NAME`.

**Decision (M9, owner): email through Resend's free tier** (`MAIL_MAILER=resend`, `RESEND_API_KEY`, `MAIL_FROM_ADDRESS=onboarding@resend.dev`). It's an HTTPS API, so Railway's SMTP block doesn't apply. Without an own domain, Resend sends only to the address of the Resend account, so that must be the app account's email; fine for one user. The `log` mailer (links in Railway's logs, kept 3 days) is the fallback.

**Releases (M9, owner):** `main` is the deploy branch and nobody pushes to it directly (a GitHub ruleset allows only GitHub Actions). `.github/workflows/release.yml` ("Release dev to main", run manually, mirrored from the owner's `bsky-bot`) checks out `dev`, runs the frontend checks and build, gofmt, vet, `go test -race`, builds the Docker image, then fast-forwards `main` to `dev` (a diverged `main` is rejected, never merged). Railway deploys every push to `main`. The Go tests carry placeholder Google credentials (`tests/tests.go`), because CI has no `.env`. Google Cloud: add `https://<service>.up.railway.app/auth/google/callback` as an authorized redirect URI.

### 17.5 SQLite operations

- WAL and `busy_timeout` are set (§4.2).
- **Backups:** Railway volume backups need the Pro plan. Instead, **Settings → Download backup** (`GET /settings/backup`, `handlers/backups`) streams a consistent snapshot made with `VACUUM INTO` (safe while the app runs, includes the WAL). Keep recent copies off Railway. The whole database is exported, which is fine only because the app is single-user.
- **Restore (tested in M9):** put the file at `/data/database.sqlite` on a volume and start the container with the **same `APP_KEY`**: migrations report nothing pending, the password login works, and the data and search index are intact. (Not unit-tested: SQLite refuses `VACUUM INTO` inside the transaction each test runs in.)

### 17.6 Alternatives considered

Laravel Cloud detects `go.mod` and needs no Dockerfile [S2], but isn't free. Oracle Cloud Always Free, Fly.io's new Free plan, Render Free, Google Cloud e2-micro and a home PC behind Tailscale Funnel were compared in M9; see §4.6 for why Railway won.

---

## 18. Build order (milestones)

Each milestone ends with passing tests and a working demo.

1. **M0 Scaffold.** `laravel new --go` with Inertia React. Switch to the SQLite driver. Set WAL pragmas. Get `laravel dev` running. *Done when:* the app boots and the test suite runs.
2. **M1 Auth.** Register (closed after the first user), login with rate limiting, logout, remember me, email verification, password reset. *Done when:* §16 auth tests pass.
3. **M2 Google sign-in.** The social login flow with the §6.3 linking fix. *Done when:* a verified user can log in both ways and keeps the password.
4. **M3 Core data.** Migrations + models for companies, applications, events and contacts. CRUD pages for applications and companies.
5. **M4 Pipeline.** `tracking/` package, status changes with events, the application table with filters, the timeline on the detail page, notes.
6. **M5 Kanban.** Drag and drop board with `PATCH /status` and ordering.
7. **M6 Contacts.** Contacts CRUD, attach/detach with roles.
8. **M7 Search.** FTS5 table, indexing in `tracking/`, `search:rebuild`, the search page and top-bar search.
9. **M8 Calendar spike** (§9.1 and §9.4 verifications), then the connect flow, reminders and the sync jobs.
10. **M9 Deploy.** Build, Railway Free (was: VPS), container with server + worker, TLS via Railway, backups (download), restore test.

---

## 19. ⚠️ Verify-first list (unconfirmed items)

| # | Item | Why it matters | When |
| --- | --- | --- | --- |
| V1 | Current Laravel Go version and API names (e.g. `RedirectIfAuthenticated`, `social.*`, `rate.*`) | 0.x beta APIs change [S2] | M0 ✅ v0.2.0 (latest). All names exist. Differences: `social` is `go.laravel.com/auth/social`; `social.User(r, provider)` takes the provider; `rate.Hit` returns only `error` (the docs' example is wrong); `hash.Make`, `rate.*` and `queue.Dispatch` take a `context.Context` (a `*web.Request` works). |
| V2 | How to set SQLite pragmas (WAL, busy_timeout) | the guide mentions only foreign keys [S2-b] | M0 ✅ The driver sets WAL and busy_timeout=5000; `cfg.Database.Init` adds `synchronous=NORMAL` (§4.2) |
| V3 | `database` queue driver on SQLite | unconfirmed in the guide [S2-b] | M0 ✅ dispatched → stored in `jobs` → run by `queue:work` |
| V4 | FTS5 available in the bundled SQLite driver | search depends on it | M0 ✅ create, insert, prefix `MATCH` and `bm25()` all work |
| V5 | `calendar.app.created` accepted by `calendars.insert` + `events.insert` | the scope isn't confirmed on the `events.insert` reference [S16] | M8 ✅ Spike against the owner's account: `calendars.insert`, `events.insert`, `events.delete` and `calendars.delete` all succeeded with only this scope. No fallback needed. |
| V6 | `access_type=offline` via `social.Options.Params` returns a refresh token | not stated in the docs [S6-c] | M8 ✅ With `Params: access_type=offline, prompt=consent`, `profile.Token.Refresh` was set, and trading it at `https://oauth2.googleapis.com/token` returned a working access token (valid ~1 h). |
| V7 | Calendar scope sensitivity + publishing to production unverified for one user | avoids the 7-day expiry [S17] | M8 ✅ (partly) Google's console lists `calendar.app.created` under **non-sensitive** scopes, so publishing needs no verification (only sensitive/restricted scopes do [S17]); avoid uploading a logo, which triggers verification. Publishing requires a complete Branding page; its App domain links (home page, privacy, terms, authorized domain) need the real public domain, so the final publish happens in **M9**. Until then the owner is a test user, and a calendar connection lasts 7 days. Note: in Testing, non-test users are blocked from the calendar scope ("Access blocked … Error 403: access_denied"). |
| V8 | One Google callback URL serving both intents (login / calendar) | `GOOGLE_REDIRECT_URI` is a single path [S6] | M8 ✅ `/auth/google/callback`, moved out of the guests-only group, pulls an `oauth_intent` session flag set before the redirect and branches on it; the calendar branch received the profile and token from the same URL. |
| V9 | Password reset API (`laravel.com/go/docs/passwords`) | needed for M1 and Google-only accounts | M1 ✅ `auth.SendResetLink[User]` and `auth.ResetPassword[User]`. Tokens are stored in the default cache store, are single-use, last 60 minutes, and are rate-limited to one link per minute. The route must be named `password.reset` and take `{token}`. Tested end to end. |
| V10 | Whether `public/` can also be embedded in the binary (optional) | a truly single-file deploy | M9 |

---

## 20. Deferred features: notes for later

- **Follow-up automation (v2):** Laravel Go durable workflows can be written as one Go method that sleeps for days or waits on webhooks, and they survive restarts [S1-b]. Steps use `run.Do`, `run.Step`, `run.Sleep` and `run.WaitFor`; state is saved in SQL [S2]. A natural fit for "nudge me if no reply in 10 days".
- **Analytics (v2):** built on `application_events` (time between status changes, conversion by `source`).
- **Import from a URL (stretch):** Greenhouse, Lever and Ashby expose keyless public JSON job boards, e.g. `boards-api.greenhouse.io/v1/boards/{token}/jobs`, `api.lever.co/v0/postings/{slug}?mode=json` and `api.ashbyhq.com/posting-api/job-board/{name}` [S27].
- **Gmail ingestion (stretch):** the Gmail API sends push notifications through Cloud Pub/Sub, with webhook or polling delivery [S28]. `gmail.readonly` is a **restricted** scope [S29], and Testing-mode tokens expire after 7 days [S17]. Plan for that if it's ever built.
- **Bookmarklet / extension (stretch):** this is where the §6.4 token guard comes in.

---

## 21. References

| Tag | Source |
| --- | --- |
| S1 / S1-b | Laravel, "Introducing Laravel for Go", <https://laravel.com/blog/introducing-laravel-for-go> |
| S2 / S2-b / S2-md | Flavio Copes, "The complete guide to Laravel Go" (Laravel Go 0.1.0, Go 1.27), <https://flaviocopes.com/laravel-go/> |
| S3 | AlternativeTo, "One day after Rust, Laravel expands beyond PHP with first beta of Laravel Go", <https://alternativeto.net/news/2026/12/one-day-after-rust-laravel-expands-beyond-php-with-first-beta-of-laravel-go/> |
| S4 | Pasquale Pillitteri, "Laravel Go arrives in beta", <https://pasqualepillitteri.it/en/news/38603/laravel-go-framework-go-language-beta> |
| S5 / S5-b | Laravel Go docs: Authentication, <https://laravel.com/go/docs/authentication> |
| S6 / S6-b / S6-c / S6-d | Laravel Go docs: Social Login, <https://laravel.com/go/docs/social-login> |
| S7 | Laravel Go docs: Email Verification, <https://laravel.com/go/docs/verification> |
| S8 | Laravel Go docs: Routing, <https://laravel.com/go/docs/routing> |
| S9 / S9-b | Laravel Go docs: Asset Bundling (Vite), <https://laravel.com/go/docs/vite> |
| S10 | Inertia docs: How it works, <https://laravel.com/inertia/docs/how-it-works> |
| S11 | Inertia docs: Authentication, <https://laravel.com/inertia/docs/authentication> |
| S12 | Google Calendar API: Auth scopes, <https://developers.google.com/calendar/api/auth> |
| S13 | Google Calendar API: Create events, <https://developers.google.com/calendar/api/guides/create-events> |
| S14 | Google Calendar API: Reminders, <https://developers.google.com/workspace/calendar/api/concepts/reminders> |
| S15 | Google Calendar API: calendars.insert, <https://developers.google.com/workspace/calendar/api/v3/reference/calendars/insert> |
| S16 | Google Calendar API: events.insert, <https://developers.google.com/calendar/api/v3/reference/events/insert> |
| S17 | Google Cloud Help: Manage App Audience, <https://support.google.com/cloud/answer/15549945> |
| S18 | Google: Sensitive scope verification, <https://developers.google.com/identity/protocols/oauth2/production-readiness/sensitive-scope-verification> |
| S19 / S19-b | SQLite: FTS5 Extension, <https://sqlite.org/fts5.html> (sync guidance also in the SQLite forum: <https://sqlite.org/forum/forumpost/948f1d4208>) |
| S20 | Botmonster, "Run SQLite in production with WAL mode and live backups", <https://botmonster.com/coding/run-sqlite-in-production-with-wal-mode-and-live-backups/> |
| S21 | SSD Nodes, "SQLite in production on a VPS", <https://www.ssdnodes.com/learn/sqlite-in-production-vps> |
| S22 | DEV Community, "SQLite in production: when the simplest database is the right one", <https://dev.to/michael_sun_18a5c4c96768d/sqlite-in-production-when-the-simplest-database-is-the-right-one-5enl> |
| S23 / S23-b | Lilach Bullock, "Huntr vs Teal", <https://www.lilachbullock.com/huntr-vs-teal/> ; Teal, "Teal vs Huntr", <https://www.tealhq.com/post/teal-vs-huntr> |
| S24 | Teal Job Application Tracker (SoftwareOne listing), <https://platform.softwareone.com/product/job-application-tracker/PCP-4457-2869> |
| S25 | Huntr Chrome Web Store listing, <https://chrome.google.com/webstore/detail/mihdfbecejheednfigjpdacgeilhlmnf> |
| S26 | Product Hunt: Huntr 3 comments, <https://www.producthunt.com/posts/huntr-3> |
| S27 | Public ATS job board endpoints (summary), <https://apify.com/oddsmith/ats-job-board.md> |
| S28 | Gmail API: Push notifications, <https://developers.google.com/gmail/api/guides/push> |
| S29 | Gmail API: Scopes, <https://developers.google.com/workspace/gmail/api/auth/scopes> |
