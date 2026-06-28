package domain

import "time"

type URLSchedule struct {
	URLID                   string
	Address                 string
	NextPingAt              time.Time
	InFlight                bool
	InFlightSince           *time.Time
	LastPingedAt            *time.Time
	ConsecutiveFailures     int
	Interval                int
	ThresholdValue          int
	ResponseTimeThresholdMs int
	PingTimeoutMs           int
}
