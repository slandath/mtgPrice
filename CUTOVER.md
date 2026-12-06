# Cutover checklist

Maintenance-window cutover from the Node service to this app, with the old
service kept warm for 7 days as instant rollback. The named rollback decision-maker
is the person running this checklist (record the name in the log below).

## 0. Pre-requisites (before the window)

- [ ] Railway: Postgres plugin, web service (health check `/up`), worker service
  (`./entrypoint.sh queue:work`), hourly cron scheduler (`./app schedule:run`).
  See [RAILWAY.md](RAILWAY.md).
- [ ] All secrets set on all three services: `APP_KEY` (unique to production),
  `APP_URL` (public web URL), `DATABASE_URL`, `GITHUB_CLIENT_ID/SECRET`,
  `DISCORD_CLIENT_ID/SECRET`, `ADMIN_EMAILS`.
- [ ] OAuth callback URLs registered with both providers:
  `APP_URL/auth/github/callback`, `APP_URL/auth/discord/callback`.
- [ ] Rehearsal done at least once against a production copy:
  `import:betterauth --source=<copy-DSN> --dry-run`, then a full rehearsal
  import into a scratch database with clean reconciliation.
- [x] User notice: single user (the operator) — self-notified, no broadcast needed.
- [x] Rollback decision-maker: the operator. Triggers: import
  reconciliation fails, `/up` unhealthy 10 minutes after switch, login broken
  for either provider, inventory counts wrong on spot check.

## 1. Freeze (T+0)

- [ ] Stop writes on the old service (maintenance mode / stop the Node service).
  Reads may stay up until the switch if desired.
- [ ] Snapshot the old database. Record snapshot id: ______________.
- [ ] Record source counts from the old database:
  `select count(*) from "user";`, `select count(*) from account;`,
  `select count(*) from inventory;`.

## 2. Import (target: fresh production database)

- [ ] Run against the frozen source (a copy, never the live original):
  `./app import:betterauth --source=<frozen-copy-DSN>`.
- [ ] Gate: command exits 0 and prints the reconciliation table with zero
  mismatches. Any mismatch stops the cutover — do not switch traffic.
- [ ] Spot check: log in as the admin email, confirm inventory counts and at
  least 3 item prices match the old service.

## 3. Switch

- [ ] Point traffic at the new web service (Railway domain swap).
- [ ] `/up` → 200, `/login` shows both providers, GitHub and Discord logins
  each verified with a real account, one inventory write and one price fetch work.
- [ ] Old service stays deployed but stopped (or scaled to zero) — do not delete.

## 4. Watch (7 days)

- [ ] Worker processing (`queue:work` logs show the hourly `RefreshPrices` run).
- [ ] Scheduler cron firing hourly.
- [ ] Rollback stays one action away: restart the old service and swap the
  domain back, then decide how to handle rows written to the new database
  during the outage window before any second attempt.

## 5. Confirm and clean up (day 7, only when healthy)

- [ ] Confirm: logins, inventory, refresh all working for a full week.
- [ ] Decommission the old service and its database snapshot per your retention
  policy. Until this step, the cutover is not finished.

## Log

| Time | Step | Result | By |
| --- | --- | --- | --- |
| 2026-12-06 | Freeze old backend (`railway down`) | 404, verified dark | operator + agent |
| 2026-12-06 | Snapshot frozen DB → `~/mtgprice-cutover/mtgprice-freeze-20261206-122810.dump` (22KB) | counts: 1 user, 1 account, 72 items | agent |
| 2026-12-06 | Live import `./app import:betterauth` from frozen copy | 1 user, 72/72 items, 0 mismatches, exit 0 | agent |
| 2026-12-06 | Verified production DB (1 user, 72 linked items); temp proxy removed | counts match | agent |
| 2026-12-06 | Traffic switch: user logged in via GitHub on the new URL | login works | operator |
| 2026-12-06 | Worker confirmed processing from `database:default` queue | running | agent | --- |
| | | | |
