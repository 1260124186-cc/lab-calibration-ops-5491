package telemetry

import (
	"math"
	"sort"
	"time"

	"example.com/lab-calibration-ops/internal/domain"
)

type QualityBand string

const (
	QualityUnknown QualityBand = "unknown"
	QualityPoor    QualityBand = "poor"
	QualityFair    QualityBand = "fair"
	QualityGood    QualityBand = "good"
)

type QualityReport struct {
	Band            QualityBand `json:"band"`
	SampleCount     int         `json:"sample_count"`
	ReliableCount   int         `json:"reliable_count"`
	Median          float64     `json:"median"`
	MedianDeviation float64     `json:"median_deviation"`
	EvaluatedAt     time.Time   `json:"evaluated_at"`
}

func AssessQuality(readings []domain.Reading, baseline float64) QualityReport {
	report := QualityReport{SampleCount: len(readings), EvaluatedAt: time.Now().UTC()}
	if len(readings) == 0 || baseline == 0 {
		report.Band = QualityUnknown
		return report
	}
	values := make([]float64, 0, len(readings))
	deviations := make([]float64, 0, len(readings))
	for _, reading := range readings {
		values = append(values, reading.Value)
		deviations = append(deviations, reading.Deviation(baseline))
		if reading.Reliable() {
			report.ReliableCount++
		}
	}
	report.Median = Median(values)
	report.MedianDeviation = Median(deviations)
	report.Band = BandFor(report)
	return report
}

func Median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	copied := append([]float64(nil), values...)
	sort.Float64s(copied)
	middle := len(copied) / 2
	if len(copied)%2 == 1 {
		return copied[middle]
	}
	return (copied[middle-1] + copied[middle]) / 2
}

func BandFor(report QualityReport) QualityBand {
	if report.SampleCount < 3 {
		return QualityUnknown
	}
	ratio := float64(report.ReliableCount) / float64(report.SampleCount)
	switch {
	case ratio >= 0.9 && report.MedianDeviation <= 0.05:
		return QualityGood
	case ratio >= 0.7 && report.MedianDeviation <= 0.12:
		return QualityFair
	default:
		return QualityPoor
	}
}

func (r QualityReport) ReliableRatio() float64 {
	if r.SampleCount == 0 {
		return 0
	}
	return float64(r.ReliableCount) / float64(r.SampleCount)
}

func (r QualityReport) Acceptable() bool {
	return r.Band == QualityGood || r.Band == QualityFair
}

func (r QualityReport) DriftScore() float64 {
	return math.Min(1, r.MedianDeviation*4)
}
