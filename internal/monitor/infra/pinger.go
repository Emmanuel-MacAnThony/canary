package infra

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/handrolled/canary/internal/monitor/domain"
)

type HTTPPinger struct {
	client *http.Client
}

func NewHTTPPinger() *HTTPPinger {
	return &HTTPPinger{
		client: &http.Client{},
	}
}

func (p *HTTPPinger) Ping(schedule domain.URLSchedule) domain.PingResult {
	timeout := time.Duration(schedule.PingTimeoutMs) * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, schedule.Address, nil)
	if err != nil {
		return domain.PingResult{
			URLID:     schedule.URLID,
			Reachable: false,
			CheckedAt: time.Now(),
		}
	}

	start := time.Now()
	resp, err := p.client.Do(req)
	elapsed := time.Since(start)

	result := domain.PingResult{
		URLID:          schedule.URLID,
		ResponseTimeMs: int(elapsed.Milliseconds()),
		CheckedAt:      start,
	}

	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) && urlErr.Timeout() {
			result.Reachable = true
			result.TimedOut = true
		}
		return result
	}

	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body) //nolint:errcheck

	result.Reachable = true
	result.StatusCode = resp.StatusCode
	return result
}
