package scheduler

import (
	"context"
	"example.com/lab-calibration-ops/internal/domain"
	"time"
)

type SafetyCheck struct {
	RunID      string        `json:"run_id"`
	Allowed    bool          `json:"allowed"`
	Reason     string        `json:"reason"`
	CheckedAt  time.Time     `json:"checked_at"`
	RetryAfter time.Duration `json:"retry_after"`
}

func InspectRun(ctx context.Context, run domain.Run, policy domain.DispatchPolicy, active int) SafetyCheck {
	check := SafetyCheck{RunID: run.ID, CheckedAt: time.Now().UTC()}
	if err := ctx.Err(); err != nil {
		check.Reason = err.Error()
		check.RetryAfter = time.Second
		return check
	}
	if err := ValidateRun(run, policy); err != nil {
		check.Reason = err.Error()
		return check
	}
	if !policy.CanLease(active) {
		check.Reason = "all execution slots are currently leased"
		check.RetryAfter = 2 * time.Second
		return check
	}
	if !Eligible(run) {
		check.Reason = "run is not in a dispatchable phase"
		return check
	}
	check.Allowed = true
	check.Reason = "run passed scheduling safeguards"
	return check
}
func ShouldRetry(check SafetyCheck) bool { return !check.Allowed && check.RetryAfter > 0 }
func RemainingSlots(policy domain.DispatchPolicy, active int) int {
	remaining := policy.MaxConcurrent - active
	if remaining < 0 {
		return 0
	}
	return remaining
}
