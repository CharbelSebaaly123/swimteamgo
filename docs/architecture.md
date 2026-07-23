# SwimTeamGo — High-Level Architecture

Audience: junior developers who want to understand how a small team app is put together.

## What are we building?

**SwimTeamGo** is a responsive web app for a sporting (swim) team:

- **Members** sign up, log in, and manage **only their own** profile.
- **Coaches** (admins) see **everyone’s** data, completion flags, metrics, and age-group reports.
- There is a default coach account named **`admin`** (display name: Labib Waked, nickname: Wahsh).

```
┌─────────────┐         HTTPS/JSON          ┌──────────────────┐
│  React UI   │  ←──────────────────────→   │  Go REST API     │
│  (browser)  │      Authorization: Bearer  │  + SQLite DB     │
└─────────────┘              JWT            └──────────────────┘
```

## Big pieces

| Piece | Technology | Why |
|-------|------------|-----|
| Frontend | React (Vite) | Component UI, fast refresh, easy responsive layout |
| Backend | Go (`net/http` + Chi router) | Small binary, clear HTTP handlers, good for REST |
| Database | SQLite (file) | Zero install for local/demo; one file to copy |
| Auth | JWT + bcrypt passwords | Stateless login; hashed secrets never stored as plain text |
| Images | Upload → resize → JPEG on disk | Keeps profile photos small and fast to load |

## Roles (authorization model)

```
Role: member
  → can read/update own profile
  → can change own password
  → can upload own picture
  → CANNOT list other members or see coach reports

Role: coach
  → everything a member can do for themselves
  → list all members (sort by age)
  → view any member profile
  → metrics (how many profiles complete)
  → age-group report
```

The API checks the JWT on every protected request. The token carries `user_id` and `role`. Handlers enforce “own profile only” vs “coach sees all”.

## Request flow (example: update my profile)

1. User logs in → API verifies username/password → returns a **JWT**.
2. React stores the token (memory + `localStorage` for refresh).
3. React calls `PUT /api/profile` with header `Authorization: Bearer <token>`.
4. Middleware validates the JWT signature and expiry.
5. Handler loads the user from the token’s `user_id`, updates fields, recalculates `profile_complete`.
6. JSON response goes back to React; UI re-renders.

## Folders (repository map)

```
swimteamgo/
├── docs/                 # Architecture + design + specs (you are here)
├── backend/              # Go REST service
│   ├── cmd/server/       # main() entrypoint
│   ├── internal/         # app code (not importable by others)
│   └── uploads/          # resized profile photos (runtime)
└── frontend/             # React Vite app
```

## Spec-driven delivery

We implement one **spec** at a time (see `docs/specs/`):

1. Backend scaffolding + auth/JWT  
2. Profile CRUD + password change + picture upload  
3. Coach metrics, age sort, age-group report  
4. React frontend (auth, profiles, coach dashboard)  
5. Seed default coach + sample member (upload your own photos; API resizes)  

Each spec has acceptance criteria so juniors know when it is “done”.

## Non-goals (for this version)

- Email verification / password reset by email  
- Multi-team / multi-tenant org model  
- Real-time chat or push notifications  
- Production-hardened HTTPS termination (use a reverse proxy in prod)

## Security basics (remember these)

1. **Never store plain-text passwords** — use bcrypt.  
2. **Never trust the client for role** — read role from the server-side JWT claims after signature check.  
3. **Validate input** — especially email, E.164 phone, and DOB.  
4. **Least privilege** — members must not reach coach endpoints even if they guess the URL.  
5. **Resize uploads** — never store multi-megabyte phone photos as-is.

## Default demo accounts

| Username | Role  | Display name        | Nickname | Default password |
|----------|-------|---------------------|----------|------------------|
| `admin`  | coach | Labib Waked         | Wahsh    | `Admin123!`      |
| `maroun` | member| Maroun Labib Waked  | —        | `Member123!`     |

Change these passwords after first login using the change-password flow.
