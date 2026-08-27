package telemetry

import "example.com/lab-calibration-ops/internal/domain"

type Metrics struct {
	ReadingCount  int     `json:"reading_count"`
	ReliableCount int     `json:"reliable_count"`
	Average       float64 `json:"average"`
	Spread        float64 `json:"spread"`
}

func Compute(readings []domain.Reading) Metrics {
	window := NewWindow(len(readings))
	reliable := 0
	for _, reading := range readings {
		window.Add(reading.Value)
		if reading.Reliable() {
			reliable++
		}
	}
	return Metrics{ReadingCount: len(readings), ReliableCount: reliable, Average: window.Mean(), Spread: window.Spread()}
}
func (m Metrics) ReliableRatio() float64 {
	if m.ReadingCount == 0 {
		return 0
	}
	return float64(m.ReliableCount) / float64(m.ReadingCount)
}
func (m Metrics) Stable(limit float64) bool { return m.Spread <= limit && m.ReliableRatio() >= 0.7 }
func EmptyMetrics() Metrics                 { return Metrics{} }
