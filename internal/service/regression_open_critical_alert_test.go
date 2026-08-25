package service

import "testing"

func TestUnacknowledgedCriticalAlertStillBlocksCompletion(t *testing.T) {
	lab := NewSeededLaboratory()
	result, err := lab.EnsureDemoCampaign()
	if err != nil { t.Fatalf("create campaign: %v", err) }
	if _, err := lab.RecordReading(result.Run.ID, RecordReadingInput{InstrumentID: result.Run.InstrumentIDs[0], Metric: "temperature", Value: 160, Confidence: 0.95}); err != nil { t.Fatalf("record: %v", err) }
	if _, err := lab.CompleteRun(result.Run.ID); err == nil { t.Fatal("unacknowledged critical alert allowed completion") }
}
