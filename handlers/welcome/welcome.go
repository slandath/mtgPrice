package welcome

import (
	laravel "go.laravel.com"
	"go.laravel.com/web"

	"app/models"
)

type Page struct {
	LaravelVersion string
}

func Show(r *web.Request) *web.Response {
	if models.CurrentUser(r) != nil {
		return web.Redirect("/dashboard")
	}
	return web.View("welcome", Page{LaravelVersion: laravel.Version})
}
