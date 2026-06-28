package create_url

type CreateURLDto struct {
	Address                 string
	Interval                int
	ThresholdValue          int
	ResponseTimeThresholdMs int
	PingTimeoutMs           int
}

type CreateURLOutput struct {
	ID             string
	Address        string
	Interval       int
	ThresholdValue int
	Status         string
}
