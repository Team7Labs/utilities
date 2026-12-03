package actions

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"

	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/urls"

	"app/models"
)

const ShortCodeLength = 7

var shortCodePattern = regexp.MustCompile(fmt.Sprintf("^[A-Za-z0-9]{%d}$", ShortCodeLength))

var ErrNoShortCode = errors.New("unable to generate a unique short code")

// newShortCode is a variable so tests can choose the codes.
var newShortCode = func() string { return str.Random(ShortCodeLength) }

// ShortenURL stores a link and returns its code. This is the only time the code is known.
func ShortenURL(ctx context.Context, url string) (string, error) {
	encrypted, err := crypt.EncryptString(ctx, url)
	if err != nil {
		return "", err
	}

	for range 5 {
		code := newShortCode()
		if IsPagePath(ctx, code) {
			continue
		}

		link := models.ShortLink{ID: shortCodeIndex(ctx, code), EncryptedURL: encrypted}
		err := model.Create(ctx, &link)
		if db.IsUniqueViolation(err) {
			continue
		}
		if err != nil {
			return "", err
		}

		return code, nil
	}

	return "", ErrNoShortCode
}

// ConsumeShortLink finds a link and deletes it, so it works exactly once. It reports false when the link
// is unknown, expired, already used, or its stored URL fails to decrypt.
func ConsumeShortLink(ctx context.Context, code string) (string, bool, error) {
	link, err := model.Query[models.ShortLink]().
		WhereEq("code_index", shortCodeIndex(ctx, code)).
		WhereGt("created_at", date.Now(ctx).Add(-models.ShortLinkLifetime)).
		First(ctx)
	if db.IsNotFound(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}

	url, err := crypt.DecryptString(ctx, link.EncryptedURL)
	if err != nil {
		return "", false, nil
	}

	// The conditional delete is atomic: if two visits race, only one sees a deleted row...
	deleted, err := model.Query[models.ShortLink]().WhereEq("code_index", link.ID).Delete(ctx)
	if err != nil || deleted != 1 {
		return "", false, err
	}

	return url, true, nil
}

// PruneExpiredShortLinks deletes links that were never visited within their lifetime.
func PruneExpiredShortLinks(ctx context.Context) (int64, error) {
	return model.Query[models.ShortLink]().
		WhereLe("created_at", date.Now(ctx).Add(-models.ShortLinkLifetime)).
		Delete(ctx)
}

// IsShortCode reports whether a path segment has the shape of a short code.
func IsShortCode(value string) bool {
	return shortCodePattern.MatchString(value)
}

// IsPagePath reports whether a code would shadow a page. Page routes are named after their path, as
// with /privacy, so a code that names a route is skipped...
func IsPagePath(ctx context.Context, code string) bool {
	return urls.Has(ctx, code)
}

// shortCodeIndex is an HMAC-SHA256 of the code, keyed with APP_KEY as written in .env.
func shortCodeIndex(ctx context.Context, code string) string {
	mac := hmac.New(sha256.New, []byte(config.From(ctx).App.Key))
	mac.Write([]byte(code))

	return hex.EncodeToString(mac.Sum(nil))
}
