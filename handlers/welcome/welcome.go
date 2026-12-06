package welcome

import (
	laravel "go.laravel.com"
	"go.laravel.com/web"
)

type Page struct {
	LaravelVersion string
}

func Show(r *web.Request) *web.Response {
	return web.View("welcome", Page{LaravelVersion: laravel.Version})
}
