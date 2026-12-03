package models

import "time"

// ShortLink is a one-time link: deleted on its first visit, or after ShortLinkLifetime if never visited.
// ID is a keyed HMAC of the code, and EncryptedURL holds the destination in Laravel's encrypted format.
type ShortLink struct {
	ID           string    `json:"-" db:"code_index"`
	EncryptedURL string    `json:"-" db:"original_url"`
	CreatedAt    time.Time `json:"-"`
}

const ShortLinkLifetime = 24 * time.Hour
