// Package hashes creates bcrypt and Argon2id hashes. Inputs are never stored or logged, and cost
// parameters are capped so a single request stays under ~1.5s.
package hashes

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/services"
	"app/support/hashing"
)

type NewHash struct {
	Algorithm string `json:"algorithm"`
	Value     string `json:"value"`
	Cost      int    `json:"cost"`
	Memory    int    `json:"memory"`
	Time      int    `json:"time"`
	Threads   int    `json:"threads"`
}

func (f *NewHash) Rules() validation.Rules {
	bcrypt, argon := f.Algorithm == hashing.Bcrypt, f.Algorithm == hashing.Argon2id

	return validation.For(f,
		rule.Field(&f.Algorithm, rule.Required, rule.In(hashing.Bcrypt, hashing.Argon2id)),
		rule.Field(&f.Value, rule.Required, rule.Max(4096)),
		rule.Field(&f.Cost, rule.When(bcrypt, rule.Required, rule.Between(4, 14))),
		rule.Field(&f.Memory, rule.When(argon, rule.Required, rule.Between(1024, 262144))),
		rule.Field(&f.Time, rule.When(argon, rule.Required, rule.Between(1, 10))),
		rule.Field(&f.Threads, rule.When(argon, rule.Required, rule.Between(1, 4))),
	)
}

// Index shows the hash generator, starting from the app's own hashing settings.
func Index(r *web.Request) *web.Response {
	settings := services.From(r).Hashing

	algorithm := hashing.Argon2id
	if settings.Driver == hashing.Bcrypt {
		algorithm = hashing.Bcrypt
	}

	return inertia.Render("hash-generator/index", inertia.Props{
		"defaults": map[string]any{
			"algorithm": algorithm,
			"cost":      settings.BcryptRounds,
			"memory":    settings.ArgonMemory,
			"time":      settings.ArgonTime,
			"threads":   settings.ArgonThreads,
		},
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewHash]()
	if err != nil {
		return web.Fail(err)
	}

	// bcrypt silently ignores everything after 72 bytes, so refuse instead of producing a misleading hash...
	if form.Algorithm == hashing.Bcrypt && len(form.Value) > 72 {
		return web.Invalid("value", "bcrypt only uses the first 72 bytes of input. Shorten the text or use Argon2id.")
	}

	started := time.Now()

	var hash string
	if form.Algorithm == hashing.Bcrypt {
		hash, err = hashing.MakeBcrypt(form.Value, form.Cost)
	} else {
		hash, err = hashing.MakeArgon2id(form.Value, form.Memory, form.Time, form.Threads)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"hash":         hash,
		"algorithm":    form.Algorithm,
		"milliseconds": time.Since(started).Milliseconds(),
	})
}
