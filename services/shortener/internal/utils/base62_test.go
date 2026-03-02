package utils

import (
	"strings"
	"testing"
)

func TestGenerateBase62(t *testing.T) {
	value, err := GenerateBase62(8)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(value) != 8 {
		t.Fatalf("expected length 8, got %d", len(value))
	}

	for _, r := range value {
		if !strings.ContainsRune(base62Alphabet, r) {
			t.Fatalf("unexpected character in token: %q", r)
		}
	}
}
