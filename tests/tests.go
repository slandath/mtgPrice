package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":               "testing",
			"APP_DEBUG":             "true",
			"BCRYPT_ROUNDS":         "4",
			"BROADCAST_CONNECTION":  "discard",
			"CACHE_STORE":           "memory",
			"DISCORD_CLIENT_ID":     "test-discord-id",
			"DISCORD_CLIENT_SECRET": "test-discord-secret",
			"FEATURE_STORE":         "memory",
			"GITHUB_CLIENT_ID":      "test-github-id",
			"GITHUB_CLIENT_SECRET":  "test-github-secret",
			"INERTIA_SSR":           "false",
			"MAIL_MAILER":           "log",
			"OTEL_SDK_DISABLED":     "true",
			"QUEUE_CONNECTION":      "sync",
			"SEARCH_ENGINE":         "database",
			"SESSION_DRIVER":        "memory",
			"SMS_SENDER":            "log",
			"WORKFLOW_STORE":        "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
