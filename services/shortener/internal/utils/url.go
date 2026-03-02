package utils

import (
	"errors"
	"net/url"
	"strings"
)

// ErrInvalidURL is returned when a URL fails scheme or host validation.
var ErrInvalidURL = errors.New("invalid url")

// ValidateAndNormalizeURL ensures the URL uses http or https, has a valid host,
// strips fragments, and returns the canonical form.
func ValidateAndNormalizeURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", ErrInvalidURL
	}

	parsed, err := url.ParseRequestURI(raw)
	if err != nil {
		return "", ErrInvalidURL
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", ErrInvalidURL
	}

	if parsed.Host == "" {
		return "", ErrInvalidURL
	}

	parsed.Fragment = ""
	return parsed.String(), nil
}
