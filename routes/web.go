package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/hashchecks"
	"app/handlers/hashes"
	"app/handlers/shortlinks"
)

// browserTools run entirely in the browser.
var browserTools = []string{
	"url-encoder",
	"curl-converter",
	"json-formatter",
	"jwt-decoder",
	"base64",
	"id-generator",
	"color-converter",
	"number-base",
	"qr-code",
	"timestamp-converter",
	"json-converter",
	"case-converter",
	"regex-tester",
}

// Web registers the routes. Page routes are named after their path, which actions.IsPagePath relies on
// to keep short codes from shadowing a page.
func Web(route *routing.Router, cfg *config.Config) {
	route.Inertia("/", "home").Name("home")
	route.Inertia("/privacy", "privacy").Name("privacy")

	for _, tool := range browserTools {
		route.Inertia("/"+tool, tool+"/index").Name(tool)
	}

	route.Get("/hash-generator", hashes.Index).Name("hash-generator")
	route.Middleware(middleware.ThrottlePerMinute(20).WithBucket("hash-generator")).Group(func(route *routing.Router) {
		route.Post("/hash-generator/hash", hashes.Store).Name("hash-generator.hash")
		route.Post("/hash-generator/verify", hashchecks.Store).Name("hash-generator.verify")
	})

	route.Get("/url-shortener", shortlinks.Index).Name("short-links.index")
	route.Post("/url-shortener", shortlinks.Store).
		Middleware(middleware.ThrottlePerMinute(30).WithBucket("short-links")).
		Name("short-links.store")

	// Short links live at the top level. The fallback runs after every route and public file, so a short
	// code never shadows a page or a file such as /favicon.ico...
	route.Fallback(shortlinks.Show).
		Middleware(middleware.ThrottlePerMinute(120).WithBucket("short-link-visits"))
}
