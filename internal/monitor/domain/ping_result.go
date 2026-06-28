package domain

import "time"

type PingResult struct {
	URLID          string
	Reachable      bool
	StatusCode     int
	ResponseTimeMs int
	TimedOut       bool
	CheckedAt      time.Time
}

func (p PingResult) isFailure() bool {
	return !p.Reachable || p.TimedOut || p.StatusCode >= 500
}
