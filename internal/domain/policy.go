package domain

import "fmt"

type DispatchPolicy struct {
	MaxConcurrent  int
	MaxInstruments int
	AllowedTags    []string
}

func DefaultDispatchPolicy() DispatchPolicy {
	return DispatchPolicy{MaxConcurrent: 2, MaxInstruments: 4, AllowedTags: []string{"thermal", "optical", "pressure", "spectral"}}
}
func (p DispatchPolicy) ValidateCampaign(c Campaign, instruments []Instrument) error {
	if len(c.InstrumentIDs) > p.MaxInstruments {
		return fmt.Errorf("%w: campaign exceeds instrument limit", ErrBlocked)
	}
	if len(instruments) != len(c.InstrumentIDs) {
		return fmt.Errorf("%w: selected instrument unavailable", ErrBlocked)
	}
	for _, instrument := range instruments {
		if instrument.Status != InstrumentReady {
			return fmt.Errorf("%w: instrument %s is not ready", ErrBlocked, instrument.ID)
		}
	}
	return nil
}
func (p DispatchPolicy) SupportsInstrument(instrument Instrument) bool {
	for _, tag := range p.AllowedTags {
		if instrument.Supports(tag) {
			return true
		}
	}
	return false
}
func (p DispatchPolicy) QueueWeight(c Campaign) int { return c.Priority*100 - len(c.InstrumentIDs)*5 }
func (p DispatchPolicy) CanLease(active int) bool   { return active < p.MaxConcurrent }
