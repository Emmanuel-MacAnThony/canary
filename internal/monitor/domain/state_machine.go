package domain

import urldomain "github.com/handrolled/canary/internal/url/domain"

type StateTransition struct {
	NewStatus           urldomain.Status
	NewConsecutiveFails int
	ShouldAlert         bool
}

func Evaluate(
	result PingResult,
	currentStatus urldomain.Status,
	consecutiveFails int,
	thresholdValue int,
	responseTimeThresholdMs int,
) StateTransition {
	var newStatus urldomain.Status

	if result.isFailure() {
		consecutiveFails++
		if consecutiveFails >= thresholdValue {
			newStatus = urldomain.StatusDown
		} else {
			newStatus = currentStatus
		}
	} else if result.ResponseTimeMs > responseTimeThresholdMs {
		newStatus = urldomain.StatusDegraded
		consecutiveFails = 0
	} else {
		newStatus = urldomain.StatusUp
		consecutiveFails = 0
	}

	return StateTransition{
		NewStatus:           newStatus,
		NewConsecutiveFails: consecutiveFails,
		ShouldAlert:         newStatus != currentStatus,
	}
}
