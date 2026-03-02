package integration

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestRedisContainerReady(t *testing.T) {
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Skipf("skipping integration test; docker not available: %v", recovered)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	request := testcontainers.ContainerRequest{
		Image:        "redis:7-alpine",
		ExposedPorts: []string{"6379/tcp"},
		WaitingFor:   wait.ForLog("Ready to accept connections"),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: request,
		Started:          true,
	})
	if err != nil {
		if shouldSkipDocker(err) {
			t.Skipf("skipping integration test; docker not available: %v", err)
		}
		t.Fatalf("failed to start redis container: %v", err)
	}
	defer func() {
		_ = container.Terminate(context.Background())
	}()
}

func TestPostgresContainerReady(t *testing.T) {
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Skipf("skipping integration test; docker not available: %v", recovered)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	request := testcontainers.ContainerRequest{
		Image:        "postgres:15",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "shrinkme",
			"POSTGRES_PASSWORD": "shrinkme123",
			"POSTGRES_DB":       "shrinkme",
		},
		WaitingFor: wait.ForLog("database system is ready to accept connections"),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: request,
		Started:          true,
	})
	if err != nil {
		if shouldSkipDocker(err) {
			t.Skipf("skipping integration test; docker not available: %v", err)
		}
		t.Fatalf("failed to start postgres container: %v", err)
	}
	defer func() {
		_ = container.Terminate(context.Background())
	}()
}

// projectRoot returns the absolute path to the ShrinkMe project root,
// computed relative to this test file's location.
func projectRoot() string {
	_, filename, _, _ := runtime.Caller(0)
	// stack_test.go is in tests/integration/, so go up two levels.
	return filepath.Join(filepath.Dir(filename), "..", "..")
}

