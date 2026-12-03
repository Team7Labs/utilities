// Package hashchecks verifies text against a bcrypt or Argon2 hash.
package hashchecks

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/support/hashing"
)

type HashCheck struct {
	Value string `json:"value"`
	Hash  string `json:"hash"`
}

func (f *HashCheck) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Value, rule.Required, rule.Max(4096)),
		rule.Field(&f.Hash, rule.Required, rule.Max(512)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[HashCheck]()
	if err != nil {
		return web.Fail(err)
	}

	info, err := hashing.Identify(form.Hash)
	if err != nil {
		return web.Invalid("hash", "This is not a bcrypt or Argon2 hash.")
	}

	if isTooExpensive(info.Options) {
		return web.Invalid("hash", "This hash uses cost settings above what this tool allows.")
	}

	return web.JSON(map[string]any{
		"match":     hashing.Check(form.Value, form.Hash),
		"algorithm": info.Algorithm,
		"options":   info.Options,
	})
}

func isTooExpensive(options map[string]int) bool {
	return options["cost"] > 14 || options["memory_cost"] > 262144 || options["time_cost"] > 10 || options["threads"] > 4
}
