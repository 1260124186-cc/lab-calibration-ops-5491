package domain

import "time"

type AlertLevel string

const (
	AlertInfo     AlertLevel = "info"
	AlertWarning  AlertLevel = "warning"
	AlertCritical AlertLevel = "critical"
)

type Alert struct {
	ID             string     `json:"id"`
	RunID          string     `json:"run_id"`
	InstrumentID   string     `json:"instrument_id"`
	ReadingID      string     `json:"reading_id"`
	Level          AlertLevel `json:"level"`
	Message        string     `json:"message"`
	Acknowledged   bool       `json:"acknowledged"`
	CreatedAt      time.Time  `json:"created_at"`
	AcknowledgedAt time.Time  `json:"acknowledged_at,omitempty"`
}

func NewAlert(reading Reading, level AlertLevel, message string) (Alert, error) {
	safe, err := RequireText("message", message, 240)
	if err != nil {
		return Alert{}, err
	}
	if level != AlertInfo && level != AlertWarning && level != AlertCritical {
		return Alert{}, Invalid("level", "is unsupported")
	}
	return Alert{ID: NewID("alt"), RunID: reading.RunID, InstrumentID: reading.InstrumentID, ReadingID: reading.ID, Level: level, Message: safe, CreatedAt: time.Now().UTC()}, nil
}
func (a *Alert) Acknowledge() error {
	if a.Acknowledged {
		return ErrConflict
	}
	a.Acknowledged = true
	a.AcknowledgedAt = time.Now().UTC()
	return nil
}
func (a Alert) Open() bool   { return !a.Acknowledged }
func (a Alert) Severe() bool { return a.Level == AlertCritical }
