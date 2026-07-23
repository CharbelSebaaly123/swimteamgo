# Spec 03 — Coach metrics and reports

## Goal
Coach-only endpoints for roster, metrics, age sort, age groups.

## Tasks
1. `GET /api/coach/members?sort=age|name`
2. `GET /api/coach/members/{id}`
3. `GET /api/coach/metrics`
4. `GET /api/coach/reports/age-groups`
5. Role middleware returns 403 for members

## Acceptance
- Sort by age works
- Metrics include completion counts
- Age groups bucket members correctly
- Member token gets 403 on coach routes
