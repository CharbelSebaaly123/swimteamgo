# Frontend Design Document (React)

Audience: junior developers learning React and how a responsive UI talks to a JWT REST API.

## 1. Goals

Build a **responsive** React app (phone → desktop) where:

- Visitors can **sign up** as members or **log in**.
- Members edit **their own** profile (including picture + password).
- Coaches see a **dashboard**: completion flags, metrics, sort by age, age-group report.
- Branding is clear: product name **SwimTeamGo** is a hero-level signal on marketing/login surfaces.

## 2. Tech choices

| Choice | Why |
|--------|-----|
| Vite + React | Fast tooling, modern JSX |
| React Router | Client-side pages without full reloads |
| Fetch + thin API module | Easy to understand; no heavy state library required |
| CSS modules / plain CSS with variables | Responsive layout without fighting a huge UI kit |
| JWT in `localStorage` + React context | Survive refresh; simple for juniors |

> Production tip: prefer `httpOnly` cookies for tokens when you add a same-site reverse proxy. For this learning app, Bearer + localStorage is fine and easy to debug.

## 3. React concepts juniors should know

### Components

A component is a function that returns UI:

```jsx
function ProfileForm({ user, onSave }) {
  return <form onSubmit={onSave}>...</form>;
}
```

### State

`useState` holds values that change (form fields, loading flags).

### Effects

`useEffect` loads data when a page mounts (e.g. fetch profile once).

### Context

`AuthContext` holds `{ user, token, login, logout }` so every page can check the role without prop drilling.

### Conditional rendering by role

```jsx
{user.role === 'coach' ? <CoachNav /> : <MemberNav />}
```

Never hide security only in the UI — the **API** must also reject forbidden calls. The UI just improves UX.

## 4. React best practices (this project)

1. **One job per page/section** — login page logs in; dashboard shows coach metrics; profile page edits profile.  
2. **Controlled forms** — inputs bound to state; validate before submit.  
3. **Loading and error states** — always show something when a request is in flight or fails.  
4. **Protect routes** — `<RequireAuth role="coach">` redirects if missing/wrong role.  
5. **Keep API calls in one module** (`src/api/client.js`) — base URL, auth header, JSON parse.  
6. **Accessible labels** — every input has a `<label>`.  
7. **Responsive CSS** — mobile-first; stack columns under ~720px.  
8. **Do not overuse memoization** — no `useMemo`/`useCallback` unless measuring a real problem.  
9. **Optimistic UI sparingly** — wait for server confirmation for password/profile saves.

### Spring / backend mental model for frontend juniors

When Spring (or our Go API) returns `401`, clear the token and send the user to `/login`.  
When it returns `403`, show “You don’t have permission”.  
When it returns `400` with `{"error":"..."}`, show that message near the form.

## 5. Information architecture (pages)

| Route | Who | Purpose |
|-------|-----|---------|
| `/` | public | Landing with brand + CTA Login / Sign up |
| `/login` | public | Login form |
| `/signup` | public | Member registration |
| `/profile` | member + coach | Edit own profile, picture, nickname |
| `/change-password` | member + coach | Current + new password |
| `/coach` | coach | Metrics + member list (sort) + completion flags |
| `/coach/reports/age-groups` | coach | Age group report |
| `/coach/members/:id` | coach | Read-only view of a member |

## 6. Profile form fields

| Field | Required | Notes |
|-------|----------|-------|
| Full name | yes | |
| Nickname | no | Coach seed shows “Wahsh” |
| Email | yes | HTML5 + server validation |
| Phone | yes | International E.164 hint: `+96171234567` |
| Address | no | |
| Date of birth | yes | `<input type="date">` |
| Picture | no | File input; preview after upload |

**Completion flag (coach view):** green check when `profile_complete === true`, otherwise warning.

## 7. Coach dashboard UX

One composition for the coach home:

1. Header: SwimTeamGo + coach name/nickname.  
2. Metrics strip: total / complete / incomplete / rate.  
3. Controls: sort (`age` | `name`).  
4. Member table/list: name, age, email, phone, **complete flag**, link to detail.

Age-group report page: one section per group with member names.

## 8. Responsive rules

- Mobile: single column; hamburger or simple stacked nav.  
- Tablet/desktop: wider content max-width (~960–1100px), table for members.  
- Touch-friendly buttons (≥44px height).  
- Profile picture circular/avatar preview, not a hero collage.

## 9. Visual direction

- Brand-first landing and auth screens (SwimTeamGo large).  
- Aquatic atmosphere: deep teal → pool blue gradient background (not flat white).  
- Typography: distinctive display + readable body (avoid Inter/Roboto/Arial defaults).  
- Motion: subtle fade-in on page enter; soft hover on primary buttons (2–3 intentional motions).  
- Avoid purple-on-white AI clichés, heavy card grids in the hero, and emoji clutter.

## 10. API client sketch

```js
async function api(path, { method = 'GET', body, token, formData } = {}) {
  const headers = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body && !formData) {
    headers['Content-Type'] = 'application/json';
  }
  const res = await fetch(`${BASE}${path}`, {
    method,
    headers,
    body: formData || (body ? JSON.stringify(body) : undefined),
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }));
    throw new Error(err.error || 'Request failed');
  }
  if (res.status === 204) return null;
  return res.json();
}
```

## 11. Acceptance criteria (frontend)

- [ ] Responsive on phone and desktop  
- [ ] Signup (member) + login for both roles  
- [ ] Member sees only own profile tools  
- [ ] Coach dashboard: metrics, completion flags, sort by age, age groups  
- [ ] Change password for both roles  
- [ ] Picture upload with preview  
- [ ] International phone + email required; address optional; DOB required; nickname field present  
