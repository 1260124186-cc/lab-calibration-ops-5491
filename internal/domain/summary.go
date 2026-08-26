package domain

import "time"

type RunSummary struct {
	RunID              string    `json:"run_id"`
	CampaignID         string    `json:"campaign_id"`
	Phase              RunPhase  `json:"phase"`
	ReadingCount       int       `json:"reading_count"`
	OpenAlerts         int       `json:"open_alerts"`
	AcknowledgedAlerts int       `json:"acknowledged_alerts"`
	CriticalAlerts     int       `json:"critical_alerts"`
	GeneratedAt        time.Time `json:"generated_at"`
}

func NewSummary(run Run, readings []Reading, alerts []Alert) RunSummary {
	s := RunSummary{RunID: run.ID, CampaignID: run.CampaignID, Phase: run.Phase, ReadingCount: len(readings), GeneratedAt: time.Now().UTC()}
	for _, a := range alerts {
		if a.Acknowledged {
			s.AcknowledgedAlerts++
		} else {
			s.OpenAlerts++
		}
		if a.Severe() {
			s.CriticalAlerts++
		}
	}
	return s
}
func (s RunSummary) Healthy() bool           { return s.OpenAlerts == 0 && s.CriticalAlerts == 0 }
func (s RunSummary) AttentionRequired() bool { return s.OpenAlerts > 0 || s.CriticalAlerts > 0 }
