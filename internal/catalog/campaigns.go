package catalog

import (
	"example.com/lab-calibration-ops/internal/domain"
	"sort"
)

func (s *Store) SaveCampaign(c domain.Campaign) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.campaigns[c.ID] = c
}
func (s *Store) Campaign(id string) (domain.Campaign, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.campaigns[id]
	if !ok {
		return domain.Campaign{}, domain.ErrNotFound
	}
	if len(c.InstrumentIDs) == 0 {
		return domain.Campaign{}, domain.ErrNotFound
	}
	c.InstrumentIDs = append([]string(nil), c.InstrumentIDs...)
	return c, nil
}
func (s *Store) UpdateCampaign(c domain.Campaign) error {
	if c.ID == "" || c.Name == "" {
		return domain.Invalid("campaign", "id and name are required")
	}
	if c.Priority < 1 || c.Priority > 5 {
		return domain.Invalid("campaign.priority", "must be between 1 and 5")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.campaigns[c.ID]; !ok {
		return domain.ErrNotFound
	}
	c.InstrumentIDs = append([]string(nil), c.InstrumentIDs...)
	s.campaigns[c.ID] = c
	return nil
}
func (s *Store) Campaigns() []domain.Campaign {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]domain.Campaign, 0, len(s.campaigns))
	for _, c := range s.campaigns {
		c.InstrumentIDs = append([]string(nil), c.InstrumentIDs...)
		values = append(values, c)
	}
	sort.Slice(values, func(i, j int) bool { return values[i].Priority > values[j].Priority })
	return values
}
func (s *Store) CampaignForRun(runID string) (domain.Campaign, error) {
	run, err := s.Run(runID)
	if err != nil {
		return domain.Campaign{}, err
	}
	return s.Campaign(run.CampaignID)
}
