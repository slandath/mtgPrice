package feature_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

const importSourceDSN = "postgres://postgres@127.0.0.1/postgres"

func setupLegacySource(t testing.TB, ctx context.Context, name string) string {
	t.Helper()

	admin, err := pgx.Connect(ctx, importSourceDSN)
	if err != nil {
		t.Fatalf("connecting to postgres: %v", err)
	}
	defer admin.Close(ctx)

	dsn := fmt.Sprintf("postgres://postgres@127.0.0.1/%s", name)
	if _, err := admin.Exec(ctx, fmt.Sprintf("drop database if exists %s with (force)", name)); err != nil {
		t.Fatalf("dropping old source db: %v", err)
	}
	if _, err := admin.Exec(ctx, fmt.Sprintf("create database %s", name)); err != nil {
		t.Fatalf("creating source db: %v", err)
	}

	source, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("connecting to source db: %v", err)
	}
	defer source.Close(ctx)

	schema := `
create table "user" (
	id text primary key,
	name text not null,
	email text not null unique,
	email_verified boolean not null default false,
	image text,
	created_at timestamptz not null default now(),
	updated_at timestamptz not null default now(),
	role text not null default 'user',
	banned boolean not null default false,
	ban_reason text,
	ban_expires timestamptz
);
create table account (
	id text primary key,
	account_id text not null,
	provider_id text not null,
	user_id text not null,
	created_at timestamptz not null default now()
);
create table inventory (
	id uuid primary key,
	user_id text not null,
	name text not null,
	quantity integer not null default 1,
	current_price numeric(10,2) not null default '0.00',
	cost numeric(10,2) not null,
	url text not null,
	created_at timestamptz not null default now(),
	updated_at timestamptz not null default now()
);`
	if _, err := source.Exec(ctx, schema); err != nil {
		t.Fatalf("creating legacy schema: %v", err)
	}

	return dsn
}

func seedLegacySource(t testing.TB, ctx context.Context, dsn string) {
	t.Helper()

	source, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("connecting to source db: %v", err)
	}
	defer source.Close(ctx)

	if _, err := source.Exec(ctx, `insert into "user"
		(id, name, email, email_verified, image, role, banned, ban_reason, created_at, updated_at) values
		('user-1', 'Taylor Otwell', 'taylor@laravel.com', true, 'https://example.com/taylor.png', 'admin', false, null, '2024-01-02 03:04:05+00', '2024-01-02 03:04:05+00'),
		('user-2', 'Nuno Maduro', 'nuno@laravel.com', false, null, 'user', true, 'spam', '2024-02-03 04:05:06+00', '2024-02-03 04:05:06+00')`); err != nil {
		t.Fatalf("seeding legacy users: %v", err)
	}
	if _, err := source.Exec(ctx, `insert into account (id, account_id, provider_id, user_id) values
		('account-1', 'github-123', 'github', 'user-1'),
		('account-2', 'discord-456', 'discord', 'user-1')`); err != nil {
		t.Fatalf("seeding legacy accounts: %v", err)
	}
	if _, err := source.Exec(ctx, `insert into inventory (id, user_id, name, quantity, current_price, cost, url) values
		('11111111-1111-1111-1111-111111111111', 'user-1', 'Black Lotus', 1, '999.99', '10.00', 'https://www.tcgplayer.com/product/12345/magic-black-lotus'),
		('22222222-2222-2222-2222-222222222222', 'user-1', 'Mox Pearl', 2, '0.00', '5.50', 'https://www.tcgplayer.com/product/67890/magic-mox-pearl'),
		('33333333-3333-3333-3333-333333333333', 'user-2', 'Ancestral Recall', 1, '199.50', '20.00', 'https://www.tcgplayer.com/product/11111/magic-ancestral-recall')`); err != nil {
		t.Fatalf("seeding legacy inventory: %v", err)
	}
}

