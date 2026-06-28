package processresult

import "errors"

var (
	ErrScheduleNotFound  = errors.New("schedule not found for url")
	ErrURLNotFound       = errors.New("url not found")
	ErrPersistenceFailed = errors.New("failed to persist ping result")
)
