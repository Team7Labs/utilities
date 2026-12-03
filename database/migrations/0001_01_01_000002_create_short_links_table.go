package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createShortLinksTable(ctx context.Context) error {
	return schema.Create(ctx, "short_links", func(table *schema.Blueprint) {
		// HMAC-SHA256 of the short code, keyed with APP_KEY. The code itself is never stored.
		table.Char("code_index").Length(64).Primary()
		table.Text("original_url")
		table.Timestamp("created_at").Index()
	})
}
