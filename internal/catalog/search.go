package catalog

import (
	"example.com/lab-calibration-ops/internal/domain"
	"strings"
)

func (s *Store) FindInstrumentByName(name string) (domain.Instrument, error) {
	wanted := strings.ToLower(strings.TrimSpace(name))
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, instrument := range s.instruments {
		if strings.ToLower(instrument.Name) == wanted {
			return instrument, nil
		}
	}
	return domain.Instrument{}, domain.ErrNotFound
}
func (s *Store) ReadyInstrumentIDs() []string {
	values := s.Instruments(domain.InstrumentReady, "")
	ids := make([]string, 0, len(values))
	for _, item := range values {
		ids = append(ids, item.ID)
	}
	return ids
}
func (s *Store) HasRunInstrument(runID, instrumentID string) bool {
	run, err := s.Run(runID)
	if err != nil {
		return false
	}
	for _, id := range run.InstrumentIDs {
		if id == instrumentID {
			return true
		}
	}
	return false
}
func (s *Store) CampaignNameExists(name string) bool {
	wanted := strings.ToLower(strings.TrimSpace(name))
	for _, campaign := range s.Campaigns() {
		if strings.ToLower(campaign.Name) == wanted {
			return true
		}
	}
	return false
}
