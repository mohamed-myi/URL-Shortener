package utils

import "testing"

func TestValidateAndNormalizeURL(t *testing.T) {
	valid := []string{
		"https://example.com",
		"http://example.com/path?x=1",
	}

	for _, input := range valid {
		if _, err := ValidateAndNormalizeURL(input); err != nil {
			t.Fatalf("expected URL %s to be valid, got %v", input, err)
		}
	}
}

func TestValidateAndNormalizeURLInvalid(t *testing.T) {
	invalid := []string{
		"",
		"example.com",
		"ftp://example.com",
		"not-a-url",
	}

	for _, input := range invalid {
		if _, err := ValidateAndNormalizeURL(input); err == nil {
			t.Fatalf("expected URL %s to fail validation", input)
		}
	}
}
