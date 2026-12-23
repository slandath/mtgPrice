package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/commands"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

func TestPricesAreStaleWithoutAReport(t *testing.T) {
	client := tests.New(t)

	assertStale(t, client, true)
}

func TestPricesAreStaleAfterAWeek(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	storeReport(t, client, services.RefreshReport{FinishedAt: client.Now().Add(-commands.RefreshInterval)})

	assertStale(t, client, true)
}

func TestPricesAreFreshWithinAWeek(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	storeReport(t, client, services.RefreshReport{FinishedAt: client.Now().Add(-commands.RefreshInterval + time.Second)})

	assertStale(t, client, false)
}

func TestPricesStayStaleWhenTCGplayerIsUnreachable(t *testing.T) {
	client := tests.New(t)
	createInventoryItem(t, client)
	httpclienttest.New(client).Respond("mpapi.tcgplayer.com/*", httpclienttest.FailedConnection())

	runRefresh(t, client)

	assertStale(t, client, true)
}

func TestPricesAreFreshWhenItemsHaveNoNormalPrice(t *testing.T) {
	client := tests.New(t)
	createInventoryItem(t, client)
	httpclienttest.New(client).Respond("mpapi.tcgplayer.com/*", httpclienttest.JSON([]map[string]any{
		{"printingType": "Foil", "marketPrice": 99.99},
	}))

	runRefresh(t, client)

	assertStale(t, client, false)
}

func createInventoryItem(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	user := createUser(t, client, nil)
	client.Create(factories.Inventory, func(item *models.Inventory) {
		item.UserID = user.ID
	})
}

func runRefresh(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	if err := (jobs.RefreshPrices{}).Handle(client.Context()); err != nil {
		t.Fatalf("refreshing prices: %v", err)
	}
}

func storeReport(t *testing.T, client *laraveltest.Client, report services.RefreshReport) {
	t.Helper()
	if err := cache.Put(client.Context(), services.RefreshReportKey, report, services.RefreshReportTTL); err != nil {
		t.Fatalf("storing refresh report: %v", err)
	}
}

func assertStale(t *testing.T, client *laraveltest.Client, want bool) {
	t.Helper()
	stale, err := commands.PricesAreStale(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stale != want {
		t.Fatalf("PricesAreStale() = %v, want %v", stale, want)
	}
}
