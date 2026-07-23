# Spec 01 — Backend scaffolding, models, auth/JWT

## Goal
Boot a Go REST server with SQLite, user model, signup (members), login (JWT), and default coach `admin`.

## Tasks
1. `go mod init` + Chi router + SQLite driver + bcrypt + JWT libs
2. Migrate `users` table
3. Seed coach: username `admin`, name Labib Waked, nickname Wahsh
4. Endpoints: `POST /api/auth/signup`, `POST /api/auth/login`, `GET /api/health`
5. JWT middleware skeleton

## Acceptance
- Server starts on `:8080`
- Login as `admin` / `Admin123!` returns JWT with role `coach`
- Signup creates role `member` only
