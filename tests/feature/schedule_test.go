package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/laraveltest"

	"app/commands"
	"app/services"
	"app/tests"
)

func TestPricesAreStaleWithoutAReport(t *testing.T) {
	client := tests.New(t)

	assertStale(t, client, true)
}

func TestPricesAreStaleAfterAWeek(t *testing.T) {
	client := tests.New(t)
	storeReportFinishedAgo(t, client, 7*24*time.Hour)

	assertStale(t, client, true)
}

func TestPricesAreFreshWithinAWeek(t *testing.T) {
	client := tests.New(t)
	storeReportFinishedAgo(t, client, 6*24*time.Hour)

	assertStale(t, client, false)
}

func storeReportFinishedAgo(t *testing.T, client *laraveltest.Client, ago time.Duration) {
	t.Helper()
	report := services.RefreshReport{FinishedAt: time.Now().Add(-ago)}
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
