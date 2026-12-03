package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/support/hashing"
	"app/tests"
)

type hashResult struct {
	Hash         string `json:"hash"`
	Algorithm    string `json:"algorithm"`
	Milliseconds int    `json:"milliseconds"`
}

func TestTheFormStartsFromTheAppHashingSettings(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"HASH_DRIVER":   "argon2id",
		"ARGON_MEMORY":  "32768",
		"ARGON_TIME":    "3",
		"ARGON_THREADS": "2",
	}))

	client.Get("/hash-generator").
		AssertInertia("hash-generator/index").
		AssertProp("defaults.algorithm", "argon2id").
		AssertProp("defaults.memory", 32768).
		AssertProp("defaults.time", 3).
		AssertProp("defaults.threads", 2)
}

func TestItCreatesAnArgon2idHash(t *testing.T) {
	client := tests.New(t)

	res := client.PostJSON("/hash-generator/hash", map[string]any{
		"algorithm": "argon2id",
		"value":     "secret",
		"memory":    16384,
		"time":      2,
		"threads":   1,
	}).AssertOK()

	result := res.JSON[hashResult]()
	if !strings.HasPrefix(result.Hash, "$argon2id$v=19$m=16384,t=2,p=1$") {
		t.Fatalf("unexpected hash %q", result.Hash)
	}
	if !hashing.Check("secret", result.Hash) {
		t.Fatal("the hash doesn't verify")
	}
}

func TestItCreatesABcryptHashWithTheRequestedCost(t *testing.T) {
	client := tests.New(t)

	result := client.PostJSON("/hash-generator/hash", map[string]any{"algorithm": "bcrypt", "value": "secret", "cost": 5}).
		AssertOK().
		JSON[hashResult]()

	if !strings.HasPrefix(result.Hash, "$2a$05$") {
		t.Fatalf("unexpected hash %q", result.Hash)
	}
	if !hashing.Check("secret", result.Hash) {
		t.Fatal("the hash doesn't verify")
	}
}

func TestItRejectsCostsOutsideTheAllowedRange(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/hash-generator/hash", map[string]any{"algorithm": "bcrypt", "value": "x", "cost": 20}).
		AssertInvalid("cost")
	client.PostJSON("/hash-generator/hash", map[string]any{"algorithm": "argon2id", "value": "x", "memory": 10_000_000, "time": 1, "threads": 1}).
		AssertInvalid("memory")
	client.PostJSON("/hash-generator/hash", map[string]any{"algorithm": "md5", "value": "x"}).
		AssertInvalid("algorithm")
}

func TestBcryptRejectsInputLongerThan72Bytes(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/hash-generator/hash", map[string]any{"algorithm": "bcrypt", "value": strings.Repeat("a", 73), "cost": 4}).
		AssertInvalid("value")
}

func TestItVerifiesBcryptAndArgon2Hashes(t *testing.T) {
	client := tests.New(t)

	bcrypt, _ := hashing.MakeBcrypt("secret", 4)
	argon, _ := hashing.MakeArgon2id("secret", 8192, 1, 1)

	for _, hash := range []string{bcrypt, argon} {
		client.PostJSON("/hash-generator/verify", map[string]any{"value": "secret", "hash": hash}).
			AssertOK().
			AssertJSON(map[string]any{"match": true})
		client.PostJSON("/hash-generator/verify", map[string]any{"value": "wrong", "hash": hash}).
			AssertOK().
			AssertJSON(map[string]any{"match": false})
	}

	client.PostJSON("/hash-generator/verify", map[string]any{"value": "secret", "hash": argon}).
		AssertJSON(map[string]any{
			"algorithm": "argon2id",
			"options":   map[string]any{"memory_cost": 8192, "time_cost": 1, "threads": 1},
		})
}

func TestItRejectsUnknownOrTooExpensiveHashes(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/hash-generator/verify", map[string]any{"value": "x", "hash": "9dd4e461268c8034f5c8564e155c67a6"}).
		AssertInvalid("hash")
	client.PostJSON("/hash-generator/verify", map[string]any{"value": "x", "hash": "$2a$15$" + strings.Repeat("a", 53)}).
		AssertInvalid("hash")
}
