package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// The PHP app created these with incompatible columns. Their rows are rate-limit counters and
// links that expire within a day, so nothing worth keeping is lost.
func dropLegacyPHPTables(ctx context.Context) error {
	for _, table := range []string{"short_links", "cache"} {
		if err := schema.DropIfExists(ctx, table); err != nil {
			return err
		}
	}
	return nil
}
