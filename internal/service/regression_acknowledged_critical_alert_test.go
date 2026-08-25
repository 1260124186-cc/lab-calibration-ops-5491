package service

import "testing"

func TestAcknowledgedCriticalAlertAllowsRunCompletion(t *testing.T) {
	lab := NewSeededLaboratory()
	result, err := lab.EnsureDemoCampaign()
	if err != nil { t.Fatalf("create campaign: %v", err) }
	reading, err := lab.RecordReading(result.Run.ID, RecordReadingInput{InstrumentID: result.Run.InstrumentIDs[0], Metric: "temperature", Value: 160, Confidence: 0.95})
	if err != nil { t.Fatalf("record critical reading: %v", err) }
	if reading.Alert == nil { t.Fatal("expected critical alert") }
	if _, err := lab.AcknowledgeAlert(reading.Alert.ID); err != nil { t.Fatalf("acknowledge: %v", err) }
	if _, err := lab.CompleteRun(result.Run.ID); err != nil { t.Fatalf("completion should proceed after acknowledgement: %v", err) }
}
