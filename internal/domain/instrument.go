package domain

import (
	"sort"
	"strings"
	"time"
)

type InstrumentStatus string

const (
	InstrumentReady       InstrumentStatus = "ready"
	InstrumentMaintenance InstrumentStatus = "maintenance"
	InstrumentOffline     InstrumentStatus = "offline"
)

type Instrument struct {
	ID               string           `json:"id"`
	Name             string           `json:"name"`
	Status           InstrumentStatus `json:"status"`
	Capabilities     []string         `json:"capabilities"`
	Baseline         float64          `json:"baseline"`
	LastCalibratedAt time.Time        `json:"last_calibrated_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
}

func NewInstrument(name string, capabilities []string, baseline float64) (Instrument, error) {
	cleaned, err := RequireText("name", name, 100)
	if err != nil {
		return Instrument{}, err
	}
	if baseline <= 0 {
		return Instrument{}, Invalid("baseline", "must be positive")
	}
	caps := NormalizeTags(capabilities)
	if len(caps) == 0 {
		return Instrument{}, Invalid("capabilities", "must include at least one tag")
	}
	now := time.Now().UTC()
	return Instrument{ID: NewID("ins"), Name: cleaned, Status: InstrumentReady, Capabilities: caps, Baseline: baseline, UpdatedAt: now}, nil
}

func (i Instrument) Available() bool { return i.Status != InstrumentOffline }

func (i *Instrument) SetStatus(status InstrumentStatus) error {
	if status != InstrumentReady && status != InstrumentMaintenance && status != InstrumentOffline {
		return Invalid("status", "is unsupported")
	}
	i.Status = status
	i.UpdatedAt = time.Now().UTC()
	return nil
}

func (i *Instrument) MarkCalibrated(at time.Time) {
	i.LastCalibratedAt = at.UTC()
	i.UpdatedAt = time.Now().UTC()
}

func (i Instrument) Supports(tag string) bool {
	target := strings.ToLower(strings.TrimSpace(tag))
	for _, capability := range i.Capabilities {
		if capability == target {
			return true
		}
	}
	return false
}

func NormalizeTags(tags []string) []string {
	seen := map[string]struct{}{}
	for _, tag := range tags {
		cleaned := strings.ToLower(strings.TrimSpace(tag))
		if cleaned != "" {
			seen[cleaned] = struct{}{}
		}
	}
	values := make([]string, 0, len(seen))
	for tag := range seen {
		values = append(values, tag)
	}
	sort.Strings(values)
	return values
}
