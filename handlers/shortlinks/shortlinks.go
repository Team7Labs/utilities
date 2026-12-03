package shortlinks

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
)

type NewShortLink struct {
	URL string `json:"url"`
}

func (f *NewShortLink) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.URL, rule.Required, rule.Max(2048), rule.URLSchemes("http", "https")),
	)
}

func Index(r *web.Request) *web.Response {
	return inertia.Render("url-shortener/index", nil)
}

// Store creates a short link. The short URL is shown once, since the code isn't stored.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewShortLink]()
	if err != nil {
		return web.Fail(err)
	}

	code, err := actions.ShortenURL(r, form.URL)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "shortUrl", urls.To(r, "/"+code))

	return web.RedirectRoute("short-links.index")
}

// Show redirects a short code to its destination, deleting the link so it can't be used again. It is
// the fallback route, so any other path is a 404.
func Show(r *web.Request) *web.Response {
	code := r.PathValue("fallback")
	if !actions.IsShortCode(code) {
		return web.Abort(http.StatusNotFound)
	}

	url, ok, err := actions.ConsumeShortLink(r, code)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	return web.Redirect(url).WithHeader("Referrer-Policy", "no-referrer")
}
