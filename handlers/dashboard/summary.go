package dashboard

import (
	"sort"

	"go.laravel.com/numeric"

	"app/models"
)

type Holding struct {
	Item    models.Inventory
	Value   numeric.Decimal
	Cost    numeric.Decimal
	Gain    numeric.Decimal
	GainPct float64
}

type Summary struct {
	ItemCount   int
	MarketValue numeric.Decimal
	CostBasis   numeric.Decimal
	Gain        numeric.Decimal
	GainPct     float64
}

type Page struct {
	Name         string
	Summary      Summary
	Holdings     []Holding
	TopChart     string
	GainersChart string
	LosersChart  string
}

func summarize(items []models.Inventory) (Summary, []Holding) {
	summary := Summary{ItemCount: len(items)}
	holdings := make([]Holding, 0, len(items))
	for _, item := range items {
		quantity := numeric.New(item.Quantity, 0)
		value := item.CurrentPrice.Mul(quantity)
		cost := item.Cost.Mul(quantity)
		gain := value.Sub(cost)
		holdings = append(holdings, Holding{
			Item:    item,
			Value:   value,
			Cost:    cost,
			Gain:    gain,
			GainPct: percent(gain, cost),
		})
		summary.MarketValue = summary.MarketValue.Add(value)
		summary.CostBasis = summary.CostBasis.Add(cost)
		summary.Gain = summary.Gain.Add(gain)
	}
	summary.GainPct = percent(summary.Gain, summary.CostBasis)

	sort.Slice(holdings, func(i, j int) bool {
		if holdings[i].Value.Equal(holdings[j].Value) {
			return holdings[i].Item.Name < holdings[j].Item.Name
		}
		return holdings[i].Value.Cmp(holdings[j].Value) > 0
	})
	return summary, holdings
}

func percent(gain, cost numeric.Decimal) float64 {
	if cost.IsZero() {
		return 0
	}
	mult := gain.Mul(numeric.New(100, 0))
	quotient := mult.Div(cost, 2)
	return quotient.Float64()
}

func topHoldings(holdings []Holding, count int) []Holding {
	if len(holdings) < count {
		count = len(holdings)
	}
	return holdings[:count]
}

func gainers(holdings []Holding, count int) []Holding {
	sorted := append([]Holding(nil), holdings...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Gain.Equal(sorted[j].Gain) {
			return sorted[i].Item.Name < sorted[j].Item.Name
		}
		return sorted[i].Gain.Cmp(sorted[j].Gain) > 0
	})
	if len(sorted) < count {
		count = len(sorted)
	}
	return sorted[:count]
}

func losers(holdings []Holding, count int) []Holding {
	sorted := append([]Holding(nil), holdings...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Gain.Equal(sorted[j].Gain) {
			return sorted[i].Item.Name < sorted[j].Item.Name
		}
		return sorted[i].Gain.Cmp(sorted[j].Gain) < 0
	})
	if len(sorted) < count {
		count = len(sorted)
	}
	return sorted[:count]
}
