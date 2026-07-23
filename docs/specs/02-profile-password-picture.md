# Spec 02 — Profile, password change, picture upload

## Goal
Own-profile CRUD, change-password for both roles, picture upload with resize.

## Tasks
1. `GET/PUT /api/profile`
2. Validate email, E.164 phone, mandatory DOB, optional address, nickname
3. Compute `profile_complete`
4. `POST /api/auth/change-password`
5. `POST /api/profile/picture` → resize ≤512px JPEG
6. Serve `/uploads/*`

## Acceptance
- Member cannot update another user
- Invalid phone rejected
- Uploaded image file size smaller than original large photo
- Password change requires current password
