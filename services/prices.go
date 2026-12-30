package services

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

var productID = regexp.MustCompile(`/product/(\d+)`)

type RefreshSummary struct {
	Updated     int
	Failed      int
	Errored     int
	Total       int
	FailedNames []string
}

type RefreshReport struct {
	RunID       string    `json:"run_id"`
	Updated     int       `json:"updated"`
	Failed      int       `json:"failed"`
	Errored     int       `json:"errored"`
	Total       int       `json:"total"`
	FailedNames []string  `json:"failed_names"`
	FinishedAt  time.Time `json:"finished_at"`
}

// FetchesAllErrored reports a run where TCGplayer couldn't be reached for any
// item, such as an outage, as opposed to items that just have no Normal price.
func (r RefreshReport) FetchesAllErrored() bool {
	return r.Total > 0 && r.Errored == r.Total
}

const RefreshReportKey = "price_refresh:last"

const RefreshReportTTL = 30 * 24 * time.Hour

type RefreshPending struct {
	RunID     string    `json:"run_id"`
	StartedAt time.Time `json:"started_at"`
}

const RefreshPendingKey = "price_refresh:pending"

const RefreshPendingTTL = time.Hour

// RefreshFailure is kept apart from the report so a failed run doesn't reset
// the stale check's clock.
type RefreshFailure struct {
	RunID    string    `json:"run_id"`
	FailedAt time.Time `json:"failed_at"`
}

const RefreshFailureKey = "price_refresh:failed"

type pricePoint struct {
	PrintingType string `json:"printingType"`
	MarketPrice  any    `json:"marketPrice"`
}

func (s *Services) FetchMarketPrice(ctx context.Context, productURL string) (numeric.Decimal, bool, error) {
	match := productID.FindStringSubmatch(productURL)
	if match == nil {
		return numeric.New(0, 0), false, nil
	}

	res, err := httpclient.Timeout(10*time.Second).
		Headers(map[string]string{
			"User-Agent": "Mozilla/5.0",
			"Origin":     "https://www.tcgplayer.com",
			"Referer":    "https://www.tcgplayer.com/",
		}).
		AcceptJSON().
		Get(ctx, "https://mpapi.tcgplayer.com/v2/product/"+match[1]+"/pricepoints")
	if err != nil {
		return numeric.New(0, 0), false, err
	}

	points, err := res.JSON[[]pricePoint]()
	if err != nil {
		return numeric.New(0, 0), false, err
	}

	for _, point := range points {
		if point.PrintingType != "Normal" {
			continue
		}
		price, ok := parsePrice(point.MarketPrice)
		if !ok {
			return numeric.New(0, 0), false, nil
		}
		return price, true, nil
	}

	return numeric.New(0, 0), false, nil
}

func parsePrice(value any) (numeric.Decimal, bool) {
	switch price := value.(type) {
	case float64:
		parsed, err := numeric.Parse(strconv.FormatFloat(price, 'f', -1, 64))
		return parsed, err == nil
	case string:
		parsed, err := numeric.Parse(price)
		return parsed, err == nil
	default:
		return numeric.New(0, 0), false
	}
}

func (s *Services) RefreshAllPrices(ctx context.Context) (RefreshSummary, error) {
	items, err := model.Query[models.Inventory]().Get(ctx)
	if err != nil {
		return RefreshSummary{}, err
	}

	summary := RefreshSummary{Total: len(items)}
	for i := range items {
		price, ok, err := s.FetchMarketPrice(ctx, items[i].URL)
		if err != nil {
			summary.Errored++
		}
		if err != nil || !ok {
			summary.Failed++
			summary.FailedNames = append(summary.FailedNames, items[i].Name)
			continue
		}
		// Only the price: the rows were loaded before the loop, so saving the
		// whole row would undo any edit made while earlier items were fetched.
		if err := model.Update(ctx, &items[i], db.Values{"current_price": price}); err != nil {
			summary.Failed++
			summary.FailedNames = append(summary.FailedNames, items[i].Name)
			continue
		}
		summary.Updated++
	}
	slices.Sort(summary.FailedNames)

	return summary, nil
}
