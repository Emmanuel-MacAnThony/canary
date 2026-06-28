package create_url

import "errors"

var (
	ErrInvalidAddress      = errors.New("address must be a valid http or https URL")
	ErrIntervalTooLow      = errors.New("interval must be at least 10 seconds")
	ErrInvalidThresholdValue = errors.New("threshold value must be greater than zero")
	ErrDuplicateAddress    = errors.New("a URL with this address already exists")
	ErrPersistenceFailed   = errors.New("failed to persist URL")
)
