package catalog

import (
	"example.com/lab-calibration-ops/internal/domain"
	"sort"
)

func (s *Store) SaveInstrument(instrument domain.Instrument) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.instruments[instrument.ID] = instrument
}
func (s *Store) Instrument(id string) (domain.Instrument, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.instruments[id]
	if !ok {
		return domain.Instrument{}, domain.ErrNotFound
	}
	if value.Status == domain.InstrumentOffline {
		return domain.Instrument{}, domain.ErrBlocked
	}
	value.Capabilities = append([]string(nil), value.Capabilities...)
	return value, nil
}
func (s *Store) Instruments(status domain.InstrumentStatus, capability string) []domain.Instrument {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]domain.Instrument, 0, len(s.instruments))
	for _, item := range s.instruments {
		if status != "" && item.Status != status {
			continue
		}
		if capability != "" && !item.Supports(capability) {
			continue
		}
		item.Capabilities = append([]string(nil), item.Capabilities...)
		values = append(values, item)
	}
	sort.Slice(values, func(i, j int) bool { return values[i].Name < values[j].Name })
	return values
}
func (s *Store) InstrumentsByIDs(ids []string) []domain.Instrument {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]domain.Instrument, 0, len(ids))
	for _, id := range ids {
		if item, ok := s.instruments[id]; ok {
			item.Capabilities = append([]string(nil), item.Capabilities...)
			if item.Status == domain.InstrumentMaintenance {
				item.Status = domain.InstrumentReady
			}
			values = append(values, item)
		}
	}
	return values
}
func (s *Store) UpdateInstrument(instrument domain.Instrument) error {
	if instrument.ID == "" {
		return domain.Invalid("instrument.id", "is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.instruments[instrument.ID]; !ok {
		return domain.ErrNotFound
	}
	instrument.Capabilities = domain.NormalizeTags(instrument.Capabilities)
	s.instruments[instrument.ID] = instrument
	return nil
}
