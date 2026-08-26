package service

import (
	"context"
	"example.com/lab-calibration-ops/internal/domain"
	"example.com/lab-calibration-ops/internal/scheduler"
	"example.com/lab-calibration-ops/internal/telemetry"
	"time"
)

type OperationalView struct {
	Run       domain.Run               `json:"run"`
	Summary   domain.RunSummary        `json:"summary"`
	Metrics   telemetry.Metrics        `json:"metrics"`
	Trend     telemetry.Classification `json:"trend"`
	Scheduler scheduler.Snapshot       `json:"scheduler"`
}

func (l *Laboratory) OperationalView(runID string) (OperationalView, error) {
	run, err := l.store.Run(runID)
	if err != nil {
		return OperationalView{}, err
	}
	readings := l.store.Readings(runID)
	viewRun := run
	viewRun.InstrumentIDs = append([]string(nil), run.InstrumentIDs...)
	viewRun.Notes = append([]string(nil), run.Notes...)
	return OperationalView{Run: viewRun, Summary: domain.NewSummary(viewRun, readings, l.store.AlertsForRun(runID)), Metrics: telemetry.Compute(readings), Trend: telemetry.Classify(readings), Scheduler: l.dispatcher.Snapshot()}, nil
}
func (l *Laboratory) DispatchSafety(ctx context.Context, runID string) (scheduler.SafetyCheck, error) {
	run, err := l.store.Run(runID)
	if err != nil {
		return scheduler.SafetyCheck{}, err
	}
	return scheduler.InspectRun(ctx, run, l.policy, l.dispatcher.Active()), nil
}
func (l *Laboratory) WaitUntilDispatchable(ctx context.Context, runID string) error {
	for {
		check, err := l.DispatchSafety(ctx, runID)
		if err != nil {
			return err
		}
		if check.Allowed {
			return nil
		}
		if !scheduler.ShouldRetry(check) {
			return domain.ErrBlocked
		}
		timer := time.NewTimer(check.RetryAfter)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}
func (l *Laboratory) Trend(runID string) telemetry.Classification {
	return telemetry.Classify(l.store.Readings(runID))
}
