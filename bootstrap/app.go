package bootstrap

import (
	"context"
	"html/template"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/features"
	"app/handlers/sociallogin"
	"app/jobs"
	"app/listeners"
	"app/middleware"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Proxies = []string{"*"}
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(web.MiddlewareFunc(middleware.DenyBanned))
			m.Web.Append(web.MiddlewareFunc(middleware.ShareNav))
		},
		Views: resources.Views,
		ViewFuncs: func(ctx context.Context) template.FuncMap {
			return template.FuncMap{
				"money":       formatMoney,
				"signedMoney": signedMoney,
			}
		},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,
		Features:  features.All,

		Services: laravel.BuildServices(services.New),

		Register: func(app *laravel.Registrar) error {
			app.SocialProvider("discord", social.OAuth2{
				AuthorizeURL: "https://discord.com/oauth2/authorize",
				TokenURL:     "https://discord.com/api/oauth2/token",
				Scopes:       []string{"identify", "email"},
				ClientID:     app.Env().String("DISCORD_CLIENT_ID", ""),
				ClientSecret: app.Env().String("DISCORD_CLIENT_SECRET", ""),
				User:         sociallogin.DiscordUser,
			})

			return nil
		},
	}
}

func formatMoney(price numeric.Decimal) string {
	rounded := price.Round(2)
	sign := ""
	if rounded.Sign() < 0 {
		sign = "-"
	}
	digits := rounded.Abs().String()
	intPart, fracPart := digits, ""
	if i := strings.IndexByte(digits, '.'); i >= 0 {
		intPart, fracPart = digits[:i], digits[i:]
	}
	return sign + "$" + groupDigits(intPart) + fracPart
}

// signedMoney always shows the sign, so a gain's meaning never depends on
// its color alone.
func signedMoney(price numeric.Decimal) string {
	if price.Round(2).Sign() > 0 {
		return "+" + formatMoney(price)
	}
	return formatMoney(price)
}

func groupDigits(digits string) string {
	var out strings.Builder
	leading := len(digits) % 3
	if leading == 0 {
		leading = 3
	}
	out.WriteString(digits[:leading])
	for i := leading; i < len(digits); i += 3 {
		out.WriteByte(',')
		out.WriteString(digits[i : i+3])
	}
	return out.String()
}
