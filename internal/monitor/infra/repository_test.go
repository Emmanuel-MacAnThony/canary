package infra_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/handrolled/canary/internal/monitor/infra"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://canary:canary@localhost:5432/canary?sslmode=disable"
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Skipf("skipping integration test: %v", err)
	}
	if err := pool.Ping(context.Background()); err != nil {
		t.Skipf("skipping integration test: db not reachable: %v", err)
	}
	return pool
}

func insertURL(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var id string
	err := pool.QueryRow(context.Background(), `
		INSERT INTO urls (address, interval, threshold_value, response_time_threshold_ms, ping_timeout_ms)
		VALUES ($1, 30, 3, 1000, 10000)
		RETURNING id
	`, "https://test-"+t.Name()+"-"+time.Now().Format("150405.000000000")).Scan(&id)
	if err != nil {
		t.Fatalf("inserting test url: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(context.Background(), "DELETE FROM urls WHERE id = $1", id)
	})
	return id
}

func insertSchedule(t *testing.T, pool *pgxpool.Pool, urlID string, nextPingAt time.Time, inFlight bool, inFlightSince *time.Time) {
	t.Helper()
	var inFlightSincePg pgtype.Timestamptz
	if inFlightSince != nil {
		inFlightSincePg = pgtype.Timestamptz{Time: *inFlightSince, Valid: true}
	}
	_, err := pool.Exec(context.Background(), `
		INSERT INTO url_schedule (url_id, next_ping_at, in_flight, in_flight_since, interval, response_time_threshold_ms, ping_timeout_ms)
		VALUES ($1, $2, $3, $4, 30, 1000, 10000)
	`, urlID, nextPingAt, inFlight, inFlightSincePg)
	if err != nil {
		t.Fatalf("inserting test schedule: %v", err)
	}
}

func TestFetchAndMarkInFlight(t *testing.T) {
	pool := testPool(t)
	defer pool.Close()

	t.Run("returns due URL and marks it in-flight", func(t *testing.T) {
		urlID := insertURL(t, pool)
		insertSchedule(t, pool, urlID, time.Now().Add(-time.Minute), false, nil)

		repo := infra.NewPostgresScheduleRepository(context.Background(), pool)
		schedules, err := repo.FetchAndMarkInFlight(2 * time.Minute)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		found := false
		for _, s := range schedules {
			if s.URLID == urlID {
				found = true
				if !s.InFlight {
					t.Error("expected schedule to be marked in-flight")
				}
			}
		}
		if !found {
			t.Error("expected due URL to be returned")
		}
	})

	t.Run("does not return URL not yet due", func(t *testing.T) {
		urlID := insertURL(t, pool)
		insertSchedule(t, pool, urlID, time.Now().Add(time.Hour), false, nil)

		repo := infra.NewPostgresScheduleRepository(context.Background(), pool)
		schedules, err := repo.FetchAndMarkInFlight(2 * time.Minute)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		for _, s := range schedules {
			if s.URLID == urlID {
				t.Error("expected future URL to not be returned")
			}
		}
	})

	t.Run("does not return in-flight URL that is not stuck", func(t *testing.T) {
		urlID := insertURL(t, pool)
		recentlyStarted := time.Now().Add(-30 * time.Second)
		insertSchedule(t, pool, urlID, time.Now().Add(-time.Minute), true, &recentlyStarted)

		repo := infra.NewPostgresScheduleRepository(context.Background(), pool)
		schedules, err := repo.FetchAndMarkInFlight(2 * time.Minute)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		for _, s := range schedules {
			if s.URLID == urlID {
				t.Error("expected active in-flight URL to not be returned")
			}
		}
	})

	t.Run("returns stuck in-flight URL for recovery", func(t *testing.T) {
		urlID := insertURL(t, pool)
		stuckSince := time.Now().Add(-10 * time.Minute)
		insertSchedule(t, pool, urlID, time.Now().Add(-time.Minute), true, &stuckSince)

		repo := infra.NewPostgresScheduleRepository(context.Background(), pool)
		schedules, err := repo.FetchAndMarkInFlight(2 * time.Minute)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		found := false
		for _, s := range schedules {
			if s.URLID == urlID {
				found = true
			}
		}
		if !found {
			t.Error("expected stuck in-flight URL to be returned for recovery")
		}
	})

	t.Run("returns empty when nothing is due", func(t *testing.T) {
		repo := infra.NewPostgresScheduleRepository(context.Background(), pool)

		// ensure no due schedules exist
		pool.Exec(context.Background(), "UPDATE url_schedule SET next_ping_at = now() + interval '1 hour', in_flight = false")

		schedules, err := repo.FetchAndMarkInFlight(2 * time.Minute)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(schedules) != 0 {
			t.Errorf("expected empty result got %d schedules", len(schedules))
		}
	})
}
