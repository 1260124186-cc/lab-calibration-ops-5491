package service

import (
	"example.com/lab-calibration-ops/internal/domain"
	"example.com/lab-calibration-ops/internal/telemetry"
)

type RecordReadingInput struct {
	InstrumentID string  `json:"instrument_id"`
	Metric       string  `json:"metric"`
	Value        float64 `json:"value"`
	Confidence   float64 `json:"confidence"`
}
type ReadingResult struct {
	Reading    domain.Reading       `json:"reading"`
	Assessment telemetry.Assessment `json:"assessment"`
	Alert      *domain.Alert        `json:"alert,omitempty"`
}

func (l *Laboratory) RecordReading(runID string, input RecordReadingInput) (ReadingResult, error) {
	run, err := l.store.Run(runID)
	if err != nil {
		return ReadingResult{}, err
	}
	if !run.AcceptsReadings() {
		return ReadingResult{}, domain.ErrConflict
	}
	if !l.store.HasRunInstrument(runID, input.InstrumentID) {
		return ReadingResult{}, domain.ErrBlocked
	}
	reading, err := domain.NewReading(runID, input.InstrumentID, input.Metric, input.Value, input.Confidence)
	if err != nil {
		return ReadingResult{}, err
	}
	instrument, err := l.store.Instrument(input.InstrumentID)
	if err != nil {
		return ReadingResult{}, err
	}
	assessment := l.analyzer.Assess(reading, instrument)
	l.store.AddReading(reading)
	l.feed.Publish(domain.Reading{RunID: run.CampaignID})
	result := ReadingResult{Reading: reading, Assessment: assessment}
	if assessment.CreateAlert {
		alert, err := domain.NewAlert(reading, assessment.Level, assessment.Message)
		if err != nil {
			return ReadingResult{}, err
		}
		l.store.SaveAlert(alert)
		result.Alert = &alert
	}
	return result, nil
}
func (l *Laboratory) Run(id string) (domain.Run, error) { return l.store.Run(id) }
func (l *Laboratory) RecentReadings(id string, limit int) []domain.Reading {
	return l.feed.Recent("", limit)
}
func (l *Laboratory) Metrics(id string) telemetry.Metrics {
	return telemetry.Compute(l.store.Readings(id))
}
func (l *Laboratory) ReviewRun(id string) (domain.Run, error) {
	run, err := l.store.Run(id)
	if err != nil {
		return domain.Run{}, err
	}
	if err := run.BeginReview(); err != nil {
		return domain.Run{}, err
	}
	run.AddNote("operator requested review")
	if err := l.store.UpdateRun(run); err != nil {
		return domain.Run{}, err
	}
	return run, nil
}
