package bootstrap

import (
	"net"
	"net/url"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/public"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/assets"
)

// publicFiles are the public directory and Vite build, embedded so the app deploys as one binary.
var publicFiles = must(assets.Load(public.Files))

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Configure: configure,
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Proxies = []string{"*"}

			m.Global.Prepend(publicFiles)

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
				Version:   publicFiles.Version,
			})
		},
		Views:     resources.Views,
		ViewFuncs: publicFiles.ViewFuncs,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,

		Commands: commands.All,
		Schedule: commands.Schedule,

		Services: laravel.BuildServices(services.New),
	}
}

// configure builds DATABASE_URL from the DB_* variables in .env when it's unset. DB_CONNECTION=pgsql names
// the driver, not one of cfg.Database.Connections, so it's ignored...
func configure(cfg *config.Config, env *config.Env) {
	if cfg.Database.URL == "" {
		cfg.Database.URL = DatabaseURL(env)
	}

	if cfg.Database.Default == "pgsql" {
		cfg.Database.Default = ""
	}
}

// DatabaseURL returns DATABASE_URL, or a postgres:// URL built from DB_HOST, DB_PORT, DB_DATABASE,
// DB_USERNAME, and DB_PASSWORD.
func DatabaseURL(env *config.Env) string {
	if dsn := env.String("DATABASE_URL", ""); dsn != "" {
		return dsn
	}

	database := env.String("DB_DATABASE", "")
	if database == "" {
		return ""
	}

	dsn := url.URL{
		Scheme: "postgres",
		Host:   net.JoinHostPort(env.String("DB_HOST", "127.0.0.1"), env.String("DB_PORT", "5432")),
		Path:   "/" + database,
	}

	if username := env.String("DB_USERNAME", ""); username != "" {
		if password := env.String("DB_PASSWORD", ""); password != "" {
			dsn.User = url.UserPassword(username, password)
		} else {
			dsn.User = url.User(username)
		}
	}

	if mode := env.String("DB_SSLMODE", ""); mode != "" {
		dsn.RawQuery = url.Values{"sslmode": {strings.ToLower(mode)}}.Encode()
	}

	return dsn.String()
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name": config.From(r).App.Name,
	}, nil
}

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}

	return value
}
