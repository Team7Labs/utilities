package services

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Hashing Hashing
}

// Hashing holds the defaults for the hash generator form.
type Hashing struct {
	Driver       string
	BcryptRounds int
	ArgonMemory  int
	ArgonTime    int
	ArgonThreads int
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Hashing: Hashing{
			Driver:       strings.ToLower(env.String("HASH_DRIVER", "bcrypt")),
			BcryptRounds: env.Int("BCRYPT_ROUNDS", 12),
			ArgonMemory:  env.Int("ARGON_MEMORY", 65536),
			ArgonTime:    env.Int("ARGON_TIME", 4),
			ArgonThreads: env.Int("ARGON_THREADS", 1),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