func TestFullStackIntegration(t *testing.T) {
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Skipf("skipping integration test; docker not available: %v", recovered)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	root := projectRoot()
	shortenerMigration := filepath.Join(root, "services", "shortener", "migrations", "001_init.sql")
	analyticsMigration := filepath.Join(root, "services", "analytics", "migrations", "001_init.sql")

	// ── Start Postgres with init scripts ──
	pgReq := testcontainers.ContainerRequest{
		Image:        "postgres:15",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "shrinkme",
			"POSTGRES_PASSWORD": "shrinkme123",
			"POSTGRES_DB":       "shrinkme",
		},
		Files: []testcontainers.ContainerFile{
			{
				HostFilePath:      shortenerMigration,
				ContainerFilePath: "/docker-entrypoint-initdb.d/01_shortener.sql",
				FileMode:          0644,
			},
			{
				HostFilePath:      analyticsMigration,
				ContainerFilePath: "/docker-entrypoint-initdb.d/02_analytics.sql",
				FileMode:          0644,
			},
		},
		WaitingFor: wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).
			WithStartupTimeout(60 * time.Second),
	}

	pgContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: pgReq,
		Started:          true,
	})
	if err != nil {
		if shouldSkipDocker(err) {
			t.Skipf("skipping integration test; docker not available: %v", err)
		}
		t.Fatalf("failed to start postgres container: %v", err)
	}
	defer func() { _ = pgContainer.Terminate(context.Background()) }()

	pgHost, err := pgContainer.Host(ctx)
	if err != nil {
		t.Fatalf("failed to get postgres host: %v", err)
	}
	pgPort, err := pgContainer.MappedPort(ctx, "5432")
	if err != nil {
		t.Fatalf("failed to get postgres port: %v", err)
	}

	// ── Start Redis ──
	redisReq := testcontainers.ContainerRequest{
		Image:        "redis:7-alpine",
		ExposedPorts: []string{"6379/tcp"},
		WaitingFor:   wait.ForLog("Ready to accept connections"),
	}

	redisContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: redisReq,
		Started:          true,
	})
	if err != nil {
		if shouldSkipDocker(err) {
			t.Skipf("skipping integration test; docker not available: %v", err)
		}
		t.Fatalf("failed to start redis container: %v", err)
	}
	defer func() { _ = redisContainer.Terminate(context.Background()) }()

	redisHost, err := redisContainer.Host(ctx)
	if err != nil {
		t.Fatalf("failed to get redis host: %v", err)
	}
	redisPort, err := redisContainer.MappedPort(ctx, "6379")
	if err != nil {
		t.Fatalf("failed to get redis port: %v", err)
	}

	// ── Verify Redis is accessible ──
	rdb := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", redisHost, redisPort.Port()),
	})
	defer rdb.Close()

	if err := rdb.Ping(ctx).Err(); err != nil {
		t.Fatalf("failed to ping redis: %v", err)
	}
	t.Log("Redis container is healthy and responding to PING")

	// ── Connect to Postgres ──
	dsn := fmt.Sprintf("postgres://shrinkme:shrinkme123@%s:%s/shrinkme?sslmode=disable",
		pgHost, pgPort.Port())

	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("failed to connect to postgres: %v", err)
	}
	defer conn.Close(ctx)

	t.Log("Postgres container is healthy and accepting connections")

	// ── Verify shortener.urls table exists ──
	var urlsTableExists bool
	err = conn.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM information_schema.tables
			WHERE table_schema = 'shortener' AND table_name = 'urls'
		)
	`).Scan(&urlsTableExists)
	if err != nil {
		t.Fatalf("failed to check shortener.urls table: %v", err)
	}
	if !urlsTableExists {
		t.Fatal("shortener.urls table does not exist")
	}
	t.Log("Verified: shortener.urls table exists")

	// ── Verify analytics.clicks table exists ──
	var clicksTableExists bool
	err = conn.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM information_schema.tables
			WHERE table_schema = 'analytics' AND table_name = 'clicks'
		)
	`).Scan(&clicksTableExists)
	if err != nil {
		t.Fatalf("failed to check analytics.clicks table: %v", err)
	}
	if !clicksTableExists {
		t.Fatal("analytics.clicks table does not exist")
	}
	t.Log("Verified: analytics.clicks table exists")

	// ── Insert a test URL into shortener.urls ──
	var urlID int
	err = conn.QueryRow(ctx, `
		INSERT INTO shortener.urls (short_code, long_url)
		VALUES ($1, $2)
		RETURNING id
	`, "abc123", "https://example.com/very-long-url").Scan(&urlID)
	if err != nil {
		t.Fatalf("failed to insert test URL: %v", err)
	}
	t.Logf("Inserted test URL with id=%d, short_code=abc123", urlID)

	// ── Insert a test click into analytics.clicks ──
	var clickID int
	err = conn.QueryRow(ctx, `
		INSERT INTO analytics.clicks (event_id, short_code, timestamp, ip, referrer, country_code)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`, "evt-test-001", "abc123", time.Now().UTC(), "127.0.0.1", "https://google.com", "US").Scan(&clickID)
	if err != nil {
		t.Fatalf("failed to insert test click: %v", err)
	}
	t.Logf("Inserted test click with id=%d, event_id=evt-test-001", clickID)

	// ── Query analytics.clicks to verify the click was recorded ──
	var (
		queriedShortCode string
		queriedIP        string
		queriedReferrer  string
		queriedCountry   string
	)
	err = conn.QueryRow(ctx, `
		SELECT short_code, ip, referrer, country_code
		FROM analytics.clicks
		WHERE event_id = $1
	`, "evt-test-001").Scan(&queriedShortCode, &queriedIP, &queriedReferrer, &queriedCountry)
	if err != nil {
		t.Fatalf("failed to query test click: %v", err)
	}

	if queriedShortCode != "abc123" {
		t.Errorf("expected short_code=abc123, got %s", queriedShortCode)
	}
	if queriedIP != "127.0.0.1" {
		t.Errorf("expected ip=127.0.0.1, got %s", queriedIP)
	}
	if queriedReferrer != "https://google.com" {
		t.Errorf("expected referrer=https://google.com, got %s", queriedReferrer)
	}
	if queriedCountry != "US" {
		t.Errorf("expected country_code=US, got %s", queriedCountry)
	}

	t.Log("Verified: click record matches inserted data")
	t.Log("Full stack integration test passed successfully")
}

func shouldSkipDocker(err error) bool {
	if err == nil {
		return false
	}

	lower := strings.ToLower(err.Error())
	return strings.Contains(lower, "cannot connect to the docker daemon") ||
		strings.Contains(lower, "rootless docker not found")
}
