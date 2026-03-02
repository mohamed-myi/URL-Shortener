package geo

import (
	"context"
	"net"
	"strings"

	"shrinkme/analytics/internal/models"

	"github.com/oschwald/geoip2-golang"
	"github.com/rs/zerolog"
)

// Resolver maps IP addresses to geographic data.
type Resolver interface {
	Resolve(ctx context.Context, ipAddress string) (models.GeoData, error)
	Close() error
}

// GeoIPResolver implements Resolver using a MaxMind GeoLite2 database.
// When the database is unavailable, all lookups return country code "UNK".
type GeoIPResolver struct {
	reader *geoip2.Reader
	logger zerolog.Logger
}

// NewResolver opens the GeoLite2 database at dbPath. If dbPath is empty
// or the file cannot be read, the resolver falls back to returning "UNK"
// for all queries.
func NewResolver(dbPath string, logger zerolog.Logger) *GeoIPResolver {
	if strings.TrimSpace(dbPath) == "" {
		logger.Warn().Msg("geoip db path is empty; geolocation will default to UNK")
		return &GeoIPResolver{logger: logger}
	}

	reader, err := geoip2.Open(dbPath)
	if err != nil {
		logger.Warn().Err(err).Str("path", dbPath).Msg("unable to open geoip database; falling back to UNK")
		return &GeoIPResolver{logger: logger}
	}

	return &GeoIPResolver{reader: reader, logger: logger}
}

// Resolve looks up geographic data for the given IP. Private, loopback, and
// unparseable addresses return "UNK" without error.
func (r *GeoIPResolver) Resolve(_ context.Context, ipAddress string) (models.GeoData, error) {
	ip := net.ParseIP(strings.TrimSpace(ipAddress))
	if ip == nil || isPrivateOrLoopback(ip) {
		return models.GeoData{CountryCode: "UNK"}, nil
	}

	if r.reader == nil {
		return models.GeoData{CountryCode: "UNK"}, nil
	}

	record, err := r.reader.City(ip)
	if err != nil {
		return models.GeoData{CountryCode: "UNK"}, nil
	}

	result := models.GeoData{CountryCode: "UNK"}
	if record.Country.IsoCode != "" {
		result.CountryCode = record.Country.IsoCode
	}
	if len(record.Subdivisions) > 0 {
		result.Region = record.Subdivisions[0].Names["en"]
	}
	if record.City.Names != nil {
		result.City = record.City.Names["en"]
	}

	return result, nil
}

// Close releases the underlying GeoLite2 database file handle.
func (r *GeoIPResolver) Close() error {
	if r.reader != nil {
		return r.reader.Close()
	}
	return nil
}

func isPrivateOrLoopback(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast()
}
