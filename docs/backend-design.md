# Backend Design Document (Go REST API)

Audience: junior developers learning REST, JWT, and how solid API design looks in **Go** (with Spring comparisons for study).

## 1. What is REST? (concept)

**REST** (Representational State Transfer) is a style for designing HTTP APIs:

- Resources are nouns (e.g. `/api/profile`, `/api/coach/members`).
- HTTP verbs say what you do:
  - `GET` — read
  - `POST` — create / actions (signup, login, upload)
  - `PUT` / `PATCH` — update
  - `DELETE` — remove (not heavily used here)
- Responses use status codes: `200` OK, `201` Created, `400` bad input, `401` not logged in, `403` forbidden, `404` missing, `500` server error.
- Prefer JSON for request/response bodies.

**Good:** `GET /api/coach/members?sort=age`  
**Avoid:** `GET /api/getAllMembersAndSortByAge` (verb stuffed into the path)

### Spring comparison (learning)

In **Spring Boot** you might write:

```java
@RestController
@RequestMapping("/api/profile")
public class ProfileController {
  @GetMapping
  public ProfileDto me(@AuthenticationPrincipal User user) { ... }
}
```

In **Go** we do the same idea with handlers and middleware:

```go
r.With(authMiddleware).Get("/api/profile", profileHandler.GetMine)
```

Same REST resource; different framework syntax.

## 2. What is JWT? (concept)

**JWT** (JSON Web Token) is a signed string the server gives you after login.

A JWT has three Base64 parts: `header.payload.signature`.

Typical payload (claims) for SwimTeamGo:

```json
{
  "sub": "42",
  "username": "maroun",
  "role": "member",
  "exp": 1735689600
}
```

- The **signature** proves the token was issued by our server (using a secret key).
- The client sends it on each request: `Authorization: Bearer eyJhbGciOi...`
- The server does **not** need a session table for every request (stateless).

### Important junior mistakes

| Mistake | Fix |
|---------|-----|
| Putting passwords in the JWT | Never. Only ids/roles you already know |
| Trusting `role` from a forged body | Role comes from verified JWT claims |
| No expiry | Always set `exp` |
| Storing JWT in a public GitHub gist | Treat tokens like passwords |

### Spring comparison

Spring Security often uses `JwtAuthenticationFilter` + `SecurityFilterChain`.  
In Go we write a small middleware that parses the Bearer token and puts `UserContext` into `context.Context`.

## 3. Password change (yes — both roles)

Both **coach** and **member** can change their password:

`POST /api/auth/change-password`

```json
{
  "current_password": "Admin123!",
  "new_password": "MyNewPass1!"
}
```

Rules:

- Must be logged in (JWT).
- Current password must match bcrypt hash.
- New password min length 8.
- Returns `204 No Content` on success.

## 4. Domain model

### User

| Field | Type | Notes |
|-------|------|-------|
| id | int64 | Primary key |
| username | string | Unique login name |
| password_hash | string | bcrypt |
| role | `coach` \| `member` | Authorization |
| full_name | string | Required for complete profile |
| nickname | string | Optional (coach seed: Wahsh) |
| email | string | Required, unique |
| phone | string | Required, E.164 (`+961...`) |
| address | string | Optional |
| date_of_birth | date | Required (YYYY-MM-DD) |
| picture_path | string | Relative path under uploads/ |
| profile_complete | bool | Computed from required fields |
| created_at / updated_at | timestamps | |

**Profile complete when:** `full_name`, `email`, `phone` (valid E.164), and `date_of_birth` are all set.

## 5. API endpoints

### Auth (public)

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/auth/signup` | Member signup only |
| POST | `/api/auth/login` | Returns JWT + user summary |

### Auth (protected)

| Method | Path | Who |
|--------|------|-----|
| POST | `/api/auth/change-password` | coach + member |

### Profile (protected)

| Method | Path | Who |
|--------|------|-----|
| GET | `/api/profile` | own profile |
| PUT | `/api/profile` | update own profile |
| POST | `/api/profile/picture` | multipart upload; server resizes |

### Coach (protected, role=coach)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/coach/members?sort=age\|name` | List all members |
| GET | `/api/coach/members/{id}` | One member |
| GET | `/api/coach/metrics` | totals + completion flag counts |
| GET | `/api/coach/reports/age-groups` | members grouped by age |

