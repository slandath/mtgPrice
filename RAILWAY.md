# Railway deployment

One image, three services, one Postgres plugin. All services use the `Dockerfile`
in this repo. The entrypoint runs `./app migrate --force` first (migrations hold
a database lock, so concurrent runs are safe), then the service command.

| Service | Start command | Purpose |
| --- | --- | --- |
| web | `./entrypoint.sh` | Serves the app. Health check path `/up`. |
| worker | `./entrypoint.sh queue:work` | Runs queued jobs, including the weekly price refresh. |
| scheduler | `./app schedule:run`, on a cron of `0 * * * *` | Ticks hourly. Each tick queues `RefreshPrices` once the last refresh is 7+ days old, or when the last run couldn't reach TCGplayer for any item (`commands/schedule.go`). Create as a cron service, not a persistent one. |

Deploy order matters once: bring up Postgres and the web service first so the
first migration creates the tables; the worker and scheduler join after.

## Environment

Set on all three services:

| Variable | Value |
| --- | --- |
| `APP_ENV` | `production` |
| `APP_DEBUG` | `false` |
| `APP_KEY` | Output of `./app key:generate --show`, unique per environment |
| `APP_URL` | The web service's public URL, e.g. `https://xxx.up.railway.app` |
| `DATABASE_URL` | Provided by the Postgres plugin |
| `PORT` | Provided by Railway; the entrypoint maps it to `SERVER_PORT` |
| `CACHE_STORE` | Shared cache backend; the entrypoint defaults it to `database` so the worker and web service see the same refresh reports (framework default is process-local `memory`) |

Plus the app's own settings: `GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET`,
`DISCORD_CLIENT_ID`, `DISCORD_CLIENT_SECRET`, and `ADMIN_EMAILS` (comma-separated,
promoted to admin on login). Register `APP_URL/auth/github/callback` and
`APP_URL/auth/discord/callback` with both providers.

`APP_URL` must match the public host: page routes reject other hosts with a 400,
while `/up` answers regardless, so keep the health check on `/up`.

## Notes

- `QUEUE_CONNECTION` defaults to `database`; no extra broker is needed.
- The price refresh runs weekly, driven by a staleness check rather than a fixed
  minute, because Railway cron ticks start a few minutes late (`commands/schedule.go`). One-off and rehearsal
  runs: `import:betterauth --dry-run` for imports, and the refresh-all button in
  the app for prices.
