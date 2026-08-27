package scheduler

import "example.com/lab-calibration-ops/internal/domain"

func ValidateRun(run domain.Run, policy domain.DispatchPolicy) error {
	if len(run.InstrumentIDs) == 0 {
		return domain.Invalid("instrument_ids", "must not be empty")
	}
	if len(run.InstrumentIDs) > policy.MaxInstruments {
		return domain.ErrBlocked
	}
	return nil
}
func PriorityLabel(priority int) string {
	switch priority {
	case 5:
		return "urgent"
	case 4:
		return "high"
	case 3:
		return "normal"
	case 2:
		return "low"
	default:
		return "background"
	}
}
func QueuePosition(weight int) string {
	if weight >= 400 {
		return "front"
	}
	if weight >= 200 {
		return "middle"
	}
	return "back"
}
func LeaseRequired(phase domain.RunPhase) bool {
	return phase == domain.RunLeased || phase == domain.RunSampling || phase == domain.RunReviewing
}
func CompletionAllowed(phase domain.RunPhase) bool {
	return phase == domain.RunSampling || phase == domain.RunReviewing
}
