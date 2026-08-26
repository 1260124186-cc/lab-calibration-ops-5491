package service

import "testing"

func TestCompletedRunReleasesExecutionSlot(t *testing.T) {
	lab := NewSeededLaboratory()
	ids := lab.ReadyInstrumentIDs()[:2]
	first, err := lab.CreateCampaign(CreateCampaignInput{Name: "first", Objective: "release slot", InstrumentIDs: ids, Priority: 3})
	if err != nil { t.Fatal(err) }
	if _, err := lab.CreateCampaign(CreateCampaignInput{Name: "full", Objective: "fill capacity", InstrumentIDs: ids, Priority: 3}); err != nil { t.Fatal(err) }
	if _, err := lab.CompleteRun(first.Run.ID); err != nil { t.Fatal(err) }
	second, err := lab.CreateCampaign(CreateCampaignInput{Name: "second", Objective: "release slot", InstrumentIDs: ids, Priority: 3})
	if err != nil { t.Fatalf("completed run kept its lease: %v", err) }
	if second.Run.Phase != "sampling" { t.Fatalf("new run was not dispatched: %s", second.Run.Phase) }
}

func TestExplicitReleaseAfterTerminalRunClearsLease(t *testing.T) {
	lab := NewSeededLaboratory()
	created, err := lab.EnsureDemoCampaign()
	if err != nil { t.Fatal(err) }
	if _, err := lab.CompleteRun(created.Run.ID); err != nil { t.Fatal(err) }
	if err := lab.ReleaseRun(created.Run.ID); err != nil { t.Fatal(err) }
	if active := lab.SchedulerSnapshot().Active; active != 0 { t.Fatalf("terminal run still occupies %d slots", active) }
}
