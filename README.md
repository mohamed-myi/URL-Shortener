# ShrinkMe

Go microservices URL shortener and analytics platform.

## Project Layers
- L0 Platform: Docker Compose + Traefik + env wiring
- L1 Data: PostgreSQL schemas and indexes
- L2 Shortener Service: URL shorten + redirect + click publish
- L3 Analytics Service: event consume + aggregations + analytics APIs
- L4 Frontend: React dashboard
- L5 Reliability: logging + retries + graceful shutdown
- L6 Quality: tests and load scripts

## Local Development
1. Copy `.env.example` to `.env`.
2. Start stack with `docker compose up --build`.
3. Access:
   - Unified app/API entrypoint: `http://localhost`
   - Shortener API: `http://localhost:8080`
   - Analytics API: `http://localhost:8081`
   - Frontend: `http://localhost:5173`
   - Traefik dashboard: `http://localhost:8085`

CORS is enabled on both services, so the frontend dev server (`npm run dev` on `:5173`) can reach the APIs directly without Traefik.

## Service Entrypoints
- Shortener: `services/shortener/cmd/shortener/main.go`
- Analytics: `services/analytics/cmd/analytics/main.go`

## GeoIP Enrichment (Optional)
The analytics service can enrich click events with geographic data using a MaxMind GeoLite2 database.
Without it, all geo fields resolve to "UNK". This is expected default behavior and does not affect core functionality.

To enable:
1. Download `GeoLite2-City.mmdb` from [MaxMind](https://dev.maxmind.com/geoip/geolite2-free-geolocation-data).
2. Place it at a path accessible to the analytics container (e.g., `./data/GeoLite2-City.mmdb`).
3. Add a volume mount in `docker-compose.yml` under the analytics service:
   ```yaml
   volumes:
     - ./data/GeoLite2-City.mmdb:/data/GeoLite2-City.mmdb:ro
   ```
4. Set `GEOIP_DB_PATH=/data/GeoLite2-City.mmdb` in `.env` (already set by default).

## Testing
```bash
make test            # Unit tests (Go + frontend)
make integration     # Integration tests (requires Docker)
make load            # Load test with k6 (5000 VUs, 30s)
```
