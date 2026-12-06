package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/inventory"
	"app/handlers/sessions"
	"app/handlers/sociallogin"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Get("/auth/{provider}/redirect", sociallogin.Redirect)
		route.Get("/auth/{provider}/callback", sociallogin.Callback)
	})

	signedIn := route.Middleware(auth.Authenticate{})
	signedIn.Get("/dashboard", dashboard.Show).Name("dashboard")
	signedIn.Post("/logout", sessions.Destroy).Name("logout")
	signedIn.Get("/inventory", inventory.Index).Name("inventory.index")
	signedIn.Get("/inventory/create", inventory.Create).Name("inventory.create")
	signedIn.Post("/inventory", inventory.Store).Name("inventory.store")
	signedIn.Get("/inventory/{item}/edit", inventory.Edit).Name("inventory.edit")
	signedIn.Patch("/inventory/{item}", inventory.Update).Name("inventory.update")
	signedIn.Delete("/inventory/{item}", inventory.Destroy).Name("inventory.destroy")
	signedIn.Patch("/inventory/{item}/fetch-price", inventory.FetchPrice).Name("inventory.fetch-price")
	signedIn.Post("/inventory/refresh-all", inventory.RefreshAll).Name("inventory.refresh-all")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
