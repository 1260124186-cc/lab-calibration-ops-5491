package telemetry

import (
	"example.com/lab-calibration-ops/internal/domain"
	"math"
)

type Window struct {
	Values []float64
	Limit  int
}

func NewWindow(limit int) Window {
	if limit < 1 {
		limit = 12
	}
	return Window{Values: []float64{}, Limit: limit}
}
func (w *Window) Add(value float64) {
	w.Values = append(w.Values, value)
	if len(w.Values) > w.Limit {
		w.Values = w.Values[len(w.Values)-w.Limit:]
	}
}
func (w Window) Mean() float64 {
	if len(w.Values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range w.Values {
		sum += v
	}
	return sum / float64(len(w.Values))
}
func (w Window) Spread() float64 {
	if len(w.Values) < 2 {
		return 0
	}
	mean := w.Mean()
	total := 0.0
	for _, v := range w.Values {
		total += (v - mean) * (v - mean)
	}
	return math.Sqrt(total / float64(len(w.Values)))
}
func (w Window) CountReliable(readings []domain.Reading) int {
	count := 0
	for _, reading := range readings {
		if reading.Reliable() {
			count++
		}
	}
	return count
}
