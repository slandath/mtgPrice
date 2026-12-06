package dashboard

import (
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
)

type Page struct {
	Name       string
	ItemCount  int
	TotalCost  numeric.Decimal
	TotalValue numeric.Decimal
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	items, err := model.Query[models.Inventory]().WhereEq("user_id", user.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	page := Page{Name: user.Name, ItemCount: len(items)}
	for _, item := range items {
		page.TotalCost = page.TotalCost.Add(item.Cost)
		page.TotalValue = page.TotalValue.Add(item.CurrentPrice)
	}

	return web.View("dashboard.index", page)
}
