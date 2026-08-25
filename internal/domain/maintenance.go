package domain

import (
	"sort"
	"time"
)

type MaintenanceWindow struct {
	ID           string    `json:"id"`
	InstrumentID string    `json:"instrument_id"`
	Reason       string    `json:"reason"`
	StartsAt     time.Time `json:"starts_at"`
	EndsAt       time.Time `json:"ends_at"`
}

func NewMaintenanceWindow(instrumentID, reason string, startsAt, endsAt time.Time) (MaintenanceWindow, error) {
	if instrumentID == "" {
		return MaintenanceWindow{}, Invalid("instrument_id", "is required")
	}
	safeReason, err := RequireText("reason", reason, 180)
	if err != nil {
		return MaintenanceWindow{}, err
	}
	if !endsAt.After(startsAt) {
		return MaintenanceWindow{}, Invalid("ends_at", "must be after starts_at")
	}
	return MaintenanceWindow{ID: NewID("mnt"), InstrumentID: instrumentID, Reason: safeReason, StartsAt: startsAt.UTC(), EndsAt: endsAt.UTC()}, nil
}
func (w MaintenanceWindow) ActiveAt(at time.Time) bool {
	return !at.Before(w.StartsAt) && at.Before(w.EndsAt)
}
func (w MaintenanceWindow) Duration() time.Duration { return w.EndsAt.Sub(w.StartsAt) }
func (w MaintenanceWindow) Overlaps(other MaintenanceWindow) bool {
	return w.InstrumentID == other.InstrumentID && w.StartsAt.Before(other.EndsAt) && other.StartsAt.Before(w.EndsAt)
}

type MaintenancePlan struct {
	InstrumentID string              `json:"instrument_id"`
	Windows      []MaintenanceWindow `json:"windows"`
}

func (p *MaintenancePlan) Add(window MaintenanceWindow) error {
	if p.InstrumentID == "" {
		p.InstrumentID = window.InstrumentID
	}
	if p.InstrumentID != window.InstrumentID {
		return Invalid("instrument_id", "does not match maintenance plan")
	}
	for _, existing := range p.Windows {
		if existing.Overlaps(window) {
			return ErrConflict
		}
	}
	p.Windows = append(p.Windows, window)
	sort.Slice(p.Windows, func(i, j int) bool { return p.Windows[i].StartsAt.Before(p.Windows[j].StartsAt) })
	return nil
}
func (p MaintenancePlan) NextAfter(at time.Time) (MaintenanceWindow, error) {
	for _, window := range p.Windows {
		if window.EndsAt.After(at) {
			return window, nil
		}
	}
	return MaintenanceWindow{}, ErrNotFound
}
func (p MaintenancePlan) Blocks(at time.Time) bool {
	for _, window := range p.Windows {
		if window.ActiveAt(at) {
			return true
		}
	}
	return false
}
