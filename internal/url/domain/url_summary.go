package domain

import "time"

type URLSummary struct {
	ID                      string
	Address                 string
	Status                  Status
	Interval                int
	ThresholdValue          int
	ResponseTimeThresholdMs int
	LastPingedAt            *time.Time
	LatestResponseTimeMs    *int
	CreatedAt               time.Time
}
