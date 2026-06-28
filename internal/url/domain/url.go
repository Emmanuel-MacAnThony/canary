package domain

type Status string

const (
	StatusPending  Status = "PENDING"
	StatusUp       Status = "UP"
	StatusDegraded Status = "DEGRADED"
	StatusDown     Status = "DOWN"
)

type URL struct {
	ID             string
	Address        string
	Interval       int
	ThresholdValue int
	CurrentStatus  *Status
}

func NewURL(address string, interval, threshold int) URL {
	status := StatusPending
	return URL{
		Address:        address,
		Interval:       interval,
		ThresholdValue: threshold,
		CurrentStatus:  &status,
	}
}
