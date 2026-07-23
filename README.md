# SwimTeamGo

Responsive swim-team profile app: **Go REST API** + **React** UI, with coach and member roles.

## Docs (start here)

- [Architecture](docs/architecture.md)
- [Backend design](docs/backend-design.md) — REST, JWT, Go + Spring learning notes
- [Frontend design](docs/frontend-design.md) — React practices
- [Specs](docs/specs/README.md) — implemented one at a time

## Features

- Member signup + login; coach admin login
- Members manage **only their own** profile
- Coach sees all members, **completion flags**, metrics, **sort by age**, **age-group report**
- Profile fields: full name, nickname, email (required), international phone E.164 (required), address (optional), date of birth (required), picture
- Pictures are **resized to max 512px JPEG** on upload
- **Change password** for both coach and member (current + new password)

## Demo accounts

| Username | Role   | Name               | Nickname | Password     |
|----------|--------|--------------------|----------|--------------|
| `admin`  | coach  | Labib Waked        | Wahsh    | `Admin123!`  |
| `maroun` | member | Maroun Labib Waked | —        | `Member123!` |

## Run locally

### Backend

```bash
cd backend
go build -o bin/server ./cmd/server
./bin/server
```

API: http://localhost:8080  
Health: `GET /api/health`

### Frontend

```bash
cd frontend
npm install
npm run dev
```

UI: http://localhost:5173 (Vite proxies `/api` and `/uploads` to the Go server)

## Key API routes

| Method | Path | Notes |
|--------|------|-------|
| POST | `/api/auth/signup` | Members only |
| POST | `/api/auth/login` | Returns JWT |
| POST | `/api/auth/change-password` | Both roles |
| GET/PUT | `/api/profile` | Own profile |
| POST | `/api/profile/picture` | Multipart `picture` |
| GET | `/api/coach/members?sort=age\|name` | Coach |
| GET | `/api/coach/metrics` | Coach |
| GET | `/api/coach/reports/age-groups` | Coach |
