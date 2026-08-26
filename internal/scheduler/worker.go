package scheduler

import "example.com/lab-calibration-ops/internal/domain"

type WorkerPlan struct {
	RunID         string
	InstrumentIDs []string
	Steps         []string
}

func BuildWorkerPlan(run domain.Run) WorkerPlan {
	steps := []string{"reserve equipment", "warm sensors", "collect samples", "seal run"}
	return WorkerPlan{RunID: run.ID, InstrumentIDs: append([]string(nil), run.InstrumentIDs...), Steps: steps}
}
func (p WorkerPlan) Valid() bool {
	return p.RunID != "" && len(p.InstrumentIDs) > 0 && len(p.Steps) >= 3
}
func (p WorkerPlan) Stage(index int) string {
	if index < 0 || index >= len(p.Steps) {
		return ""
	}
	return p.Steps[index]
}
func (p WorkerPlan) Describe() map[string]any {
	return map[string]any{"run_id": p.RunID, "instrument_count": len(p.InstrumentIDs), "steps": append([]string(nil), p.Steps...)}
}
func Eligible(run domain.Run) bool {
	return run.Phase == domain.RunCreated || run.Phase == domain.RunBlocked
}
