# mtgPrice

A personal inventory tracker for sealed Magic: The Gathering product, with live
market prices from TCGplayer. Server-rendered Laravel Go application: one binary,
Postgres, no SPA.

## What it does

- **Inventory.** Each user keeps a private list of sealed items with a name,
  quantity, purchase cost, product URL, and current market price. Names sort
  A–Z. Users only ever see their own items — another user's item reads as
  not-found, never forbidden.
- **Price refresh.** Prices come from TCGplayer's unofficial product API
  (`Normal` printings only). Three ways to refresh: a per-item fetch-price
  button, a global refresh-all button, and an hourly scheduled job that queues
  the same work. Refresh runs on a queue worker, so the web request returns
  immediately; one unfetchable item counts as failed without failing the batch.
  The global button is admin-only unless an admin opens it to everyone with the
  `refresh_all_open` feature flag.
- **Login.** GitHub via the framework's social login, plus Discord as a
  registered OAuth2 provider. A second provider with the same verified email
  links into the existing account instead of creating a duplicate. New accounts
  need a verified email; cancelled logins return to the login page.
- **Dashboard.** Item count, total purchase cost, and total current value
  across your inventory.
- **Admins and bans.** Users carry a role and soft ban fields. Admins always
  pass the refresh gate and can be bootstrapped with `ADMIN_EMAILS`. Banned
  users (until `ban_expires`, if set) are logged out on their next request and
  refused re-login.
- **Import.** `import:betterauth` migrates users, linked provider accounts, and
  inventory from a Better Auth Postgres copy: text IDs are remapped, the first
  linked provider wins, roles/bans/images/timestamps carry over, and sessions
  are dropped (everyone re-logs in once). A reconciliation table gates the run
  — any mismatch fails the command. `--dry-run` previews without writing.

## Domain rules worth knowing

- Validation: name required, max 100 chars; quantity required, minimum 1; cost
  required, minimum 0; URL required, must be an `http(s)` URL. Updates accept
  any subset of name/quantity/cost (never the URL). Invalid form posts redirect
  back with errors; missing or foreign items are 404, guests redirect to login.
- Money is exact decimal throughout; prices store with two decimal places.
- The product ID is parsed from the item's TCGplayer URL (`/product/{id}`);
  unparseable URLs simply report "could not fetch price".

## Develop

Requires Go 1.27+, Node 22+, and Postgres.

```sh
cp .env.example .env
go run . key:generate
go run . migrate
npm install
npm run build
go run . serve
```

Useful commands:

```sh
go test ./...                        # feature suite (needs local Postgres)
go vet ./... && gofmt -l .           # static checks
npm run check                        # frontend lint/format/typecheck
go run . queue:work                  # run queued jobs (price refresh)
go run . schedule:run                # dispatch due scheduled tasks
go run . import:betterauth --source= # import from a Better Auth database
go run . route:list                  # all routes
```

Feature specs live in `specs/` (see `specs/bootstrap-styling.md` for the
interface direction). Conventions for this codebase are in `AGENTS.md`.
