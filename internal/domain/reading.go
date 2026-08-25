package domain

import (
	"math"
	"time"
)

type Reading struct {
	ID           string    `json:"id"`
	RunID        string    `json:"run_id"`
	InstrumentID string    `json:"instrument_id"`
	Metric       string    `json:"metric"`
	Value        float64   `json:"value"`
	Confidence   float64   `json:"confidence"`
	RecordedAt   time.Time `json:"recorded_at"`
}

func NewReading(runID, instrumentID, metric string, value, confidence float64) (Reading, error) {
	if runID == "" || instrumentID == "" {
		return Reading{}, Invalid("run_id", "and instrument_id are required")
	}
	safeMetric, err := RequireText("metric", metric, 80)
	if err != nil {
		return Reading{}, err
	}
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return Reading{}, Invalid("value", "must be finite")
	}
	if confidence <= 0 || confidence > 1 {
		return Reading{}, Invalid("confidence", "must be in (0,1]")
	}
	return Reading{ID: NewID("rdg"), RunID: runID, InstrumentID: instrumentID, Metric: safeMetric, Value: value, Confidence: confidence, RecordedAt: time.Now().UTC()}, nil
}

func (r Reading) Deviation(baseline float64) float64 {
	if baseline == 0 {
		return 0
	}
	return math.Abs(r.Value-baseline) / math.Abs(baseline)
}
func (r Reading) Reliable() bool                  { return r.Confidence >= 0.7 }
func (r Reading) Age(now time.Time) time.Duration { return now.Sub(r.RecordedAt) }

func (r Reading) ArchiveKey() string { return r.InstrumentID }
