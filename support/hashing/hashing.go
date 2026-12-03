// Package hashing creates and verifies bcrypt and Argon2 hashes. Argon2 hashes use the standard
// $argon2id$v=19$m=…,t=…,p=…$salt$hash encoding, so other libraries can verify them.
package hashing

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
)

const (
	Bcrypt   = "bcrypt"
	Argon2id = "argon2id"
	Argon2i  = "argon2i"
)

var ErrUnknownHash = errors.New("hashing: not a bcrypt or Argon2 hash")

// Info describes a hash's algorithm and cost settings.
type Info struct {
	Algorithm string
	Options   map[string]int
}

// MakeBcrypt hashes value with bcrypt.
func MakeBcrypt(value string, cost int) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(value), cost)

	return string(hash), err
}

// MakeArgon2id hashes value with Argon2id, taking memory in KiB.
func MakeArgon2id(value string, memory, time, threads int) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	key := argon2.IDKey([]byte(value), salt, uint32(time), uint32(memory), uint8(threads), 32)

	return encodeArgon2(Argon2id, memory, time, threads, salt, key), nil
}

// Identify reads a hash's algorithm and cost settings.
func Identify(hash string) (Info, error) {
	if cost, err := bcrypt.Cost([]byte(hash)); err == nil {
		return Info{Algorithm: Bcrypt, Options: map[string]int{"cost": cost}}, nil
	}

	parsed, err := parseArgon2(hash)
	if err != nil {
		return Info{}, err
	}

	return Info{
		Algorithm: parsed.algorithm,
		Options: map[string]int{
			"memory_cost": parsed.memory,
			"time_cost":   parsed.time,
			"threads":     parsed.threads,
		},
	}, nil
}

// Check reports whether value produces hash. It returns false for a hash it can't read.
func Check(value, hash string) bool {
	if _, err := bcrypt.Cost([]byte(hash)); err == nil {
		return bcrypt.CompareHashAndPassword([]byte(hash), []byte(value)) == nil
	}

	parsed, err := parseArgon2(hash)
	if err != nil {
		return false
	}

	derive := argon2.IDKey
	if parsed.algorithm == Argon2i {
		derive = argon2.Key
	}
	key := derive([]byte(value), parsed.salt, uint32(parsed.time), uint32(parsed.memory), uint8(parsed.threads), uint32(len(parsed.key)))

	return subtle.ConstantTimeCompare(key, parsed.key) == 1
}

type argon2Hash struct {
	algorithm             string
	memory, time, threads int
	salt, key             []byte
}

func encodeArgon2(algorithm string, memory, time, threads int, salt, key []byte) string {
	return fmt.Sprintf("$%s$v=%d$m=%d,t=%d,p=%d$%s$%s",
		algorithm, argon2.Version, memory, time, threads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	)
}

// parseArgon2 reads $argon2id$v=19$m=65536,t=4,p=1$<salt>$<hash>.
func parseArgon2(hash string) (argon2Hash, error) {
	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[0] != "" || (parts[1] != Argon2id && parts[1] != Argon2i) {
		return argon2Hash{}, ErrUnknownHash
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return argon2Hash{}, ErrUnknownHash
	}

	parsed := argon2Hash{algorithm: parts[1]}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &parsed.memory, &parsed.time, &parsed.threads); err != nil {
		return argon2Hash{}, ErrUnknownHash
	}
	if parsed.memory < 1 || parsed.time < 1 || parsed.threads < 1 || parsed.threads > 255 {
		return argon2Hash{}, ErrUnknownHash
	}

	var err error
	if parsed.salt, err = base64.RawStdEncoding.DecodeString(parts[4]); err != nil {
		return argon2Hash{}, ErrUnknownHash
	}
	if parsed.key, err = base64.RawStdEncoding.DecodeString(parts[5]); err != nil || len(parsed.key) == 0 {
		return argon2Hash{}, ErrUnknownHash
	}

	return parsed, nil
}
