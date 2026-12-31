package dashboard

import (
	"cmp"
	"html/template"
	"image/color"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type DashboardPage struct {
	Name         string
	Summary      Summary
	Holdings     []Holding
	TopChart     template.HTML
	GainersChart template.HTML
	LosersChart  template.HTML
	HasCharts    bool
	GainTone     string
	ReturnTone   string
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	items, err := model.Query[models.Inventory]().WhereEq("user_id", user.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	summary, holdings := summarize(items)
	top := topHoldings(holdings, 5)
	topGainers := gainers(holdings, 3)
	topLosers := losers(holdings, 3)

	page := DashboardPage{
		Name:       user.Name,
		Summary:    summary,
		Holdings:   holdings,
		GainTone:   tone(summary.Gain.Sign()),
		ReturnTone: tone(cmp.Compare(summary.GainPct, 0)),
	}
	if len(holdings) > 0 {
		page.HasCharts = true
		if chart, err := topChart(top); err != nil {
			return web.Fail(err)
		} else {
			page.TopChart = template.HTML(chart)
		}
		if chart, err := moversChart("Biggest gainers", topGainers, leaf); err != nil {
			return web.Fail(err)
		} else {
			page.GainersChart = template.HTML(chart)
		}
		if chart, err := moversChart("Biggest losers", topLosers, brick); err != nil {
			return web.Fail(err)
		} else {
			page.LosersChart = template.HTML(chart)
		}
	}

	return web.View("dashboard.index", page)
}

// tone is the Bootstrap text color for a gain, so templates never compare numbers.
func tone(sign int) string {
	switch {
	case sign > 0:
		return "success"
	case sign < 0:
		return "danger"
	}
	return ""
}

func topChart(top []Holding) (string, error) {
	names, values := chartLabels(top, func(holding Holding) float64 {
		return holding.Value.Float64()
	})
	return barChart("Top positions by market value", names, values, emerald)
}

func moversChart(title string, movers []Holding, fill color.Color) (string, error) {
	names, values := chartLabels(movers, func(holding Holding) float64 {
		return holding.Gain.Float64()
	})
	return barChart(title, names, values, fill)
}
