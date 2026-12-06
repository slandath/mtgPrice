package services

import (
	"context"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	adminEmails []string
}

func New(env *config.Env, app *laravel.App) Services {
	var adminEmails []string
	for _, email := range env.List("ADMIN_EMAILS") {
		if normalized := strings.ToLower(strings.TrimSpace(email)); normalized != "" {
			adminEmails = append(adminEmails, normalized)
		}
	}
	return Services{adminEmails: adminEmails}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

func (s *Services) IsAdminEmail(email string) bool {
	return slices.Contains(s.adminEmails, strings.ToLower(strings.TrimSpace(email)))
}