### Static pictures

| Method | Path | Description |
|--------|------|-------------|
| GET | `/uploads/{file}` | Serve resized profile images |

## 6. Image upload pipeline

1. **Browser first (React):** `prepareImageForUpload` loads the chosen file, scales the longest side to **512 px**, and re-encodes as JPEG (~quality 0.82). This lets members pick large phone photos without hitting awkward upload limits.
2. **Server second (Go):** Accepts up to **25 MB** raw multipart, decodes JPEG/PNG/WebP/GIF, scales longest side ≤ **512 px**, fills transparent areas with white, encodes JPEG quality **82**, saves `uploads/user_{id}.jpg`.
3. Response includes conversion stats: original bytes, stored bytes, width, height.

This matches the product rule: **convert pictures to a reasonable size during upload**.

### Why both client and server?

| Layer | Job |
|-------|-----|
| Client | Fast feedback, smaller network transfer, works offline-ish before POST |
| Server | Trust boundary — never trust the client; always re-convert |

## 7. Go package layout (best practices)

```
backend/
  cmd/server/main.go      # wiring only
  internal/
    auth/                 # JWT + password hashing
    db/                   # SQLite open + migrate + seed
    handlers/             # HTTP adapters
    middleware/           # CORS, JWT, role checks
    models/               # structs
    validate/             # email, phone E.164, DOB
  seed/                   # demo photos
  uploads/                # runtime images (gitignored)
```

### Go best practices used here

- Keep `main` thin; put logic in `internal/`.
- Return clear JSON errors: `{"error":"message"}`.
- Use middleware for cross-cutting concerns (auth, CORS).
- Hash passwords with bcrypt cost ≥ 10.
- Validate on the server even if the UI also validates.
- Seed idempotently (create admin only if missing).

### Spring best practices (study notes — same ideas)

Even though this project is **Go**, juniors often learn Spring first. Map the ideas:

| Spring idea | SwimTeamGo (Go) equivalent |
|-------------|----------------------------|
| `@RestController` | handler funcs on Chi routes |
| `@Valid` + Bean Validation | `internal/validate` helpers |
| `PasswordEncoder` (BCrypt) | `golang.org/x/crypto/bcrypt` |
| `SecurityFilterChain` | JWT middleware + role middleware |
| `@PreAuthorize("hasRole('COACH')")` | `RequireRole("coach")` |
| DTOs separate from entities | request/response structs vs DB model |
| Service layer | handler calls small service funcs |
| Flyway/Liquibase | `CREATE TABLE IF NOT EXISTS` migrate on boot |

**Shared principles:** thin controllers, fat validation, never leak password hashes in JSON, least privilege.

## 8. Metrics & age report

**Metrics** (`/api/coach/metrics`):

```json
{
  "total_members": 12,
  "profiles_complete": 9,
  "profiles_incomplete": 3,
  "completion_rate": 0.75
}
```

Each member row also includes `profile_complete` so the coach UI can show a flag.

**Age groups** (`/api/coach/reports/age-groups`):

Ages are computed from `date_of_birth` relative to “today”. Groups example:

- Under 10
- 10–12
- 13–15
- 16–18
- 19+

Response:

```json
{
  "groups": [
    { "label": "16-18", "count": 2, "members": [ ... ] }
  ]
}
```

**Sort by age:** `GET /api/coach/members?sort=age` orders youngest → oldest (null DOB last).

## 9. Configuration

Environment variables:

| Var | Default | Purpose |
|-----|---------|---------|
| `PORT` | `8080` | HTTP port |
| `JWT_SECRET` | dev secret | Sign JWTs (change in prod!) |
| `DATABASE_PATH` | `./data/swimteamgo.db` | SQLite file |
| `UPLOAD_DIR` | `./uploads` | Picture storage |
| `CORS_ORIGIN` | `http://localhost:5173` | React Vite origin |

## 10. Acceptance criteria (backend)

- [ ] Default coach `admin` exists after boot  
- [ ] Members can signup/login; coaches can login  
- [ ] JWT required for protected routes  
- [ ] Member cannot call coach endpoints (403)  
- [ ] Profile requires email + E.164 phone + DOB; address optional; nickname supported  
- [ ] Change-password works for both roles  
- [ ] Picture upload resizes to ≤512px JPEG  
- [ ] Coach can sort by age and view age-group report + metrics  
