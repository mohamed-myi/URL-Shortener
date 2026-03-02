package geo

import (
	"context"
	"testing"

	"github.com/rs/zerolog"
)

func TestResolveFallbackWhenNoDB(t *testing.T) {
	resolver := NewResolver("", zerolog.Nop())
	defer resolver.Close()

	geoData, err := resolver.Resolve(context.Background(), "8.8.8.8")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if geoData.CountryCode != "UNK" {
		t.Fatalf("expected UNK, got %s", geoData.CountryCode)
	}
}

func TestResolvePrivateIP(t *testing.T) {
	resolver := NewResolver("", zerolog.Nop())
	defer resolver.Close()

	geoData, err := resolver.Resolve(context.Background(), "127.0.0.1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if geoData.CountryCode != "UNK" {
		t.Fatalf("expected UNK for private IP, got %s", geoData.CountryCode)
	}
}
