# Spec 05 — Seed data and runbook

## Goal
Demo-ready accounts without fabricated photos; README runbook.

## Tasks
1. On boot, ensure admin (Labib Waked / Wahsh) and member Maroun Labib Waked exist
2. Do **not** seed generated portrait files — users upload real pictures; API resizes on upload
3. Root README with how to run backend + frontend

## Acceptance
- Fresh DB shows both users (pictures empty until upload)
- Upload converts/resizes the actual chosen file
- README documents default passwords and change-password flow
