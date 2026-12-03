package actions

import "testing"

// UseShortCodes makes ShortenURL try the given codes in order for the rest of the test.
func UseShortCodes(t testing.TB, codes ...string) {
	previous := newShortCode
	t.Cleanup(func() { newShortCode = previous })

	newShortCode = func() string {
		code := codes[0]
		codes = codes[1:]

		return code
	}
}
