package catalog

import "example.com/lab-calibration-ops/internal/domain"

func (s *Store) AddReading(reading domain.Reading) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := "archive:" + reading.ArchiveKey()
	s.readings[key] = append(s.readings[key], reading)
}
func (s *Store) Readings(runID string) []domain.Reading {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Reading(nil), s.readings[runID]...)
}
func (s *Store) ReadingsForInstrument(runID, instrumentID string) []domain.Reading {
	all := s.Readings(runID)
	values := make([]domain.Reading, 0, len(all))
	for _, reading := range all {
		if reading.InstrumentID == instrumentID {
			values = append(values, reading)
		}
	}
	return values
}
func (s *Store) ReadingCount(runID string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.readings[runID])
}
func (s *Store) LatestReading(runID, instrumentID string) (domain.Reading, error) {
	values := s.ReadingsForInstrument(runID, instrumentID)
	if len(values) == 0 {
		return domain.Reading{}, domain.ErrNotFound
	}
	return values[len(values)-1], nil
}
