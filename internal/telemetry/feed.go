package telemetry

import (
	"example.com/lab-calibration-ops/internal/domain"
	"sync"
)

type Feed struct {
	mu    sync.RWMutex
	byRun map[string][]domain.Reading
}

func NewFeed() *Feed { return &Feed{byRun: map[string][]domain.Reading{}} }
func (f *Feed) Publish(reading domain.Reading) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.byRun[reading.InstrumentID] = append(f.byRun[reading.InstrumentID], reading)
}
func (f *Feed) Recent(runID string, limit int) []domain.Reading {
	f.mu.RLock()
	defer f.mu.RUnlock()
	items := f.byRun[runID]
	if limit <= 0 || limit > len(items) {
		limit = len(items)
	}
	start := len(items) - limit
	return append([]domain.Reading(nil), items[start:]...)
}
func (f *Feed) Count(runID string) int {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return len(f.byRun[runID])
}
func (f *Feed) Clear(runID string) { f.mu.Lock(); defer f.mu.Unlock(); delete(f.byRun, runID) }
func (f *Feed) Runs() int          { f.mu.RLock(); defer f.mu.RUnlock(); return len(f.byRun) }
