---
name: ui-verification
description: Boots the dev server against the Railway dev database and verifies UI changes with screenshots at desktop and phone widths. Use after any change that affects what the user sees.
---

# UI Verification — Final

**Status:** Final (accepted)
**Source:** verification-process interview — boot a dev server and screenshot the UI after code changes.

## Goal

Every UI-affecting change is verified by looking at the rendered pages (change works, no layout fallout), not just by builds and HTML assertions.

## Known facts (researched, not decided)

- Dev boot is `npm run dev` (air server + queue + vite) against Postgres; `bootstrap/app.go` wires the `postgres` driver only.
- A same-project Railway `dev` environment with its own Postgres will back DevWork; the laptop points at it via gitignored local `.env` (`DATABASE_URL`). Provisioning is deferred to implementation.
- Screenshots run through preview tabs on the dev port, resizable to phone widths.
- Automated coverage stays in the `testing-laravel-go-apps` skill (feature tests, fakes); this skill covers looking at the real rendered UI.

## Decisions (Final)

1. Placement — SETTLED: separate skill doc (this file) plus a one-line reference in `AGENTS.md` Skills list. `AGENTS.md` stays lean.
2. Skill name — SETTLED: `ui-verification`.
3. Dev database — SETTLED: hosted Postgres in a same-project Railway `dev` environment, reached via local `.env`; no local Postgres required. Until that environment is provisioned, boot against the local Postgres that `.env` `DATABASE_URL` points at, seeded the same way, so the sign-off gate below still applies.
4. Trigger scope — SETTLED: screenshots required for UI-affecting changes only (templates, CSS, routes/nav, view data and formatting). Pure backend work stays on `go test` + build.
5. Capture set — SETTLED: every page the change touches (at minimum the changed page, plus pages sharing what changed, e.g. layout/drawer edits mean all pages), each at desktop and ~390px phone widths.
6. Seed data — SETTLED: dedicated repeatable dev seed — one known admin user plus ~25 items with big prices, mixed gains/losses, and one unfetchable URL — so pagination, separators, cards/charts, and the failure banner all render identically every run.
7. Sign-off — SETTLED: the agent opens and views every captured screenshot — change visible as intended, no layout fallout at both widths — before reporting done; either failure blocks the handoff. Unviewed captures prove nothing.
8. Component check — SETTLED (amendment 2026-12-30, owner): before capturing, run the `bootstrap-ui` skill's component check and put its **Bootstrap components** list in the PR body. While viewing the screenshots, also look for anything that should be a Bootstrap component but isn't, such as a bare `<details>`, a hand-built menu or a custom banner, and for JavaScript doing what CSS could. Either one blocks the handoff the same way layout fallout does, but only for elements this PR adds or changes. Known stand-ins in views the PR doesn't edit (the `bootstrap-ui` skill's "Known stand-ins" list) may appear in the screenshots and don't block; they're replaced when that view is next touched.

## Scope contract (this grill)

- **Artifacts:** this skill file plus a one-line `AGENTS.md` Skills reference. No runtime code, no tests, no PRs.
- **Done means:** decisions above settled and the file marked Final after explicit acceptance.
- **Deferred:** provisioning the Railway `dev` database, and any implementation work, return for their own go-ahead.
