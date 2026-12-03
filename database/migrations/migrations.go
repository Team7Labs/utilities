package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000001_create_short_links_table", Run: createShortLinksTable},
}
