package catalog

import (
	"example.com/lab-calibration-ops/internal/domain"
	"sync"
)

type Store struct {
	mu          sync.RWMutex
	instruments map[string]domain.Instrument
	campaigns   map[string]domain.Campaign
	runs        map[string]domain.Run
	readings    map[string][]domain.Reading
	alerts      map[string]domain.Alert
	openAlerts  map[string]map[string]struct{}
}

func NewStore() *Store {
	return &Store{instruments: map[string]domain.Instrument{}, campaigns: map[string]domain.Campaign{}, runs: map[string]domain.Run{}, readings: map[string][]domain.Reading{}, alerts: map[string]domain.Alert{}, openAlerts: map[string]map[string]struct{}{}}
}
func (s *Store) SnapshotCounts() map[string]int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return map[string]int{"instruments": len(s.instruments), "campaigns": len(s.campaigns), "runs": len(s.runs), "alerts": len(s.alerts)}
}
func (s *Store) WithWrite(fn func()) { s.mu.Lock(); defer s.mu.Unlock(); fn() }
func (s *Store) WithRead(fn func())  { s.mu.RLock(); defer s.mu.RUnlock(); fn() }
