package service

import "testing"

func TestCampaignProducesSamplingRun(t *testing.T) {
	lab := NewSeededLaboratory()
	result, err := lab.EnsureDemoCampaign()
	if err != nil {
		t.Fatal(err)
	}
	if result.Run.Phase != "sampling" {
		t.Fatalf("phase=%s", result.Run.Phase)
	}
}
func TestReadingCanCreateAlert(t *testing.T) {
	lab := NewSeededLaboratory()
	result, err := lab.EnsureDemoCampaign()
	if err != nil {
		t.Fatal(err)
	}
	reading, err := lab.RecordReading(result.Run.ID, RecordReadingInput{InstrumentID: result.Run.InstrumentIDs[0], Metric: "temperature", Value: 160, Confidence: 0.95})
	if err != nil {
		t.Fatal(err)
	}
	if reading.Alert == nil {
		t.Fatal("expected alert")
	}
}
