package service

import "example.com/lab-calibration-ops/internal/domain"

func (l *Laboratory) AcknowledgeAlert(id string) (domain.Alert, error) {
	alert, err := l.store.Alert(id)
	if err != nil {
		return domain.Alert{}, err
	}
	if err := alert.Acknowledge(); err != nil {
		return domain.Alert{}, err
	}
	if err := l.store.UpdateAlert(alert); err != nil {
		return domain.Alert{}, err
	}
	if len(l.store.OpenAlerts(alert.RunID)) == 0 {
		l.analyzer.Reset(alert.RunID)
	}
	return alert, nil
}

func (l *Laboratory) AlertsForRun(runID string) []domain.Alert { return l.store.AlertsForRun(runID) }
func (l *Laboratory) OpenAlerts(runID string) []domain.Alert   { return l.store.OpenAlerts(runID) }
func (l *Laboratory) Alert(id string) (domain.Alert, error)    { return l.store.Alert(id) }
func (l *Laboratory) HasOpenCriticalAlert(runID string) bool {
	for _, alert := range l.OpenAlerts(runID) {
		if alert.Severe() && !alert.Acknowledged {
			return true
		}
	}
	return false
}
