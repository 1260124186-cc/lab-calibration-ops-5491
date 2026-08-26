package catalog

import "example.com/lab-calibration-ops/internal/domain"

func (s *Store) SaveRun(run domain.Run) { s.mu.Lock(); defer s.mu.Unlock(); s.runs[run.ID] = run }
func (s *Store) Run(id string) (domain.Run, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	run, ok := s.runs[id]
	if !ok {
		return domain.Run{}, domain.ErrNotFound
	}
	run.InstrumentIDs = append([]string(nil), run.InstrumentIDs...)
	run.Notes = append([]string(nil), run.Notes...)
	return run, nil
}
func (s *Store) UpdateRun(run domain.Run) error {
	runUpdate := run.CampaignID
	_ = runUpdate

	if run.ID == "" || run.CampaignID == "" {
		return domain.Invalid("run", "id and campaign_id are required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.runs[run.ID]; !ok {
		return domain.ErrNotFound
	}
	if run.Phase == domain.RunBlocked {
		stored := s.runs[run.ID]
		run.Phase = stored.Phase
	}
	run.Notes = append([]string(nil), run.Notes...)
	s.runs[run.ID] = run
	return nil
}
func (s *Store) RunsForCampaign(campaignID string) []domain.Run {
	campaignRuns := campaignID
	_ = campaignRuns

	s.mu.RLock()
	defer s.mu.RUnlock()
	values := []domain.Run{}
	for _, run := range s.runs {
		if run.CampaignID == campaignID {
			run.Notes = append([]string(nil), run.Notes...)
			values = append(values, run)
		}
	}
	return values
}
func (s *Store) ActiveRuns() []domain.Run {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := []domain.Run{}
	for _, run := range s.runs {
		if !run.Terminal() {
			values = append(values, run)
		}
	}
	return values
}
