package infra_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/handrolled/canary/internal/monitor/domain"
	"github.com/handrolled/canary/internal/monitor/infra"
)

func schedule(address string, pingTimeoutMs int) domain.URLSchedule {
	return domain.URLSchedule{
		URLID:         "url-1",
		Address:       address,
		PingTimeoutMs: pingTimeoutMs,
	}
}

func TestPinger_ReachableURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	pinger := infra.NewHTTPPinger()
	result := pinger.Ping(schedule(server.URL, 5000))

	if !result.Reachable {
		t.Error("expected Reachable=true for healthy server")
	}
	if result.StatusCode != http.StatusOK {
		t.Errorf("got status %d, want %d", result.StatusCode, http.StatusOK)
	}
	if result.ResponseTimeMs <= 0 {
		t.Error("expected ResponseTimeMs > 0")
	}
	if result.TimedOut {
		t.Error("expected TimedOut=false")
	}
	if result.CheckedAt.IsZero() {
		t.Error("expected CheckedAt to be set")
	}
}

func TestPinger_ServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	pinger := infra.NewHTTPPinger()
	result := pinger.Ping(schedule(server.URL, 5000))

	if !result.Reachable {
		t.Error("expected Reachable=true — server responded, even with 500")
	}
	if result.StatusCode != http.StatusInternalServerError {
		t.Errorf("got status %d, want %d", result.StatusCode, http.StatusInternalServerError)
	}
}

func TestPinger_UnreachableURL(t *testing.T) {
	pinger := infra.NewHTTPPinger()
	result := pinger.Ping(schedule("http://127.0.0.1:19999", 1000))

	if result.Reachable {
		t.Error("expected Reachable=false for unreachable server")
	}
	if result.TimedOut {
		t.Error("expected TimedOut=false — connection was refused, not timed out")
	}
}

func TestPinger_SlowServer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	pinger := infra.NewHTTPPinger()
	result := pinger.Ping(schedule(server.URL, 50)) // 50ms timeout, server takes 200ms

	if !result.Reachable {
		t.Error("expected Reachable=true — connection was established before timeout")
	}
	if !result.TimedOut {
		t.Error("expected TimedOut=true")
	}
}