func TestImportBetterauth(t *testing.T) {
	client := tests.New(t)
	dsn := setupLegacySource(t, client.Context(), "laravel_test_import_source")
	seedLegacySource(t, client.Context(), dsn)

	client.Command("import:betterauth --source=" + dsn).
		AssertSuccessful().
		AssertOutputContains("Source rows").
		AssertErrorOutputContains("Imported 2 users and 3 inventory items.")

	client.AssertDatabaseHas("users", db.Values{
		"email":       "taylor@laravel.com",
		"role":        "admin",
		"provider":    "github",
		"provider_id": "github-123",
		"image":       "https://example.com/taylor.png",
	})
	client.AssertDatabaseHas("users", db.Values{
		"email":      "nuno@laravel.com",
		"banned":     true,
		"ban_reason": "spam",
	})

	taylor, err := model.Query[models.User]().WhereEq("email", "taylor@laravel.com").Sole(client.Context())
	if err != nil {
		t.Fatalf("reading imported user: %v", err)
	}
	if taylor.EmailVerifiedAt == nil {
		t.Fatal("expected verified email to carry over")
	}
	if got := taylor.CreatedAt.Format("2006-01-02"); got != "2024-01-02" {
		t.Fatalf("expected original created_at, got %s", got)
	}

	nuno, err := model.Query[models.User]().WhereEq("email", "nuno@laravel.com").Sole(client.Context())
	if err != nil {
		t.Fatalf("reading imported user: %v", err)
	}

	items, err := model.Query[models.Inventory]().WhereEq("user_id", taylor.ID).Get(client.Context())
	if err != nil {
		t.Fatalf("reading imported inventory: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items for taylor, got %d", len(items))
	}
	byName := map[string]models.Inventory{}
	for _, item := range items {
		byName[item.Name] = item
	}
	lotus := byName["Black Lotus"]
	if lotus.Quantity != 1 || lotus.Cost.String() != "10.00" || lotus.CurrentPrice.String() != "999.99" {
		t.Fatalf("lotus mismatch: %+v", lotus)
	}
	if lotus.URL != "https://www.tcgplayer.com/product/12345/magic-black-lotus" {
		t.Fatalf("lotus url mismatch: %q", lotus.URL)
	}

	nunoItems, err := model.Query[models.Inventory]().WhereEq("user_id", nuno.ID).Get(client.Context())
	if err != nil {
		t.Fatalf("reading nuno inventory: %v", err)
	}
	if len(nunoItems) != 1 || nunoItems[0].Name != "Ancestral Recall" {
		t.Fatalf("unexpected nuno inventory: %+v", nunoItems)
	}
}

func TestImportBetterauthDryRun(t *testing.T) {
	client := tests.New(t)
	dsn := setupLegacySource(t, client.Context(), "laravel_test_import_dry_run")
	seedLegacySource(t, client.Context(), dsn)

	client.Command("import:betterauth --source=" + dsn + " --dry-run").AssertSuccessful()

	count, err := model.Query[models.User]().Count(client.Context())
	if err != nil {
		t.Fatalf("counting users: %v", err)
	}
	if count != 0 {
		t.Fatalf("dry run wrote %d users", count)
	}
}

func TestImportAcceptsLongURLs(t *testing.T) {
	client := tests.New(t)
	dsn := setupLegacySource(t, client.Context(), "laravel_test_import_long_url")

	source, err := pgx.Connect(client.Context(), dsn)
	if err != nil {
		t.Fatalf("connecting to source db: %v", err)
	}
	defer source.Close(client.Context())
	if _, err := source.Exec(client.Context(), `insert into "user" (id, name, email) values
		('user-9', 'Long URL', 'long@example.com')`); err != nil {
		t.Fatalf("seeding user: %v", err)
	}
	longURL := "https://www.tcgplayer.com/product/484906/" + strings.Repeat("a", 260)
	if _, err := source.Exec(client.Context(), `insert into inventory (id, user_id, name, quantity, current_price, cost, url) values
		('99999999-9999-9999-9999-999999999999', 'user-9', 'Long URL Item', 1, '1.00', '1.00', $1)`, longURL); err != nil {
		t.Fatalf("seeding item: %v", err)
	}

	client.Command("import:betterauth --source=" + dsn).AssertSuccessful()

	client.AssertDatabaseHas("inventory", db.Values{"name": "Long URL Item", "url": longURL})
}

func TestImportBetterauthNeedsSource(t *testing.T) {
	client := tests.New(t)

	client.Command("import:betterauth").
		AssertFailed().
		AssertErrorOutputContains("IMPORT_SOURCE_DATABASE_URL")
}
