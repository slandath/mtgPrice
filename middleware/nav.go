package middleware

import (
	"strings"

	"go.laravel.com/view"
	"go.laravel.com/web"
)

func ShareNav(r *web.Request, next web.Next) *web.Response {
	nav := ""
	switch {
	case strings.HasPrefix(r.URL.Path, "/inventory"):
		nav = "inventory"
	case strings.HasPrefix(r.URL.Path, "/dashboard"):
		nav = "dashboard"
	case strings.HasPrefix(r.URL.Path, "/login"):
		nav = "login"
	}

	return next(view.Share(r, "nav", nav))
}
