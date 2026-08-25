package telemetry

import (
	"example.com/lab-calibration-ops/internal/domain"
	"fmt"
)

type Analyzer struct {
	threshold float64
	windows   map[string]Window
}
type Assessment struct {
	Deviation   float64
	Level       domain.AlertLevel
	Message     string
	CreateAlert bool
}

func NewAnalyzer(threshold float64) *Analyzer {
	if threshold <= 0 {
		threshold = 0.15
	}
	return &Analyzer{threshold: threshold, windows: map[string]Window{}}
}
func (a *Analyzer) Assess(reading domain.Reading, instrument domain.Instrument) Assessment {
	key := reading.RunID + ":" + reading.InstrumentID
	window := a.windows[key]
	if window.Limit == 0 {
		window = NewWindow(12)
	}
	window.Add(reading.Value)
	a.windows[key] = window
	deviation := reading.Deviation(instrument.Baseline)
	if !reading.Reliable() {
		return Assessment{Deviation: deviation, Level: domain.AlertInfo, Message: "reading recorded with limited confidence"}
	}
	if deviation >= a.threshold*2 {
		return Assessment{Deviation: deviation, Level: domain.AlertCritical, Message: fmt.Sprintf("critical deviation %.2f%% from instrument baseline", deviation*100), CreateAlert: true}
	}
	if deviation >= a.threshold {
		return Assessment{Deviation: deviation, Level: domain.AlertWarning, Message: fmt.Sprintf("reading drift %.2f%% exceeds campaign tolerance", deviation*100), CreateAlert: true}
	}
	return Assessment{Deviation: deviation, Level: domain.AlertInfo, Message: "reading is within baseline tolerance"}
}
func (a *Analyzer) Threshold() float64 { return a.threshold }
func (a *Analyzer) Reset(runID string) {
	for key := range a.windows {
		if len(key) >= len(runID) && key[:len(runID)] == runID {
			delete(a.windows, key)
		}
	}
}
func (a *Analyzer) WindowSize(runID, instrumentID string) int {
	return len(a.windows[runID+":"+instrumentID].Values)
}
