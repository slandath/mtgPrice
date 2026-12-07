package dashboard

import (
	"testing"

	"go.laravel.com/numeric"

	"app/models"
)

func testItem(name string, quantity int64, cost, price numeric.Decimal) models.Inventory {
	return models.Inventory{
		Name:         name,
		Quantity:     quantity,
		Cost:         cost,
		CurrentPrice: price,
	}
}

func TestSummarizeWeightsByQuantity(t *testing.T) {
	items := []models.Inventory{
		testItem("Alpha", 2, numeric.New(500, 2), numeric.New(1250, 2)),
		testItem("Beta", 1, numeric.New(2000, 2), numeric.New(1500, 2)),
	}

	summary, holdings := summarize(items)

	if summary.ItemCount != 2 {
		t.Fatalf("expected 2 items, got %d", summary.ItemCount)
	}
	if !summary.MarketValue.Equal(numeric.New(4000, 2)) {
		t.Fatalf("expected market value 40.00, got %s", summary.MarketValue.String())
	}
	if !summary.CostBasis.Equal(numeric.New(3000, 2)) {
		t.Fatalf("expected cost basis 30.00, got %s", summary.CostBasis.String())
	}
	if !summary.Gain.Equal(numeric.New(1000, 2)) {
		t.Fatalf("expected gain 10.00, got %s", summary.Gain.String())
	}
	if summary.GainPct < 33.33 || summary.GainPct > 33.34 {
		t.Fatalf("expected gain pct 33.33, got %f", summary.GainPct)
	}

	if holdings[0].Item.Name != "Alpha" || holdings[1].Item.Name != "Beta" {
		t.Fatalf("expected holdings sorted by value, got %s then %s", holdings[0].Item.Name, holdings[1].Item.Name)
	}
	if !holdings[0].Gain.Equal(numeric.New(1500, 2)) {
		t.Fatalf("expected Alpha gain 15.00, got %s", holdings[0].Gain.String())
	}
}

func TestSummarizeHandlesZeroCost(t *testing.T) {
	items := []models.Inventory{
		testItem("Freebie", 1, numeric.New(0, 0), numeric.New(1000, 2)),
	}

	summary, holdings := summarize(items)

	if summary.GainPct != 0 {
		t.Fatalf("expected zero gain pct for zero cost, got %f", summary.GainPct)
	}
	if holdings[0].GainPct != 0 {
		t.Fatalf("expected zero item gain pct for zero cost, got %f", holdings[0].GainPct)
	}
}

func TestShortenKeepsCharacterBoundaries(t *testing.T) {
	if got := shorten("Short"); got != "Short" {
		t.Fatalf("short names must pass through, got %q", got)
	}
	long := "abcdefghijklmnopqrstéab"
	got := shorten(long)
	want := string([]rune(long)[:21]) + "…"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestGainersAndLosers(t *testing.T) {
	items := []models.Inventory{
		testItem("Winner", 1, numeric.New(100, 2), numeric.New(500, 2)),
		testItem("Flat", 1, numeric.New(100, 2), numeric.New(100, 2)),
		testItem("Loser", 1, numeric.New(500, 2), numeric.New(100, 2)),
	}

	_, holdings := summarize(items)

	top := gainers(holdings, 1)
	if len(top) != 1 || top[0].Item.Name != "Winner" {
		t.Fatal("expected Winner as top gainer")
	}
	bottom := losers(holdings, 1)
	if len(bottom) != 1 || bottom[0].Item.Name != "Loser" {
		t.Fatal("expected Loser as top loser")
	}
}
