package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/commands"
	"app/tests"
)

func shorten(t *testing.T, client *laraveltest.Client, link string) string {
	t.Helper()

	code, err := actions.ShortenURL(client.Context(), link)
	if err != nil {
		t.Fatal(err)
	}

	return code
}

func TestALinkWorksOnceThenIsDeleted(t *testing.T) {
	client := tests.New(t)
	code := shorten(t, client, "https://example.org/docs")

	client.WithoutRedirects().Get("/"+code).
		AssertRedirect("https://example.org/docs").
		AssertHeader("Referrer-Policy", "no-referrer")

	client.AssertDatabaseCount("short_links", 0)
	client.Get("/" + code).AssertNotFound()
}

func TestCreatingAShortLink(t *testing.T) {
	client := tests.New(t)

	client.Post("/url-shortener", url.Values{"url": {"https://example.com"}}).AssertRedirect("/url-shortener")

	client.AssertDatabaseCount("short_links", 1)
}

func TestInvalidURLsAreRejected(t *testing.T) {
	client := tests.New(t)

	for _, link := range []string{"", "not a url", "javascript:alert(1)", "ftp://example.com"} {
		client.Post("/url-shortener", url.Values{"url": {link}}).AssertInvalid("url")
	}

	client.AssertDatabaseCount("short_links", 0)
}

func TestExpiredLinksStopWorkingAndArePruned(t *testing.T) {
	client := tests.New(t)
	old := shorten(t, client, "https://old.example.org")

	client.Travel(25 * time.Hour)
	fresh := shorten(t, client, "https://new.example.org")

	client.Get("/" + old).AssertNotFound()
	client.AssertDatabaseCount("short_links", 2)

	if err := commands.PruneShortLinks(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("short_links", 1)
	client.WithoutRedirects().Get("/" + fresh).AssertRedirect("https://new.example.org")
}

func TestTamperedURLsAreNotFollowed(t *testing.T) {
	client := tests.New(t)
	code := shorten(t, client, "https://example.org")

	if _, err := db.Exec(client.Context(), "update short_links set original_url = 'tampered'"); err != nil {
		t.Fatal(err)
	}

	client.Get("/" + code).AssertNotFound()
}

func TestUnknownCodesAreNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/abcdefg").AssertNotFound()
}
