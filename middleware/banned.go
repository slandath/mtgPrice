package middleware

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/models"
)

func DenyBanned(r *web.Request, next web.Next) *web.Response {
	if user := models.CurrentUser(r); user != nil && user.BanActive(date.Now(r)) {
		if err := auth.Logout(r); err != nil {
			return web.Fail(err)
		}

		return web.Redirect("/login").With("status", "This account has been banned.")
	}

	return next(r)
}
