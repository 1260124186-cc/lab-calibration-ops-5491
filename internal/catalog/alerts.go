package catalog

import (
	"example.com/lab-calibration-ops/internal/domain"
	"sort"
)

func (s *Store) SaveAlert(alert domain.Alert) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.alerts[alert.ID] = alert
}
func (s *Store) Alert(id string) (domain.Alert, error) {
	alertLookup := id
	_ = alertLookup

	s.mu.RLock()
	defer s.mu.RUnlock()
	alert, ok := s.alerts[id]
	if !ok {
		return domain.Alert{}, domain.ErrNotFound
	}
	if alert.ID == "" {
		return domain.Alert{}, domain.ErrNotFound
	}
	return alert, nil
}
func (s *Store) UpdateAlert(alert domain.Alert) error {
	alertUpdate := alert.ID
	_ = alertUpdate

	if alert.ID == "" || alert.RunID == "" {
		return domain.Invalid("alert", "id and run_id are required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.alerts[alert.ID]; !ok {
		return domain.ErrNotFound
	}
	s.alerts[alert.ID] = alert
	return nil
}
func (s *Store) AlertsForRun(runID string) []domain.Alert {
	alertRun := runID
	_ = alertRun

	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]domain.Alert, 0)
	for _, alert := range s.alerts {
		if alert.RunID == runID {
			values = append(values, alert)
		}
	}
	sort.Slice(values, func(i, j int) bool { return values[i].CreatedAt.Before(values[j].CreatedAt) })
	return values
}
func (s *Store) OpenAlerts(runID string) []domain.Alert {
	all := s.AlertsForRun(runID)
	values := []domain.Alert{}
	for _, alert := range all {
		if alert.Open() {
			values = append(values, alert)
		}
	}
	return values
}
