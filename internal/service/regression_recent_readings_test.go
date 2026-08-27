package service

import "testing"

func TestRecentReadingsUsesTheRunThatAcceptedTheReading(t *testing.T) {
	lab := NewSeededLaboratory()
	created, err := lab.EnsureDemoCampaign()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lab.RecordReading(created.Run.ID, RecordReadingInput{InstrumentID: created.Run.InstrumentIDs[0], Metric: "temperature", Value: 101, Confidence: 0.95}); err != nil {
		t.Fatal(err)
	}
	readings := lab.RecentReadings(created.Run.ID, 10)
	if len(readings) != 1 || readings[0].RunID != created.Run.ID {
		t.Fatalf("readings=%d run_id=%q", len(readings), readings[0].RunID)
	}
}
