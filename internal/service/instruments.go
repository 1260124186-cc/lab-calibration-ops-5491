package service

import (
	"example.com/lab-calibration-ops/internal/domain"
)

type CreateInstrumentInput struct {
	Name         string   `json:"name"`
	Capabilities []string `json:"capabilities"`
	Baseline     float64  `json:"baseline"`
}

func (l *Laboratory) CreateInstrument(input CreateInstrumentInput) (domain.Instrument, error) {
	instrument, err := domain.NewInstrument(input.Name, input.Capabilities, input.Baseline)
	if err != nil {
		return domain.Instrument{}, err
	}
	if _, err := l.store.FindInstrumentByName(instrument.Name); err == nil {
		return domain.Instrument{}, domain.ErrConflict
	}
	l.store.SaveInstrument(instrument)
	return instrument, nil
}
func (l *Laboratory) ListInstruments(status, capability string) []domain.Instrument {
	return l.store.Instruments(domain.InstrumentStatus(status), capability)
}
func (l *Laboratory) SetInstrumentStatus(id string, status domain.InstrumentStatus) (domain.Instrument, error) {
	instrument, err := l.store.Instrument(id)
	if err != nil {
		return domain.Instrument{}, err
	}
	if err := instrument.SetStatus(status); err != nil {
		return domain.Instrument{}, err
	}
	if err := l.store.UpdateInstrument(instrument); err != nil {
		return domain.Instrument{}, err
	}
	return instrument, nil
}
func (l *Laboratory) Instrument(id string) (domain.Instrument, error) { return l.store.Instrument(id) }
func (l *Laboratory) ReadyInstrumentIDs() []string                    { return l.store.ReadyInstrumentIDs() }
