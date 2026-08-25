package service

import (
	"testing"

	"example.com/lab-calibration-ops/internal/domain"
)

func TestMaintenanceInstrumentCannotStartCampaign(t *testing.T) {
	lab := NewSeededLaboratory()
	ids := lab.ReadyInstrumentIDs()
	if len(ids) < 2 { t.Fatal("expected seeded instruments") }
	if _, err := lab.SetInstrumentStatus(ids[0], domain.InstrumentMaintenance); err != nil { t.Fatal(err) }
	_, err := lab.CreateCampaign(CreateCampaignInput{Name: "maintenance guard", Objective: "must reject unavailable instrument", InstrumentIDs: []string{ids[0], ids[1]}, Priority: 3})
	if err == nil { t.Fatal("maintenance instrument unexpectedly started a campaign") }
}
