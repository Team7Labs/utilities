package tests

import (
	"cmp"
	"os"
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"APP_TIMEZONE":         "",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			// .env's DB_* variables point at production, so tests always use a local database...
			"DATABASE_URL":      cmp.Or(os.Getenv("TEST_DATABASE_URL"), "postgres://127.0.0.1/utilities"),
			"FEATURE_STORE":     "memory",
			"INERTIA_SSR":       "false",
			"MAIL_MAILER":       "log",
			"OTEL_SDK_DISABLED": "true",
			"QUEUE_CONNECTION":  "sync",
			"SEARCH_ENGINE":     "database",
			"SESSION_DRIVER":    "memory",
			"SMS_SENDER":        "log",
			"WORKFLOW_STORE":    "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
