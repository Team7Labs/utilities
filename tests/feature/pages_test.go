package feature_test

import (
	"testing"

	"app/tests"
)

func TestEveryToolPageIsPublic(t *testing.T) {
	client := tests.New(t)

	pages := map[string]string{
		"/":                    "home",
		"/privacy":             "privacy",
		"/url-shortener":       "url-shortener/index",
		"/url-encoder":         "url-encoder/index",
		"/curl-converter":      "curl-converter/index",
		"/json-formatter":      "json-formatter/index",
		"/jwt-decoder":         "jwt-decoder/index",
		"/base64":              "base64/index",
		"/id-generator":        "id-generator/index",
		"/hash-generator":      "hash-generator/index",
		"/color-converter":     "color-converter/index",
		"/number-base":         "number-base/index",
		"/qr-code":             "qr-code/index",
		"/timestamp-converter": "timestamp-converter/index",
		"/json-converter":      "json-converter/index",
		"/case-converter":      "case-converter/index",
		"/regex-tester":        "regex-tester/index",
	}

	for path, component := range pages {
		client.Get(path).AssertOK().AssertInertia(component).AssertProp("name", "Utilities")
	}
}

func TestUnknownPagesAreNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/no-such-page").AssertNotFound()
}

func TestPublicFilesAreServedAtTheTopLevel(t *testing.T) {
	client := tests.New(t)

	client.Get("/robots.txt").AssertOK()
}
