package actions_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestOnlyAHashOfTheCodeAndTheEncryptedURLAreStored(t *testing.T) {
	client := tests.New(t)
	actions.UseShortCodes(t, "Abc1234")

	client.Post("/url-shortener", url.Values{"url": {"https://example.com/secret"}}).
		AssertRedirect("/url-shortener").
		AssertFlash("shortUrl", "http://example.com/Abc1234")

	links, err := model.Query[models.ShortLink]().Get(client.Context())
	if err != nil || len(links) != 1 {
		t.Fatalf("expected one link, got %d (%v)", len(links), err)
	}

	mac := hmac.New(sha256.New, []byte(config.From(client.Context()).App.Key))
	mac.Write([]byte("Abc1234"))
	if want := hex.EncodeToString(mac.Sum(nil)); links[0].ID != want {
		t.Errorf("code_index = %q, want the HMAC %q", links[0].ID, want)
	}

	plain, err := crypt.DecryptString(client.Context(), links[0].EncryptedURL)
	if err != nil || plain != "https://example.com/secret" {
		t.Errorf("stored URL decrypts to %q (%v)", plain, err)
	}
}

func TestShortCodesNeverShadowAPage(t *testing.T) {
	client := tests.New(t)
	actions.UseShortCodes(t, "privacy", "Abc1234")

	client.Post("/url-shortener", url.Values{"url": {"https://example.com"}}).
		AssertFlash("shortUrl", "http://example.com/Abc1234")

	client.Get("/privacy").AssertOK().AssertInertia("privacy")
	client.Get("/Abc1234").AssertRedirect("https://example.com")
}
